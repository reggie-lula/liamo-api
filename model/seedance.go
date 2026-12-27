package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/seedance"
	"gorm.io/gorm"
)

const SeedanceOptionKey = "seedance.catalog"

func ReadSeedanceCatalog(db *gorm.DB) (*seedance.Catalog, error) {
	option := Option{Key: SeedanceOptionKey}
	result := db.Where(&option).Limit(1).Find(&option)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return &seedance.Catalog{Version: seedance.Version{Config: seedance.DefaultConfig()}, History: []seedance.Version{}}, nil
	}
	var catalog seedance.Catalog
	if err := common.UnmarshalJsonStr(option.Value, &catalog); err != nil {
		return nil, err
	}
	if catalog.Revision < 1 {
		return nil, errors.New("invalid Seedance revision")
	}
	if err := catalog.Config.Validate(); err != nil {
		return nil, err
	}
	return &catalog, nil
}

// Share the existing options table without putting private offers in OptionMap.
// Keep the previous versions in the same row so rollback is an ordinary edit.
func SaveSeedanceCatalog(db *gorm.DB, expected int, cfg seedance.Config, admin int) (*seedance.Catalog, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	// JSON clients may omit unused filters. Serialize empty filters as arrays so
	// the same document can be opened in the UI and exported again.
	for i := range cfg.Campaigns {
		c := &cfg.Campaigns[i]
		if c.UserIDs == nil {
			c.UserIDs = []int{}
		}
		if c.Groups == nil {
			c.Groups = []string{}
		}
		if c.Resolutions == nil {
			c.Resolutions = []string{}
		}
	}
	encoded, err := common.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	if len(encoded) > 30000 {
		return nil, errors.New("Seedance configuration exceeds 30 KB")
	}
	var next *seedance.Catalog
	err = db.Transaction(func(tx *gorm.DB) error {
		old, err := ReadSeedanceCatalog(lockForUpdate(tx))
		if err != nil {
			return err
		}
		if expected != old.Revision {
			return fmt.Errorf("Seedance settings changed (v%d). Reload before saving", old.Revision)
		}
		for _, m := range old.Config.Models {
			if cfg.Find(m.ID) == nil {
				return fmt.Errorf("disable published model %s instead of removing it", m.ID)
			}
		}
		next = &seedance.Catalog{Version: seedance.Version{Revision: expected + 1, Config: cfg, UpdatedBy: admin, UpdatedAt: time.Now().Unix()}, History: append([]seedance.Version{old.Version}, old.History...)}
		next.History = next.History[:min(3, len(next.History))]
		var value []byte
		for {
			value, err = common.Marshal(next)
			if err != nil {
				return err
			}
			if len(value) <= 64000 {
				break
			}
			if len(next.History) <= 1 {
				return errors.New("Seedance settings exceed storage limit")
			}
			next.History = next.History[:len(next.History)-1]
		}
		option := Option{Key: SeedanceOptionKey, Value: string(value)}
		if expected == 0 {
			return tx.Create(&option).Error
		}
		result := tx.Model(&option).Update("value", option.Value)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("Seedance settings changed. Reload before saving")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return next, nil
}
