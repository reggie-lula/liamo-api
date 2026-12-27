package model

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/internal/seedancetest"
	"github.com/QuantumNous/new-api/setting/seedance"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestSeedanceCatalogStorage(t *testing.T) {
	original := common.MainDatabaseType()
	t.Cleanup(func() { common.SetMainDatabaseType(original) })
	engines := []gorm.Dialector{sqlite.Open(":memory:")}
	if dsn := os.Getenv("SEEDANCE_TEST_MYSQL"); dsn != "" {
		engines = append(engines, mysql.Open(dsn))
	}
	if dsn := os.Getenv("SEEDANCE_TEST_POSTGRES"); dsn != "" {
		engines = append(engines, postgres.Open(dsn))
	}
	for _, engine := range engines {
		t.Run(engine.Name(), func(t *testing.T) {
			common.SetMainDatabaseType(common.DatabaseType(engine.Name()))
			db, err := gorm.Open(engine, &gorm.Config{NamingStrategy: schema.NamingStrategy{TablePrefix: fmt.Sprintf("test_seedance_%d_", time.Now().UnixNano())}})
			require.NoError(t, err)
			sqlDB, err := db.DB()
			require.NoError(t, err)
			sqlDB.SetMaxOpenConns(1)
			defer sqlDB.Close()
			query := "SELECT VERSION()"
			if engine.Name() == "sqlite" {
				query = "SELECT sqlite_version()"
			}
			var version string
			require.NoError(t, db.Raw(query).Scan(&version).Error)
			t.Log(version)
			require.NoError(t, db.Migrator().CreateTable(&Option{}))
			defer db.Migrator().DropTable(&Option{})
			require.NoError(t, db.Create(&Option{Key: "ModelRatio", Value: "original"}).Error)
			initial, err := ReadSeedanceCatalog(db)
			require.NoError(t, err)
			assert.Zero(t, initial.Revision)
			assert.Equal(t, seedance.DefaultConfig(), initial.Config)
			assert.Empty(t, initial.Config.Models)
			assert.Empty(t, initial.Config.Campaigns)
			var count int64
			require.NoError(t, db.Model(&Option{}).Where(&Option{Key: SeedanceOptionKey}).Count(&count).Error)
			assert.Zero(t, count)
			imported, err := SaveSeedanceCatalog(db, 0, seedancetest.Load(t), 19)
			require.NoError(t, err)
			require.Len(t, imported.History, 1)
			assert.Equal(t, initial.Version, imported.History[0])
			draft := seedancetest.Load(t)
			draft.Models[0].Prices["8k"] = seedance.Rate{Normal: 63.125, Video: 22}
			draft.Models[0].DefaultResolution = "8k"
			delete(draft.Models[0].Prices, "720p")
			draft.Models[1].Removed = true
			draft.Models[1].Enabled = false
			first, err := SaveSeedanceCatalog(db, 1, draft, 19)
			require.NoError(t, err)
			assert.Equal(t, 2, first.Revision)
			assert.Equal(t, 19, first.UpdatedBy)
			require.Len(t, first.History, 2)
			assert.Equal(t, imported.Version, first.History[0])
			_, err = SaveSeedanceCatalog(db, 0, seedance.DefaultConfig(), 18)
			require.ErrorContains(t, err, "Reload")
			bad := seedancetest.Load(t)
			bad.Campaigns[0].Multiplier = -0.2
			_, err = SaveSeedanceCatalog(db, 2, bad, 19)
			require.Error(t, err)
			saved, err := ReadSeedanceCatalog(db)
			require.NoError(t, err)
			assert.Equal(t, first, saved)
			_, err = SaveSeedanceCatalog(db, 2, saved.History[0].Config, 19)
			require.NoError(t, err)
			restored, err := ReadSeedanceCatalog(db)
			require.NoError(t, err)
			assert.Equal(t, 3, restored.Revision)
			assert.Equal(t, seedancetest.Load(t), restored.Config)
			var untouched Option
			require.NoError(t, db.Where(&Option{Key: "ModelRatio"}).First(&untouched).Error)
			assert.Equal(t, "original", untouched.Value)
		})
	}
	require.Error(t, UpdateOption(SeedanceOptionKey, "{}"))
}
