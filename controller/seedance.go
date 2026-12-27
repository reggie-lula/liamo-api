package controller

import (
	"errors"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/plugins"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/setting/seedance"
	"github.com/gin-gonic/gin"
)

// Load before serving traffic, then refresh with task plugins on other nodes.
func SyncSeedance() error {
	taskPluginSyncState.Lock()
	defer taskPluginSyncState.Unlock()
	catalog, err := model.ReadSeedanceCatalog(model.DB)
	if err != nil {
		return err
	}
	if catalog.Revision == seedance.Active().Revision {
		return nil
	}
	source, err := plugins.DoubaoSource(&catalog.Config)
	if err != nil {
		return err
	}
	if _, err = jsplugin.DefaultRegistry.RegisterFactory(source, jsplugin.Options{Key: "doubao", Seedance: &catalog.Version}); err != nil {
		return err
	}
	seedance.Publish(&catalog.Version)
	model.InvalidatePricingCache()
	return nil
}

func GetSeedance(c *gin.Context) {
	catalog, err := model.ReadSeedanceCatalog(model.DB)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, catalog)
}

func UpdateSeedance(c *gin.Context) {
	var draft seedance.Version
	if err := common.DecodeJson(http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10), &draft); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := draft.Config.Validate(); err != nil {
		common.ApiError(c, err)
		return
	}
	source, err := plugins.DoubaoSource(&draft.Config)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	taskPluginSyncState.Lock()
	defer taskPluginSyncState.Unlock()
	var catalog *seedance.Catalog
	var version seedance.Version
	_, err = jsplugin.DefaultRegistry.CommitFactory(source, jsplugin.Options{Key: "doubao", Seedance: &version}, func() error {
		saved, saveErr := model.SaveSeedanceCatalog(model.DB, draft.Revision, draft.Config, c.GetInt("id"))
		if saveErr != nil {
			return saveErr
		}
		catalog = saved
		version = saved.Version
		return nil
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	seedance.Publish(&version)
	model.InvalidatePricingCache()
	recordManageAudit(c, "option.update", map[string]any{"key": model.SeedanceOptionKey, "revision": catalog.Revision})
	common.ApiSuccess(c, catalog)
}

func PreviewSeedance(c *gin.Context) {
	var req struct {
		Config     seedance.Config `json:"config"`
		Model      string          `json:"model"`
		Resolution string          `json:"resolution"`
		Video      bool            `json:"video"`
		User       int             `json:"user"`
		Group      string          `json:"group"`
		At         string          `json:"at"`
		Tokens     int             `json:"tokens"`
	}
	if err := common.DecodeJson(http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10), &req); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := req.Config.Validate(); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.Tokens < 1 || req.Tokens > 1_000_000_000 || req.User < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid token count or user ID"})
		return
	}
	now := time.Now()
	if req.At != "" {
		at, err := time.ParseInLocation(seedance.TimeLayout, req.At, seedance.Beijing)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		now = at
	}
	userGroup := "default"
	if req.User > 0 {
		account, err := model.GetUserById(req.User, false)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		userGroup = account.Group
	}
	if req.Group == "" {
		req.Group = userGroup
	}
	ratio, ok := ratio_setting.GetGroupGroupRatio(userGroup, req.Group)
	if !ok {
		ratio = ratio_setting.GetGroupRatio(req.Group)
	}
	quote, ok := req.Config.Resolve(req.Model, req.Resolution, req.Video, req.User, userGroup, now)
	if !ok {
		common.ApiErrorMsg(c, "Model or resolution unavailable")
		return
	}
	cost, _, err := billingexpr.RunExprWithRequest(quote.Expression(), billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{"tokens": float64(req.Tokens)}})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	quota, clamp := common.QuotaRoundChecked(cost * common.QuotaPerUnit * ratio)
	if clamp != nil || quota < 0 || common.QuotaPerUnit <= 0 {
		common.ApiError(c, errors.New("quota out of range"))
		return
	}
	common.ApiSuccess(c, gin.H{"quote": quote, "group_ratio": ratio, "quota": quota, "amount": float64(quota) / common.QuotaPerUnit})
}
