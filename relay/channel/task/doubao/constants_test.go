package doubao

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/internal/seedancetest"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/setting/seedance"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func useSeedanceExport(t *testing.T) {
	t.Helper()
	original := seedance.Active()
	t.Cleanup(func() { seedance.Publish(original) })
	seedance.Publish(&seedance.Version{Config: seedancetest.Load(t)})
}

func TestSeedanceTierPriceMapLatestPricing(t *testing.T) {
	useSeedanceExport(t)
	pro, ok := GetSeedanceTierPrice("doubao-seedance-2-0-260128")
	require.True(t, ok)
	require.Equal(t, 46.0, pro["low"])
	require.Equal(t, 28.0, pro["low_video"])
	require.Equal(t, 51.0, pro["high"])
	require.Equal(t, 31.0, pro["high_video"])
	require.Equal(t, 26.0, pro["ultra"])
	require.Equal(t, 16.0, pro["ultra_video"])

	fast, ok := GetSeedanceTierPrice("doubao-seedance-2-0-fast-260128")
	require.True(t, ok)
	require.Equal(t, 37.0, fast["low"])
	require.Equal(t, 22.0, fast["low_video"])
	require.NotContains(t, fast, "high")
	require.NotContains(t, fast, "ultra")

	mini, ok := GetSeedanceTierPrice("doubao-seedance-2-0-mini-260615")
	require.True(t, ok)
	require.Equal(t, 23.0, mini["low"])
	require.Equal(t, 14.0, mini["low_video"])
	require.NotContains(t, mini, "high")
	require.NotContains(t, mini, "ultra")

	seedance25, ok := GetSeedanceTierPrice("doubao-seedance-2-5-260628")
	require.True(t, ok)
	assert.Equal(t, 70.0, seedance25["low"])
	assert.Equal(t, 42.0, seedance25["low_video"])
	assert.Equal(t, 77.0, seedance25["high"])
	assert.Equal(t, 46.0, seedance25["high_video"])
	assert.Equal(t, 31.0, seedance25["ultra"])
	assert.Equal(t, 19.0, seedance25["ultra_video"])

	flash, ok := GetSeedanceTierPrice("doubao-seedance-2-5-flash-261115")
	require.True(t, ok)
	assert.Equal(t, map[string]float64{"low": 46.0, "low_video": 28.0}, flash)
}

func TestSeedance26UsagePrices(t *testing.T) {
	useSeedanceExport(t)
	const standard = "doubao-seedance-2-6-261215"
	const flash = "doubao-seedance-2-6-flash-261215"
	// Flash uses list prices even during the provider's introductory offer.
	at := time.Date(2026, time.December, 25, 12, 0, 0, 0, seedanceBeijingLocation)
	for _, tc := range []struct {
		model, resolution, tier string
		withoutVideo, withVideo float64
	}{
		{standard, "", "low", 70, 42},
		{standard, "720p", "low", 70, 42},
		{standard, "1080p", "high", 77, 46},
		{standard, "4K", "ultra", 31, 19},
		{flash, "480p", "480p", 31, 19},
		{flash, "720p", "low", 28, 17},
		{flash, "1080p", "high", 25, 15},
	} {
		t.Run(tc.model+"/"+tc.resolution, func(t *testing.T) {
			prices, ok := GetSeedanceTierPrice(tc.model)
			require.True(t, ok)
			assert.Equal(t, tc.withoutVideo, prices[tc.tier])
			assert.Equal(t, tc.withVideo, prices[tc.tier+"_video"])
			tier, price, ok := GetSeedanceTierPriceForUsage(tc.model, tc.resolution, false, 1, at)
			require.True(t, ok)
			assert.Equal(t, tc.tier, tier)
			assert.Equal(t, tc.withoutVideo, price)
			tier, price, ok = GetSeedanceTierPriceForUsage(tc.model, tc.resolution, true, 1, at)
			require.True(t, ok)
			assert.Equal(t, tc.tier+"_video", tier)
			assert.Equal(t, tc.withVideo, price)
		})
	}
	for _, tc := range []struct{ model, resolution string }{{standard, "480p"}, {flash, "4k"}, {flash, "8k"}} {
		for _, video := range []bool{false, true} {
			_, _, ok := GetSeedanceTierPriceForUsage(tc.model, tc.resolution, video, 1, at)
			assert.False(t, ok, "%s %s must not fall back to 720p", tc.model, tc.resolution)
		}
	}
}

func TestSeedanceVideoInputRatios(t *testing.T) {
	useSeedanceExport(t)
	ratio, ok := GetVideoInputRatio("doubao-seedance-2-0-260128", "4K", true)
	require.True(t, ok)
	require.InDelta(t, 16.0/46.0, ratio, 0.000001)

	ratio, ok = GetVideoInputRatio("doubao-seedance-2-0-fast-260128", "720p", true)
	require.True(t, ok)
	require.InDelta(t, 22.0/37.0, ratio, 0.000001)

	ratio, ok = GetVideoInputRatio("doubao-seedance-2-0-fast-260128", "1080p", false)
	require.True(t, ok)
	require.Equal(t, 1.0, ratio)

	ratio, ok = GetVideoInputRatio("doubao-seedance-2-0-mini-260615", "480p", true)
	require.True(t, ok)
	require.InDelta(t, 14.0/23.0, ratio, 0.000001)
}

func TestSeedanceLimitedDiscountsUseBeijingTimeRange(t *testing.T) {
	useSeedanceExport(t)
	tests := []struct {
		name      string
		modelName string
		tierKey   string
		at        time.Time
		want      float64
	}{
		{
			name:      "mini is full price immediately before start",
			modelName: "doubao-seedance-2-0-mini-260615",
			tierKey:   "low",
			at:        time.Date(2026, time.August, 7, 13, 59, 59, 0, seedanceBeijingLocation),
			want:      23.0,
		},
		{
			name:      "mini discount starts at Beijing 14:00",
			modelName: "doubao-seedance-2-0-mini-260615",
			tierKey:   "low",
			at:        time.Date(2026, time.August, 7, 6, 0, 0, 0, time.UTC),
			want:      23.0 * 0.4,
		},
		{
			name:      "fast discount applies through final second",
			modelName: "doubao-seedance-2-0-fast-260128",
			tierKey:   "low_video",
			at:        time.Date(2026, time.October, 7, 13, 59, 59, 0, seedanceBeijingLocation),
			want:      22.0 * 0.75,
		},
		{
			name:      "mini discount ends at Beijing 14:00",
			modelName: "doubao-seedance-2-0-mini-260615",
			tierKey:   "low",
			at:        time.Date(2026, time.October, 7, 14, 0, 0, 0, seedanceBeijingLocation),
			want:      23.0,
		},
		{
			name:      "2.5 high tier discount starts at Beijing 14:00",
			modelName: "doubao-seedance-2-5-260628",
			tierKey:   "high",
			at:        time.Date(2026, time.August, 14, 14, 0, 0, 0, seedanceBeijingLocation),
			want:      77.0 * 0.72,
		},
		{
			name:      "2.5 low tier is not discounted",
			modelName: "doubao-seedance-2-5-260628",
			tierKey:   "low",
			at:        time.Date(2026, time.August, 14, 14, 0, 0, 0, seedanceBeijingLocation),
			want:      70.0,
		},
		{
			name:      "2.5 discount applies through final second",
			modelName: "doubao-seedance-2-5-260628",
			tierKey:   "high_video",
			at:        time.Date(2026, time.October, 17, 13, 59, 59, 0, seedanceBeijingLocation),
			want:      46.0 * 0.72,
		},
		{
			name:      "2.5 discount ends at Beijing 14:00",
			modelName: "doubao-seedance-2-5-260628",
			tierKey:   "high_video",
			at:        time.Date(2026, time.October, 17, 14, 0, 0, 0, seedanceBeijingLocation),
			want:      46.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, ok := GetSeedanceTierPriceWithDiscount(tt.modelName, tt.tierKey, 0, tt.at)
			require.True(t, ok)
			assert.InDelta(t, tt.want, price, 0.000001)
		})
	}
}

func TestSeedanceUserDiscountPriorityAndEligibility(t *testing.T) {
	useSeedanceExport(t)
	active := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	lastInstant := time.Date(2027, time.June, 30, 23, 59, 59, 999999999, seedanceBeijingLocation)
	expired := time.Date(2027, time.June, 30, 16, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		model string
		tier  string
		user  int
		at    time.Time
		want  float64
		ok    bool
	}{
		{"user 1 fast overrides general promotion", "doubao-seedance-2-0-fast-260128", "low", 1, active, 18.5, true},
		{"user 2 fast video overrides general promotion", "doubao-seedance-2-0-fast-260128", "low_video", 2, active, 11, true},
		{"user 6 mini does not stack general promotion", "doubao-seedance-2-0-mini-260615", "low", 6, active, 9.2, true},
		{"user 1 mini video does not stack general promotion", "doubao-seedance-2-0-mini-260615", "low_video", 1, active, 5.6, true},
		{"other user retains fast general promotion", "doubao-seedance-2-0-fast-260128", "low", 3, active, 27.75, true},
		{"missing user retains mini general promotion", "doubao-seedance-2-0-mini-260615", "low", 0, active, 9.2, true},
		{"other user pays base price after general promotion", "doubao-seedance-2-0-fast-260128", "low", 3, lastInstant, 37, true},
		{"fast covers entire final Beijing second", "doubao-seedance-2-0-fast-260128", "low", 6, lastInstant.UTC(), 18.5, true},
		{"mini video covers entire final Beijing second", "doubao-seedance-2-0-mini-260615", "low_video", 2, lastInstant, 5.6, true},
		{"fast expires at Beijing midnight", "doubao-seedance-2-0-fast-260128", "low", 1, expired, 37, true},
		{"mini expires at Beijing midnight", "doubao-seedance-2-0-mini-260615", "low", 6, expired, 23, true},
		{"unrelated model keeps its promotion", "doubao-seedance-2-5-260628", "high", 1, active, 55.44, true},
		{"unknown model is not priced", "unknown", "low", 1, active, 0, false},
		{"unsupported tier is not fabricated", "doubao-seedance-2-0-fast-260128", "high", 1, active, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, ok := GetSeedanceTierPriceWithDiscount(tt.model, tt.tier, tt.user, tt.at)
			require.Equal(t, tt.ok, ok)
			assert.InDelta(t, tt.want, price, 0.000001)
		})
	}
}

func TestSeedanceUserDiscountUsageTiers(t *testing.T) {
	useSeedanceExport(t)
	at := time.Date(2027, time.June, 30, 12, 0, 0, 0, seedanceBeijingLocation)
	for _, userID := range []int{1, 2, 6} {
		for _, modelName := range []string{"doubao-seedance-2-0-fast-260128", "doubao-seedance-2-0-mini-260615"} {
			for _, resolution := range []string{"480p", "720p", "1080p", "4K"} {
				for _, hasVideo := range []bool{false, true} {
					t.Run(fmt.Sprintf("user_%d/%s/%s/video_%t", userID, modelName, resolution, hasVideo), func(t *testing.T) {
						wantTier, wantPrice := "low", 18.5
						if modelName == "doubao-seedance-2-0-mini-260615" {
							wantPrice = 9.2
						}
						if hasVideo {
							wantTier, wantPrice = "low_video", 11
							if modelName == "doubao-seedance-2-0-mini-260615" {
								wantPrice = 5.6
							}
						}
						tier, price, ok := GetSeedanceTierPriceForUsage(modelName, resolution, hasVideo, userID, at)
						require.True(t, ok)
						assert.Equal(t, wantTier, tier)
						assert.InDelta(t, wantPrice, price, 0.000001)
					})
				}
			}
		}
	}
}

// 异步任务必须用提交时的活动价结算，即使完成时活动已结束。
func TestSeedanceUserDiscountFrozenTaskSettlement(t *testing.T) {
	useSeedanceExport(t)
	for _, tt := range []struct {
		model        string
		video        bool
		wantEstimate int
		wantActual   int
	}{
		{"doubao-seedance-2-0-fast-260128", false, 18500, 37000},
		{"doubao-seedance-2-0-fast-260128", true, 11000, 22000},
		{"doubao-seedance-2-0-mini-260615", false, 9200, 18400},
		{"doubao-seedance-2-0-mini-260615", true, 5600, 11200},
	} {
		t.Run(fmt.Sprintf("%s/video_%t", tt.model, tt.video), func(t *testing.T) {
			submittedAt := time.Date(2027, time.June, 30, 23, 59, 59, 0, seedanceBeijingLocation)
			tier, price, ok := GetSeedanceTierPriceForUsage(tt.model, "720p", tt.video, 1, submittedAt)
			require.True(t, ok)
			expression := fmt.Sprintf(`tier(%q, u("tokens") * %s / 1000000)`, tier, strconv.FormatFloat(price, 'f', -1, 64))
			snapshot := &billingexpr.BillingSnapshot{
				ExprString:       expression,
				ExprHash:         billingexpr.ExprHashString(expression),
				GroupRatio:       2,
				QuotaPerUnit:     500000,
				ExprVersion:      1,
				TaskUsageBilling: true,
				EstimatedTier:    tier,
			}
			estimate, err := billingexpr.ComputeTieredQuotaWithRequest(snapshot, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{"tokens": 1000.0}})
			require.NoError(t, err)
			assert.Equal(t, tt.wantEstimate, estimate.ActualQuotaAfterGroup)
			_, expiredPrice, ok := GetSeedanceTierPriceForUsage(tt.model, "720p", tt.video, 1, submittedAt.Add(time.Second))
			require.True(t, ok)
			assert.Greater(t, expiredPrice, price)
			settled, err := billingexpr.ComputeTieredQuotaWithRequest(snapshot, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{"tokens": 2000.0}})
			require.NoError(t, err)
			assert.Equal(t, tt.wantActual, settled.ActualQuotaAfterGroup)
			assert.Nil(t, settled.Clamp)
		})
	}
}

func TestSeedanceUserDiscountOverridesNewGeneralPromotion(t *testing.T) {
	cfg := seedancetest.Load(t)
	cfg.Campaigns = append(cfg.Campaigns, seedance.Campaign{
		Name: "Public", Enabled: true, Audience: "all", Input: "any", Models: []string{"doubao-seedance-2-0-fast-260128", "doubao-seedance-2-0-mini-260615"},
		Start: "2027-06-01T00:00", End: "2027-08-01T00:00", Multiplier: 0.2,
	})
	require.NoError(t, cfg.Validate())
	tests := []struct {
		name  string
		model string
		user  int
		at    time.Time
		want  float64
	}{
		{"fast user 1 keeps five tenths", "doubao-seedance-2-0-fast-260128", 1, time.Date(2027, time.June, 30, 12, 0, 0, 0, seedanceBeijingLocation), 18.5},
		{"fast user 2 keeps five tenths", "doubao-seedance-2-0-fast-260128", 2, time.Date(2027, time.June, 30, 12, 0, 0, 0, seedanceBeijingLocation), 18.5},
		{"mini user 6 keeps four tenths", "doubao-seedance-2-0-mini-260615", 6, time.Date(2027, time.June, 30, 12, 0, 0, 0, seedanceBeijingLocation), 9.2},
		{"fast other user takes general promotion", "doubao-seedance-2-0-fast-260128", 3, time.Date(2027, time.June, 30, 12, 0, 0, 0, seedanceBeijingLocation), 7.4},
		{"fast expired user takes only general promotion", "doubao-seedance-2-0-fast-260128", 1, time.Date(2027, time.July, 1, 0, 0, 0, 0, seedanceBeijingLocation), 7.4},
		{"mini expired user takes only general promotion", "doubao-seedance-2-0-mini-260615", 6, time.Date(2027, time.July, 1, 0, 0, 0, 0, seedanceBeijingLocation), 4.6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quote, ok := cfg.Resolve(tt.model, "720p", false, tt.user, "", tt.at)
			require.True(t, ok)
			assert.InDelta(t, tt.want, quote.Price, 0.000001)
		})
	}
}
