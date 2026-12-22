package newapiauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"golang.org/x/oauth2"
)

var ErrNewAPIFlow = errors.New("invalid or expired New-API sign-in")

type newAPIIntent struct {
	Verifier, Nonce, ClientID, Issuer, Origin string
	UserID                                    uint
	TokenVersion                              uint64
}

type Handoff struct {
	Identity         Identity
	ClientID, Origin string
	UserID           uint
	TokenVersion     uint64
}

type Identity struct {
	Issuer, Subject, Username, Email string
}

func newAPIStateKey(kind, value string) string {
	digest := sha256.Sum256([]byte(value))
	return "oidc:newapi:" + kind + ":" + hex.EncodeToString(digest[:])
}

func newAPIOAuth(c config.NewAPIAuthConfig) oauth2.Config {
	return oauth2.Config{ClientID: c.ClientID, ClientSecret: c.ClientSecret, RedirectURL: c.StorefrontOrigin + "/api/v1/auth/newapi/callback", Scopes: []string{oidc.ScopeOpenID, "profile", "email"}, Endpoint: oauth2.Endpoint{AuthURL: c.Issuer + "/oauth/authorize", TokenURL: c.Issuer + "/oauth/token", AuthStyle: oauth2.AuthStyleInHeader}}
}

func Start(ctx context.Context, c config.NewAPIAuthConfig, userID uint, version uint64) (string, string, error) {
	if !c.Valid() {
		return "", "", ErrNewAPIFlow
	}
	intent := newAPIIntent{UserID: userID, ClientID: c.ClientID, Issuer: c.Issuer, Origin: c.StorefrontOrigin, Verifier: oauth2.GenerateVerifier(), Nonce: oauth2.GenerateVerifier()}
	intent.TokenVersion = version
	state := oauth2.GenerateVerifier()
	if err := cache.SetJSONRequired(ctx, newAPIStateKey("state", state), intent, 10*time.Minute); err != nil {
		return "", "", ErrNewAPIFlow
	}
	client := newAPIOAuth(c)
	return client.AuthCodeURL(state, oauth2.S256ChallengeOption(intent.Verifier), oidc.Nonce(intent.Nonce)), state, nil
}

func Complete(ctx context.Context, c config.NewAPIAuthConfig, state, code string) (string, bool, error) {
	if !c.Valid() || len(state) != 43 {
		return "", false, ErrNewAPIFlow
	}
	var intent newAPIIntent
	found, err := cache.GetDelJSONRequired(ctx, newAPIStateKey("state", state), &intent)
	if err != nil || !found || intent.ClientID != c.ClientID || intent.Issuer != c.Issuer || intent.Origin != c.StorefrontOrigin {
		return "", false, ErrNewAPIFlow
	}
	bind := intent.UserID != 0
	if len(code) != 43 {
		return "", bind, ErrNewAPIFlow
	}
	// Only the configured issuer may receive this client's secret and PKCE verifier.
	httpClient := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx, cancel := context.WithTimeout(oidc.ClientContext(ctx, httpClient), 12*time.Second)
	defer cancel()
	client := newAPIOAuth(c)
	token, err := client.Exchange(ctx, code, oauth2.VerifierOption(intent.Verifier))
	if err != nil {
		return "", bind, ErrNewAPIFlow
	}
	raw, _ := token.Extra("id_token").(string)
	keys := oidc.NewRemoteKeySet(ctx, c.Issuer+"/oauth/jwks.json")
	verifier := oidc.NewVerifier(c.Issuer, keys, &oidc.Config{ClientID: c.ClientID, SupportedSigningAlgs: []string{oidc.RS256}})
	id, err := verifier.Verify(ctx, raw)
	if err != nil || len(id.Audience) != 1 || id.Nonce == "" || id.Nonce != intent.Nonce || id.Subject == "" || len(id.Subject) > 255 || id.IssuedAt.After(time.Now().Add(time.Minute)) || id.IssuedAt.Before(time.Now().Add(-5*time.Minute)) || id.VerifyAccessToken(token.AccessToken) != nil {
		return "", bind, ErrNewAPIFlow
	}
	var claims struct {
		Username      string `json:"preferred_username"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if id.Claims(&claims) != nil || len(claims.Username) > 128 {
		return "", bind, ErrNewAPIFlow
	}
	profile := Identity{Issuer: c.Issuer, Subject: id.Subject, Username: strings.TrimSpace(claims.Username)}
	if claims.EmailVerified {
		profile.Email = strings.ToLower(strings.TrimSpace(claims.Email))
		if len(profile.Email) > 128 {
			return "", bind, ErrNewAPIFlow
		}
	}
	handoff := Handoff{Identity: profile, ClientID: c.ClientID, Origin: c.StorefrontOrigin, UserID: intent.UserID, TokenVersion: intent.TokenVersion}
	handle := oauth2.GenerateVerifier()
	if err := cache.SetJSONRequired(ctx, newAPIStateKey("handoff", handle), handoff, 90*time.Second); err != nil {
		return "", bind, ErrNewAPIFlow
	}
	return handle, bind, nil
}

func Exchange(ctx context.Context, c config.NewAPIAuthConfig, handle string, userID uint) (*Handoff, error) {
	if !c.Valid() || len(handle) != 43 {
		return nil, ErrNewAPIFlow
	}
	var handoff Handoff
	found, err := cache.GetDelJSONRequired(ctx, newAPIStateKey("handoff", handle), &handoff)
	if err != nil || !found || handoff.UserID != userID || handoff.ClientID != c.ClientID || handoff.Origin != c.StorefrontOrigin || handoff.Identity.Issuer != c.Issuer {
		return nil, ErrNewAPIFlow
	}
	return &handoff, nil
}
