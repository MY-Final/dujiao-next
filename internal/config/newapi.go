package config

import (
	"net/url"
	"strings"
)

type NewAPIAuthConfig struct {
	Enabled          bool   `mapstructure:"enabled"`
	Issuer           string `mapstructure:"issuer"`
	ClientID         string `mapstructure:"client_id"`
	ClientSecret     string `mapstructure:"client_secret"`
	StorefrontOrigin string `mapstructure:"storefront_origin"`
}

func (c NewAPIAuthConfig) Valid() bool {
	for _, origin := range []string{c.Issuer, c.StorefrontOrigin} {
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil || origin != u.Scheme+"://"+u.Host || strings.ContainsAny(origin, "*?#\\") {
			return false
		}
		local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
		if u.Scheme != "https" && !(local && u.Scheme == "http") {
			return false
		}
	}
	return c.Enabled && c.Issuer != c.StorefrontOrigin && strings.TrimSpace(c.ClientID) != "" && len(c.ClientSecret) >= 32
}
