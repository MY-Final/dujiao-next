package settingssecurity

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/config"
	settingsvalue "github.com/dujiao-next/internal/modules/settings/schema/value"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

var ErrNewAPIAuthConfigInvalid = errors.New("newapi auth config invalid")

type NewAPIAuthSetting struct {
	Enabled          bool   `json:"enabled"`
	Issuer           string `json:"issuer"`
	StorefrontOrigin string `json:"storefront_origin"`
	ClientID         string `json:"client_id"`
	ClientSecret     string `json:"client_secret"`
}

type NewAPIAuthSettingPatch struct {
	Enabled          *bool   `json:"enabled"`
	Issuer           *string `json:"issuer"`
	StorefrontOrigin *string `json:"storefront_origin"`
	ClientID         *string `json:"client_id"`
	ClientSecret     *string `json:"client_secret"`
}

func DefaultNewAPIAuthSetting(cfg config.NewAPIAuthConfig) NewAPIAuthSetting {
	return NormalizeNewAPIAuthSetting(NewAPIAuthSetting{
		Enabled:          cfg.Enabled,
		Issuer:           cfg.Issuer,
		StorefrontOrigin: cfg.StorefrontOrigin,
		ClientID:         cfg.ClientID,
		ClientSecret:     cfg.ClientSecret,
	})
}

func NormalizeNewAPIAuthSetting(setting NewAPIAuthSetting) NewAPIAuthSetting {
	setting.Issuer = strings.TrimSpace(setting.Issuer)
	setting.StorefrontOrigin = strings.TrimSpace(setting.StorefrontOrigin)
	setting.ClientID = strings.TrimSpace(setting.ClientID)
	setting.ClientSecret = strings.TrimSpace(setting.ClientSecret)
	return setting
}

func ValidateNewAPIAuthSetting(setting NewAPIAuthSetting) error {
	normalized := NormalizeNewAPIAuthSetting(setting)
	if !normalized.Enabled {
		return nil
	}
	if !NewAPIAuthSettingToConfig(normalized).Valid() {
		return fmt.Errorf("%w: Issuer、回调来源、Client ID 与 Client Secret 需满足 OIDC 登录校验要求", ErrNewAPIAuthConfigInvalid)
	}
	return nil
}

func ApplyNewAPIAuthSettingPatch(current NewAPIAuthSetting, patch NewAPIAuthSettingPatch) NewAPIAuthSetting {
	next := current
	if patch.Enabled != nil {
		next.Enabled = *patch.Enabled
	}
	if patch.Issuer != nil {
		next.Issuer = *patch.Issuer
	}
	if patch.StorefrontOrigin != nil {
		next.StorefrontOrigin = *patch.StorefrontOrigin
	}
	if patch.ClientID != nil {
		next.ClientID = *patch.ClientID
	}
	if patch.ClientSecret != nil && strings.TrimSpace(*patch.ClientSecret) != "" {
		next.ClientSecret = *patch.ClientSecret
	}
	return NormalizeNewAPIAuthSetting(next)
}

func NewAPIAuthSettingToConfig(setting NewAPIAuthSetting) config.NewAPIAuthConfig {
	normalized := NormalizeNewAPIAuthSetting(setting)
	return config.NewAPIAuthConfig{
		Enabled:          normalized.Enabled,
		Issuer:           normalized.Issuer,
		StorefrontOrigin: normalized.StorefrontOrigin,
		ClientID:         normalized.ClientID,
		ClientSecret:     normalized.ClientSecret,
	}
}

func EncodeNewAPIAuthSetting(setting NewAPIAuthSetting) jsonmap.JSON {
	normalized := NormalizeNewAPIAuthSetting(setting)
	return jsonmap.JSON{
		"enabled":           normalized.Enabled,
		"issuer":            normalized.Issuer,
		"storefront_origin": normalized.StorefrontOrigin,
		"client_id":         normalized.ClientID,
		"client_secret":     normalized.ClientSecret,
	}
}

func MaskNewAPIAuthSettingForAdmin(setting NewAPIAuthSetting) jsonmap.JSON {
	normalized := NormalizeNewAPIAuthSetting(setting)
	return jsonmap.JSON{
		"enabled":           normalized.Enabled,
		"issuer":            normalized.Issuer,
		"storefront_origin": normalized.StorefrontOrigin,
		"client_id":         normalized.ClientID,
		"client_secret":     "",
		"has_client_secret": normalized.ClientSecret != "",
	}
}

func DecodeNewAPIAuthSetting(raw jsonmap.JSON, fallback NewAPIAuthSetting) NewAPIAuthSetting {
	next := fallback
	if raw == nil {
		return NormalizeNewAPIAuthSetting(next)
	}
	if value, exists := raw["enabled"]; exists {
		next.Enabled = settingsvalue.ParseBool(value)
	}
	for field, target := range map[string]*string{
		"issuer":            &next.Issuer,
		"storefront_origin": &next.StorefrontOrigin,
		"client_id":         &next.ClientID,
		"client_secret":     &next.ClientSecret,
	} {
		if value, exists := raw[field]; exists {
			if text, ok := value.(string); ok {
				*target = text
			}
		}
	}
	return NormalizeNewAPIAuthSetting(next)
}

func NormalizeNewAPIAuthSettingJSON(raw jsonmap.JSON) jsonmap.JSON {
	return EncodeNewAPIAuthSetting(DecodeNewAPIAuthSetting(raw, DefaultNewAPIAuthSetting(config.NewAPIAuthConfig{})))
}
