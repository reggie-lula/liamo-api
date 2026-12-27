// Package seedancetest loads the migration export for regression tests only.
package seedancetest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/seedance"
	"github.com/stretchr/testify/require"
)

// Load returns a fresh catalog for each test. Locate it from the test working
// directory so this also works with trimmed build paths.
func Load(t testing.TB) seedance.Config {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err = os.Stat(filepath.Join(dir, "go.mod")); err == nil || dir == filepath.Dir(dir) {
			break
		}
		dir = filepath.Dir(dir)
	}
	data, err := os.ReadFile(filepath.Join(dir, "configs", "seedance.json"))
	require.NoError(t, err)
	var cfg seedance.Config
	require.NoError(t, common.Unmarshal(data, &cfg))
	require.NoError(t, cfg.Validate())
	return cfg
}
