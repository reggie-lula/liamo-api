package plugins

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/seedance"

	"github.com/QuantumNous/new-api/pkg/jsplugin"
)

//go:embed tasks/*/plugin.js
var taskPlugins embed.FS

func init() {
	entries, err := fs.ReadDir(taskPlugins, "tasks")
	if err != nil {
		panic(fmt.Sprintf("read embedded task plugins: %v", err))
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		key := entry.Name()
		source, sourceErr := Source(key)
		if sourceErr != nil {
			panic(fmt.Sprintf("read embedded task plugin %s: %v", key, sourceErr))
		}
		options := jsplugin.Options{Key: key}
		if key == "doubao" {
			options.Seedance = seedance.Active()
		}
		if _, registerErr := jsplugin.DefaultRegistry.RegisterFactory(source, options); registerErr != nil {
			panic(fmt.Sprintf("register embedded task plugin %s: %v", key, registerErr))
		}
	}
}

// Source returns the embedded factory source for a task plugin key.
func Source(key string) (string, error) {
	if key == "doubao" {
		return DoubaoSource(&seedance.Active().Config)
	}
	source, err := taskPlugins.ReadFile("tasks/" + key + "/plugin.js")
	if err != nil {
		return "", err
	}
	return string(source), nil
}

// DoubaoSource exposes capabilities and relative alias ratios. Token prices and
// account-specific offers remain in Go, outside the JavaScript sandbox.
func DoubaoSource(cfg *seedance.Config) (string, error) {
	source, err := taskPlugins.ReadFile("tasks/doubao/plugin.js")
	if err != nil {
		return "", err
	}
	profiles := make(map[string]any, len(cfg.Models))
	dimensions := map[string][2]int{}
	for _, m := range cfg.Models {
		ratios := map[string]seedance.AliasRatios{}
		for r := range m.Prices {
			if pair, ok := m.PerCallRatios(r); ok {
				ratios[r] = pair
			}
			w, h, ok := seedance.ResolutionDimensions(r)
			if !ok {
				return "", fmt.Errorf("invalid Seedance resolution %s", r)
			}
			dimensions[r] = [2]int{w, h}
		}
		profiles[m.ID] = map[string]any{
			"alias_ratios": ratios,
			"removed":      m.Removed, "default_resolution": m.DefaultResolution, "enabled": m.Enabled, "legacy": m.Legacy, "edit": m.Edit, "extend": m.Extend, "auto": m.Auto,
			"min_seconds": m.MinSeconds, "max_seconds": m.MaxSeconds, "max_videos": m.MaxVideos,
			"estimate_factor": m.EstimateFactor, "resolutions": slices.Sorted(maps.Keys(m.Prices)),
		}
	}
	data, err := common.Marshal(profiles)
	if err != nil {
		return "", err
	}
	sizes, err := common.Marshal(dimensions)
	if err != nil {
		return "", err
	}
	return strings.NewReplacer("/*managed*/ {}", string(data), "/*dimensions*/ {}", string(sizes)).Replace(string(source)), nil
}
