package seedance_test

import (
	"math"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/internal/seedancetest"
	"github.com/QuantumNous/new-api/setting/seedance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCampaignSelection(t *testing.T) {
	cfg := seedancetest.Load(t)
	const id = "doubao-seedance-2-6-flash-261215"
	now := time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC)
	public := seedance.Campaign{Name: "Public", Enabled: true, Models: []string{id}, Audience: "all", Input: "video", Resolutions: []string{"480p"}, Start: "2026-12-25T14:00", End: "2026-12-25T15:00", Priority: 9999, Multiplier: 0.25}
	group := public
	group.Name = "Partner"
	group.Audience = "group"
	group.Groups = []string{"partner"}
	group.Priority = 0
	group.Multiplier = 0.5
	personal := public
	personal.Audience = "user"
	personal.UserIDs = []int{7}
	personal.Name = "User"
	personal.Priority = 0
	personal.Multiplier = 0.8
	priority := personal
	priority.Name = "Priority"
	priority.Priority = 1
	priority.Multiplier = 0.75
	tie := priority
	tie.Name = "Tie"
	tie.Multiplier = 0.3
	cfg.Campaigns = append(cfg.Campaigns, public, group, personal, priority, tie)
	require.NoError(t, cfg.Validate())
	for _, tc := range []struct {
		name       string
		user       int
		group, res string
		video      bool
		at         time.Time
		want       float64
		offer      string
	}{
		{"exclusive end", 7, "partner", "480p", true, now.Add(time.Hour), 19, ""},
		{"before start", 7, "partner", "480p", true, now.Add(-time.Second), 19, ""},
		{"inclusive start", 7, "partner", "480p", true, now, 14.25, "Priority"},
		{"account group", 5, "partner", "480p", true, now, 9.5, "Partner"},
		{"public", 5, "other", "480p", true, now, 4.75, "Public"},
		{"wrong input", 7, "partner", "480p", false, now, 31, ""},
		{"wrong tier", 7, "partner", "720p", true, now, 17, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, ok := cfg.Resolve(id, tc.res, tc.video, tc.user, tc.group, tc.at)
			require.True(t, ok)
			assert.Equal(t, tc.want, q.Price)
			assert.Equal(t, tc.offer, q.Campaign)
		})
	}
	cfg.Campaigns[len(cfg.Campaigns)-2].Enabled = false
	q, ok := cfg.Resolve(id, "480p", true, 7, "partner", now)
	require.True(t, ok)
	assert.Equal(t, "Tie", q.Campaign)
}

func TestCatalogRejectsUnsafeChanges(t *testing.T) {
	for name, change := range map[string]func(*seedance.Config){
		"zero price":         func(c *seedance.Config) { c.Models[0].Prices["720p"] = seedance.Rate{Video: 1} },
		"negative discount":  func(c *seedance.Config) { c.Campaigns[0].Multiplier = -1 },
		"nan discount":       func(c *seedance.Config) { c.Campaigns[0].Multiplier = math.NaN() },
		"infinite estimate":  func(c *seedance.Config) { c.Models[4].EstimateFactor = math.Inf(1) },
		"unsafe duration":    func(c *seedance.Config) { c.Models[4].MaxSeconds = 3601 },
		"duplicate":          func(c *seedance.Config) { c.Models = append(c.Models, c.Models[0]) },
		"missing models":     func(c *seedance.Config) { c.Models = nil },
		"missing default":    func(c *seedance.Config) { delete(c.Models[0].Prices, "720p") },
		"invalid alias":      func(c *seedance.Config) { c.Models[3].Prices["720p"].AliasRatios.Video = -1 },
		"legacy edit":        func(c *seedance.Config) { c.Models[0].Auto, c.Models[0].Edit = true, true },
		"empty audience":     func(c *seedance.Config) { c.Campaigns[0].UserIDs = nil },
		"ambiguous audience": func(c *seedance.Config) { c.Campaigns[0].Audience = "all" },
		"inverted window":    func(c *seedance.Config) { c.Campaigns[0].Start = c.Campaigns[0].End },
		"unpriced tier":      func(c *seedance.Config) { c.Campaigns[0].Resolutions = []string{"4k"} },
		"missing model":      func(c *seedance.Config) { c.Campaigns[0].Models = []string{"unknown"} },
	} {
		t.Run(name, func(t *testing.T) { cfg := seedancetest.Load(t); change(&cfg); require.Error(t, cfg.Validate()) })
	}
}

func TestResolutionAndCampaignGuards(t *testing.T) {
	cfg := seedancetest.Load(t)
	m := &cfg.Models[3]
	m.Prices["8k"] = seedance.Rate{Normal: 40, Video: 25}
	m.DefaultResolution = "8k"
	delete(m.Prices, "720p")
	require.NoError(t, cfg.Validate())
	q, ok := cfg.Resolve(m.ID, "8K", true, 1, "default", time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC))
	require.True(t, ok)
	assert.Equal(t, "8k_video", q.Tier)
	assert.Equal(t, 25.0, q.Price)
	_, ok = cfg.Resolve(m.ID, "720p", false, 1, "default", time.Now())
	assert.False(t, ok)
	delete(m.Prices, "1080p")
	require.ErrorContains(t, cfg.Validate(), "1080p")
	cfg.Campaigns[4].Enabled = false
	require.NoError(t, cfg.Validate())
	m.Removed = true
	require.Error(t, cfg.Validate())
	for _, r := range []string{"0k", "17k", "8641p", "1080", "8K", "1.5k", "__proto__", "999999999999k"} {
		_, _, ok := seedance.ResolutionDimensions(r)
		assert.False(t, ok, r)
	}
}

func TestSeedanceCatalogCanStartEmptyOrWithOnlyANewModel(t *testing.T) {
	cfg := seedance.DefaultConfig()
	require.NoError(t, cfg.Validate())
	require.Empty(t, cfg.Models)
	require.Empty(t, cfg.Campaigns)
	export := seedancetest.Load(t)
	require.Len(t, export.Models, 7)
	require.Len(t, export.Campaigns, 5)
	m := export.Models[0]
	m.ID = "doubao-seedance-3-0-test"
	cfg.Models = []seedance.Model{m}
	require.NoError(t, cfg.Validate())
	_, ok := cfg.Resolve(export.Models[0].ID, "720p", false, 1, "", time.Time{})
	assert.False(t, ok)
	q, ok := cfg.Resolve(m.ID, "720p", false, 1, "", time.Time{})
	require.True(t, ok)
	assert.Equal(t, m.Prices["720p"].Normal, q.Price)
}
