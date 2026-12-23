package settingshttp

import (
	"github.com/gin-gonic/gin"

	settingssecurity "github.com/dujiao-next/internal/modules/settings/schema/security"
)

type NewAPIAuthAdminService interface {
	GetNewAPIAuthSetting() (settingssecurity.NewAPIAuthSetting, error)
	PatchNewAPIAuthSetting(patch settingssecurity.NewAPIAuthSettingPatch) (settingssecurity.NewAPIAuthSetting, error)
	ApplyRuntime(setting settingssecurity.NewAPIAuthSetting)
}

type NewAPIAuthHandler struct {
	newAPIAuth NewAPIAuthAdminService
}

func NewNewAPIAuthHandler(newAPIAuth NewAPIAuthAdminService) *NewAPIAuthHandler {
	if newAPIAuth == nil {
		panic("settings newapi auth handler: newAPIAuth is nil")
	}
	return &NewAPIAuthHandler{newAPIAuth: newAPIAuth}
}

func (h *NewAPIAuthHandler) GetNewAPIAuth(c *gin.Context) {
	respondSecuritySetting(c, h.newAPIAuth.GetNewAPIAuthSetting, settingssecurity.MaskNewAPIAuthSettingForAdmin)
}

func (h *NewAPIAuthHandler) UpdateNewAPIAuth(c *gin.Context) {
	updateSecuritySetting(c, h.newAPIAuth.PatchNewAPIAuthSetting, h.newAPIAuth.ApplyRuntime, settingssecurity.MaskNewAPIAuthSettingForAdmin, settingssecurity.ErrNewAPIAuthConfigInvalid)
}
