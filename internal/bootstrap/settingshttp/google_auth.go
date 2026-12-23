package settingsbootstrap

import (
	"github.com/dujiao-next/internal/config"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingssecurity "github.com/dujiao-next/internal/modules/settings/schema/security"
)

type googleAuthRuntime interface {
	SetConfig(config.GoogleAuthConfig)
}

type settingsGoogleAuthAdapter struct {
	settings   *settingsapp.Service
	cfg        *config.Config
	googleAuth googleAuthRuntime
}

func (a settingsGoogleAuthAdapter) GetGoogleAuthSetting() (settingssecurity.GoogleAuthSetting, error) {
	return a.settings.GetGoogleAuthSetting(a.cfg.GoogleAuth)
}

func (a settingsGoogleAuthAdapter) PatchGoogleAuthSetting(patch settingssecurity.GoogleAuthSettingPatch) (settingssecurity.GoogleAuthSetting, error) {
	return a.settings.PatchGoogleAuthSetting(a.cfg.GoogleAuth, patch)
}

func (a settingsGoogleAuthAdapter) ApplyRuntime(setting settingssecurity.GoogleAuthSetting) {
	runtimeCfg := settingssecurity.GoogleAuthSettingToConfig(setting)
	if a.googleAuth != nil {
		a.googleAuth.SetConfig(runtimeCfg)
	}
}

type newAPIAuthRuntime interface {
	SetConfig(config.NewAPIAuthConfig)
}

type settingsNewAPIAuthAdapter struct {
	settings   *settingsapp.Service
	cfg        *config.Config
	newAPIAuth newAPIAuthRuntime
}

func (a settingsNewAPIAuthAdapter) GetNewAPIAuthSetting() (settingssecurity.NewAPIAuthSetting, error) {
	return a.settings.GetNewAPIAuthSetting(a.cfg.NewAPIAuth)
}

func (a settingsNewAPIAuthAdapter) PatchNewAPIAuthSetting(patch settingssecurity.NewAPIAuthSettingPatch) (settingssecurity.NewAPIAuthSetting, error) {
	return a.settings.PatchNewAPIAuthSetting(a.cfg.NewAPIAuth, patch)
}

func (a settingsNewAPIAuthAdapter) ApplyRuntime(setting settingssecurity.NewAPIAuthSetting) {
	runtimeCfg := settingssecurity.NewAPIAuthSettingToConfig(setting)
	if a.newAPIAuth != nil {
		a.newAPIAuth.SetConfig(runtimeCfg)
	}
}
