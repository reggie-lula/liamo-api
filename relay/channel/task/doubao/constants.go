package doubao

import (
	"strings"
	"time"

	"github.com/QuantumNous/new-api/setting/seedance"
)

var standardModels = []string{
	"doubao-seedance-1-0-pro-250528",
	"doubao-seedance-1-0-lite-t2v",
	"doubao-seedance-1-0-lite-i2v",
	"doubao-seedance-1-5-pro-251215",
}

var ChannelName = "doubao-video"

// GetVideoInputRatio preserves the 2.0 adaptor's base (720p without video).
// Unsupported combinations keep the original neutral ratio.
func GetVideoInputRatio(modelName, resolution string, hasVideo bool) (float64, bool) {
	m := seedance.Active().Config.Find(modelName)
	if m == nil || !m.Legacy || !m.Enabled {
		return 0, false
	}
	res := strings.ToLower(strings.TrimSpace(resolution))
	if res == "" {
		res = m.DefaultTier()
	}
	ratios, ok := m.PerCallRatios(res)
	if !ok {
		return 1, true
	}
	if hasVideo {
		return ratios.Video, true
	}
	return ratios.Normal, true
}

var seedanceBeijingLocation = seedance.Beijing

func GetSeedanceTierPrice(modelName string) (map[string]float64, bool) {
	m := seedance.Active().Config.Find(modelName)
	if m == nil || !m.Enabled {
		return nil, false
	}
	prices := make(map[string]float64)
	for r, p := range m.Prices {
		prices[m.Tier(r, false)] = p.Normal
		prices[m.Tier(r, true)] = p.Video
	}
	return prices, true
}

func GetSeedanceTierPriceWithDiscount(modelName, tierKey string, userID int, now time.Time) (float64, bool) {
	resolution := map[string]string{"low": "720p", "high": "1080p", "ultra": "4k", "480p": "480p"}[strings.TrimSuffix(tierKey, "_video")]
	if resolution == "" {
		resolution = strings.TrimSuffix(tierKey, "_video")
	}
	q, ok := seedance.Active().Config.Resolve(modelName, resolution, strings.HasSuffix(tierKey, "_video"), userID, "", now)
	if !ok || q.Tier != tierKey {
		return 0, false
	}
	return q.Price, true
}

func GetSeedanceTierPriceForUsage(modelName, resolution string, hasVideo bool, userID int, now time.Time) (string, float64, bool) {
	cfg := &seedance.Active().Config
	q, ok := cfg.Resolve(modelName, resolution, hasVideo, userID, "", now)
	// Some older records report HD for a low-only model. New submissions
	// use Config.Resolve directly and never get this historical fallback.
	m := cfg.Find(modelName)
	if !ok && m != nil && m.Legacy && m.DefaultTier() == "720p" && len(m.Prices) == 2 && m.Prices["480p"].Normal > 0 &&
		(strings.EqualFold(resolution, "1080p") || strings.EqualFold(resolution, "4k")) {
		q, ok = cfg.Resolve(modelName, "720p", hasVideo, userID, "", now)
	}
	return q.Tier, q.Price, ok
}
