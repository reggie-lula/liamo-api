// Package seedance holds the immutable catalog used for submission and price previews.
package seedance

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var Beijing = time.FixedZone("Asia/Shanghai", 8*60*60)

const TimeLayout = "2006-01-02T15:04"

// AliasRatios apply only to existing per-call model aliases outside the
// Seedance catalog. Managed tasks always use the absolute token prices.
type AliasRatios struct {
	Normal float64 `json:"normal"`
	Video  float64 `json:"video"`
}

type Rate struct {
	AliasRatios *AliasRatios `json:"alias_ratios,omitempty"`
	Normal      float64      `json:"normal"`
	Video       float64      `json:"video"`
}
type Model struct {
	ID                string          `json:"id"`
	Enabled           bool            `json:"enabled"`
	Removed           bool            `json:"removed,omitempty"`
	DefaultResolution string          `json:"default_resolution,omitempty"`
	Legacy            bool            `json:"legacy"`
	MinSeconds        int             `json:"min_seconds"`
	MaxSeconds        int             `json:"max_seconds"`
	Auto              bool            `json:"auto"`
	Edit              bool            `json:"edit"`
	Extend            bool            `json:"extend"`
	MaxVideos         int             `json:"max_videos"`
	EstimateFactor    float64         `json:"estimate_factor"`
	Prices            map[string]Rate `json:"prices"`
}
type Campaign struct {
	Name        string   `json:"name"`
	Enabled     bool     `json:"enabled"`
	Models      []string `json:"models"`
	Audience    string   `json:"audience"`
	UserIDs     []int    `json:"user_ids"`
	Groups      []string `json:"groups"`
	Resolutions []string `json:"resolutions"`
	Input       string   `json:"input"`
	Priority    int      `json:"priority"`
	Multiplier  float64  `json:"multiplier"`
	Start       string   `json:"start"`
	End         string   `json:"end"`
}
type Config struct {
	Models    []Model    `json:"models"`
	Campaigns []Campaign `json:"campaigns"`
}
type Version struct {
	Revision  int    `json:"revision"`
	Config    Config `json:"config"`
	UpdatedAt int64  `json:"updated_at"`
	UpdatedBy int    `json:"updated_by"`
}
type Catalog struct {
	Version
	History []Version `json:"history"`
}
type Quote struct {
	Tier       string  `json:"tier"`
	Base       float64 `json:"base"`
	Multiplier float64 `json:"multiplier"`
	Price      float64 `json:"price"`
	Campaign   string  `json:"campaign"`
}

var active atomic.Pointer[Version]
var modelID = regexp.MustCompile(`^doubao-seedance-([2-9]|[1-9][0-9]+)-[a-z0-9]+(-[a-z0-9]+)*$`)
var resolutionName = regexp.MustCompile(`^([1-9][0-9]{0,3})(p|k)$`)
var tiers = map[string]string{"480p": "480p", "720p": "low", "1080p": "high", "4k": "ultra"}

func init() {
	Publish(&Version{Config: DefaultConfig()})
}

// A new installation has no managed prices until the administrator imports
// or creates a catalog. Never fall back to a previously shipped price list.
func DefaultConfig() Config {
	return Config{Models: []Model{}, Campaigns: []Campaign{}}
}

// Standard Seedance 1.x models use ordinary platform pricing. Later generations
// need an explicit price, even if an old channel still advertises the model.
func IsManagedID(id string) bool {
	return modelID.MatchString(id)
}

func Active() *Version   { return active.Load() }
func Publish(v *Version) { active.Store(v) }

func (cfg *Config) Find(id string) *Model {
	for i := range cfg.Models {
		if cfg.Models[i].ID == id {
			return &cfg.Models[i]
		}
	}
	return nil
}

// ResolutionDimensions gives the bounded 16:9 estimate used before Ark
// returns actual usage. A K tier scales the original UHD 4K dimensions.
func ResolutionDimensions(name string) (int, int, bool) {
	match := resolutionName.FindStringSubmatch(name)
	if match == nil {
		return 0, 0, false
	}
	n, _ := strconv.Atoi(match[1])
	if match[2] == "k" {
		if n > 16 {
			return 0, 0, false
		}
		return 960 * n, 540 * n, true
	}
	if n < 100 || n > 8640 {
		return 0, 0, false
	}
	return ((8*n + 8) / 9) * 2, n, true
}

// An omitted setting keeps the behavior of catalogs created before defaults
// were editable. An explicit default is also forwarded to the upstream.
func (m *Model) DefaultTier() string {
	if m.DefaultResolution != "" {
		return m.DefaultResolution
	}
	return "720p"
}

// PerCallRatios preserves legacy channel aliases with standard per-call billing.
// These ratios never participate in managed token pricing or campaign selection.
func (m *Model) PerCallRatios(resolution string) (AliasRatios, bool) {
	rate, ok := m.Prices[resolution]
	if !ok {
		return AliasRatios{}, false
	}
	if rate.AliasRatios != nil {
		return *rate.AliasRatios, true
	}
	if !m.Legacy {
		return AliasRatios{}, false
	}
	base := m.Prices[m.DefaultTier()].Normal
	if base <= 0 {
		return AliasRatios{}, false
	}
	return AliasRatios{Normal: rate.Normal / base, Video: rate.Video / base}, true
}

func validNumber(n, min, max float64) bool {
	return !math.IsNaN(n) && n >= min && n <= max
}

func (cfg *Config) Validate() error {
	if cfg.Models == nil || cfg.Campaigns == nil {
		return fmt.Errorf("models and campaigns must be arrays")
	}
	if len(cfg.Models) > 100 || len(cfg.Campaigns) > 200 {
		return fmt.Errorf("too many models or campaigns")
	}
	seen := map[string]bool{}
	for _, m := range cfg.Models {
		if !IsManagedID(m.ID) || len(m.ID) > 100 || seen[m.ID] {
			return fmt.Errorf("invalid or duplicate model %q", m.ID)
		}
		seen[m.ID] = true
		if m.MinSeconds < 1 || m.MaxSeconds > 30 || m.MinSeconds > m.MaxSeconds || m.MaxVideos < 1 || m.MaxVideos > 10 || (m.Edit && !m.Auto) || !validNumber(m.EstimateFactor, 0.01, 100) {
			return fmt.Errorf("%s: invalid capabilities or estimate factor", m.ID)
		}
		if m.Removed && m.Enabled {
			return fmt.Errorf("%s: removed models must be disabled", m.ID)
		}
		if _, ok := m.Prices[m.DefaultTier()]; !ok {
			return fmt.Errorf("%s: missing default resolution %s", m.ID, m.DefaultTier())
		}
		if m.Legacy && (m.Edit || m.Extend || m.Auto) {
			return fmt.Errorf("%s: unsupported legacy capabilities", m.ID)
		}
		for r, p := range m.Prices {
			if a := p.AliasRatios; a != nil && (!validNumber(a.Normal, 0.000001, 1e6) || !validNumber(a.Video, 0.000001, 1e6)) {
				return fmt.Errorf("%s: invalid alias ratios for %s", m.ID, r)
			}
			if _, _, ok := ResolutionDimensions(r); !ok || !validNumber(p.Normal, 0.000001, 1e6) || !validNumber(p.Video, 0.000001, 1e6) {
				return fmt.Errorf("%s: invalid price for %s", m.ID, r)
			}
		}
	}
	for i, c := range cfg.Campaigns {
		if err := c.validate(cfg); err != nil {
			return fmt.Errorf("campaign %d (%s): %w", i+1, c.Name, err)
		}
	}
	return nil
}

func (c Campaign) validate(cfg *Config) error {
	if strings.TrimSpace(c.Name) == "" || len(c.Name) > 160 || len(c.Models) == 0 || !validNumber(c.Multiplier, 0.000001, 1) || c.Priority < 0 || c.Priority > 9999 {
		return fmt.Errorf("invalid name, models, multiplier or priority")
	}
	if c.Input != "any" && c.Input != "none" && c.Input != "video" {
		return fmt.Errorf("invalid input")
	}
	for _, id := range c.Models {
		m := cfg.Find(id)
		if m == nil {
			return fmt.Errorf("unknown model %s", id)
		}
		for _, r := range c.Resolutions {
			if _, _, valid := ResolutionDimensions(r); !valid {
				return fmt.Errorf("invalid resolution %q", r)
			}
			if _, ok := m.Prices[r]; !ok && c.Enabled {
				return fmt.Errorf("%s does not support %s", id, r)
			}
		}
	}
	if c.Audience != "all" && c.Audience != "user" && c.Audience != "group" || (c.Audience == "user") != (len(c.UserIDs) > 0) || (c.Audience == "group") != (len(c.Groups) > 0) {
		return fmt.Errorf("invalid audience")
	}
	for _, id := range c.UserIDs {
		if id <= 0 || int64(id) > 9007199254740991 {
			return fmt.Errorf("invalid user ID")
		}
	}
	for _, g := range c.Groups {
		if g == "" || strings.TrimSpace(g) != g {
			return fmt.Errorf("invalid group")
		}
	}
	end, err := time.ParseInLocation(TimeLayout, c.End, Beijing)
	if err != nil {
		return fmt.Errorf("invalid end time")
	}
	if c.Start != "" {
		start, err := time.ParseInLocation(TimeLayout, c.Start, Beijing)
		if err != nil || !start.Before(end) {
			return fmt.Errorf("invalid start time")
		}
	}
	return nil
}

// Keep the original tier labels for models with a combined 480p / 720p rate.
func (m *Model) Tier(resolution string, video bool) string {
	tier := tiers[resolution]
	if tier == "" {
		tier = resolution
	}
	if low, ok := m.Prices["720p"]; ok && resolution == "480p" && m.Prices[resolution].Normal == low.Normal && m.Prices[resolution].Video == low.Video {
		tier = "low"
	}
	if video {
		tier += "_video"
	}
	return tier
}

func (cfg *Config) Resolve(id, resolution string, video bool, user int, group string, at time.Time) (Quote, bool) {
	m := cfg.Find(id)
	if m == nil || !m.Enabled || m.Removed {
		return Quote{}, false
	}
	r := strings.ToLower(strings.TrimSpace(resolution))
	if r == "" {
		r = m.DefaultTier()
	}
	p, ok := m.Prices[r]
	if !ok {
		return Quote{}, false
	}
	q := Quote{Tier: m.Tier(r, video), Base: p.Normal, Multiplier: 1}
	input := "none"
	if video {
		q.Base = p.Video
		input = "video"
	}
	now := at.In(Beijing).Format(TimeLayout)
	best := -1
	for _, c := range cfg.Campaigns {
		if !c.Enabled || now < c.Start || now >= c.End || !slices.Contains(c.Models, id) || (c.Input != "any" && c.Input != input) || (len(c.Resolutions) > 0 && !slices.Contains(c.Resolutions, r)) {
			continue
		}
		rank := c.Priority
		switch c.Audience {
		case "user":
			if !slices.Contains(c.UserIDs, user) {
				continue
			}
			rank += 20000
		case "group":
			if !slices.Contains(c.Groups, group) {
				continue
			}
			rank += 10000
		case "all":
		default:
			continue
		}
		// First in list wins ties. An account-specific offer always outranks a public one.
		if rank > best {
			best = rank
			q.Multiplier = c.Multiplier
			q.Campaign = c.Name
		}
	}
	q.Price = q.Base * q.Multiplier
	return q, q.Price > 0
}

func (q Quote) Expression() string {
	return fmt.Sprintf(`tier(%q, u("tokens") * %s / 1000000)`, q.Tier, strconv.FormatFloat(q.Price, 'f', -1, 64))
}
