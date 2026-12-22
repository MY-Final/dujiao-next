package integrationtest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	externalstore "github.com/dujiao-next/internal/modules/identity/externalidentity/infrastructure/gormstore"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	authstore "github.com/dujiao-next/internal/modules/identity/userauth/infrastructure/gormstore"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsstore "github.com/dujiao-next/internal/modules/settings/infrastructure/gormstore"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestNewAPIAccountLifecycle(t *testing.T) {
	issuer := os.Getenv("TEST_NEWAPI_ISSUER")
	if issuer == "" {
		t.Skip("requires isolated New-API and Redis services")
	}
	ctx := t.Context()
	port, err := strconv.Atoi(os.Getenv("TEST_NEWAPI_REDIS_PORT"))
	require.NoError(t, err)
	require.NoError(t, cache.InitRedis(&config.RedisConfig{Enabled: true, Host: "127.0.0.1", Port: port, Prefix: uuid.NewString()}))
	t.Cleanup(func() { _ = cache.Client().Close(); _ = cache.InitRedis(nil) })
	cfg := &config.Config{UserJWT: config.JWTConfig{SecretKey: oauth2.GenerateVerifier(), ExpireHours: 1}, NewAPIAuth: config.NewAPIAuthConfig{
		Enabled: true, Issuer: issuer, ClientID: os.Getenv("TEST_NEWAPI_CLIENT_ID"), ClientSecret: os.Getenv("TEST_NEWAPI_CLIENT_SECRET"), StorefrontOrigin: os.Getenv("TEST_NEWAPI_STOREFRONT"),
	}}
	require.True(t, cfg.NewAPIAuth.Valid())
	_, db := setupInviteOnlyService(t)
	settings := settingsapp.NewService(settingsstore.New(db))
	svc := userauthapp.NewService(cfg, userstore.New(db), externalstore.New(db), nil, settings, nil, nil)
	svc.SetAuthUnitOfWork(authstore.New(db))
	post := func(ctx context.Context, path string, body map[string]any, token string) map[string]any {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		req, err := http.NewRequestWithContext(ctx, "POST", issuer+path, bytes.NewReader(data))
		require.NoError(t, err)
		req.Header.Set("Origin", issuer)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := (&http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		var result struct {
			Success bool           `json:"success"`
			Data    map[string]any `json:"data"`
		}
		require.NoError(t, json.NewDecoder(res.Body).Decode(&result))
		require.True(t, result.Success, path)
		return result.Data
	}
	login := post(ctx, "/api/user/login", map[string]any{"username": os.Getenv("TEST_NEWAPI_USER"), "password": os.Getenv("TEST_NEWAPI_PASSWORD")}, "")
	session, ok := login["access_token"].(string)
	require.True(t, ok)
	grant := func(uid uint, password string) string {
		address, state, err := svc.StartNewAPI(ctx, uid, password)
		require.NoError(t, err)
		client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := client.Get(address)
		require.NoError(t, err)
		res.Body.Close()
		require.Equal(t, 302, res.StatusCode)
		loc, err := res.Location()
		require.NoError(t, err)
		flow := loc.Query().Get("flow")
		prompt := post(ctx, "/api/oidc/consent", map[string]any{"flow": flow}, session)
		decision := post(ctx, "/api/oidc/consent", map[string]any{"flow": flow, "confirmation": prompt["confirmation"], "approve": true}, session)
		cb, err := url.Parse(decision["callback_url"].(string))
		require.NoError(t, err)
		require.True(t, state == cb.Query().Get("state"))
		code := cb.Query().Get("code")
		handle, bind, err := svc.CompleteNewAPI(ctx, state, code)
		require.NoError(t, err)
		require.Equal(t, uid != 0, bind)
		_, _, err = svc.CompleteNewAPI(ctx, state, code)
		require.Error(t, err)
		return handle
	}
	createInviteCode(t, db, "LOCAL", 1)
	password := "Local!" + oauth2.GenerateVerifier()
	user, _, _, err := svc.Register("local@example.com", password, "", "LOCAL", true, false)
	require.NoError(t, err)
	_, _, err = svc.StartNewAPI(ctx, user.ID, "incorrect")
	require.ErrorIs(t, err, userauthapp.ErrInvalidPassword)
	handle := grant(user.ID, password)
	_, err = svc.ExchangeNewAPI(ctx, handle, user.ID)
	require.NoError(t, err)
	_, err = svc.ExchangeNewAPI(ctx, handle, user.ID)
	require.Error(t, err)
	bound, _, manage, err := svc.NewAPIBinding(user.ID)
	require.NoError(t, err)
	require.True(t, bound && manage)
	require.NoError(t, db.Model(user).Update("totp_enabled_at", time.Now()).Error)
	result, err := svc.ExchangeNewAPI(ctx, grant(0, ""), 0)
	require.NoError(t, err)
	require.True(t, result.RequiresTOTP)
	require.Empty(t, result.Token)
	claims, err := svc.ParseUserChallengeToken(result.ChallengeToken)
	require.NoError(t, err)
	require.Equal(t, constants.LoginLogSourceNewAPI, claims.LoginSource)
	require.ErrorIs(t, svc.UnbindNewAPI(user.ID, "wrong"), userauthapp.ErrInvalidPassword)
	require.NoError(t, svc.UnbindNewAPI(user.ID, password))
	bound, _, _, err = svc.NewAPIBinding(user.ID)
	require.NoError(t, err)
	require.False(t, bound)
	result, err = svc.ExchangeNewAPI(ctx, grant(0, ""), 0)
	require.NoError(t, err)
	require.True(t, result.InviteRequired)
	createInviteCode(t, db, "NEWAPI", 1)
	created, err := svc.CompleteInviteRegistration(ctx, result.InviteTicket, "NEWAPI")
	require.NoError(t, err)
	require.NotEqual(t, user.ID, created.User.ID)
	_, err = svc.CompleteInviteRegistration(ctx, result.InviteTicket, "NEWAPI")
	require.ErrorIs(t, err, userauthapp.ErrInviteTicketInvalid)
	require.NoError(t, db.Model(&userdomain.User{}).Where("id = ?", created.User.ID).Update("status", "disabled").Error)
	_, err = svc.ExchangeNewAPI(ctx, grant(0, ""), 0)
	require.ErrorIs(t, err, userauthapp.ErrUserDisabled)
}
