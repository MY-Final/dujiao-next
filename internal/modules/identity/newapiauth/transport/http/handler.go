package newapihttp

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	authhttp "github.com/dujiao-next/internal/modules/identity/userauth/transport/http"
	userpresenter "github.com/dujiao-next/internal/modules/identity/userauth/transport/presenter"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/gin-gonic/gin"
)

type NewAPIService interface {
	Start(context.Context, uint, string) (string, string, error)
	Complete(context.Context, string, string) (string, bool, error)
	Exchange(context.Context, string, uint) (*authhttp.AuthLoginResult, error)
	Binding(uint) (bool, string, bool, error)
	Unbind(uint, string) error
}

type NewAPIHandler struct {
	service      NewAPIService
	recorder     authhttp.LoginRecorder
	configSource func() config.NewAPIAuthConfig
}

func NewHandler(s NewAPIService, recorder authhttp.LoginRecorder, configSource func() config.NewAPIAuthConfig) *NewAPIHandler {
	return &NewAPIHandler{service: s, recorder: recorder, configSource: configSource}
}

func (h *NewAPIHandler) origin() string {
	if h.configSource == nil {
		return ""
	}
	cfg := h.configSource()
	if !cfg.Valid() {
		return ""
	}
	return cfg.StorefrontOrigin
}

func RegisterRoutes(auth, user gin.IRoutes, h *NewAPIHandler, limit, bindLimit gin.HandlerFunc) {
	auth.POST("/newapi/start", limit, h.guard, h.start)
	auth.GET("/newapi/callback", limit, h.guard, h.callback)
	auth.POST("/newapi/exchange", limit, h.guard, h.exchange)
	user.GET("/me/newapi", h.guard, h.binding)
	user.POST("/me/newapi/bind/start", bindLimit, h.guard, h.startBind)
	user.POST("/me/newapi/bind/exchange", limit, h.guard, h.exchangeBind)
	user.POST("/me/newapi/unbind", bindLimit, h.guard, h.unbind)
}

func (h *NewAPIHandler) guard(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	tenant, ok := reseller.TenantFromContext(c.Request.Context())
	origin := h.origin()
	_, host, _ := strings.Cut(origin, "://")
	validSite := ok && tenant.IsMain && tenant.ResellerID == nil && !tenant.Unavailable && host != "" && strings.EqualFold(c.Request.Host, host)
	if !validSite || (c.Request.Method == http.MethodPost && (c.GetHeader("Origin") != origin || c.ContentType() != "application/json")) {
		c.AbortWithStatus(http.StatusForbidden)
	}
}

func (h *NewAPIHandler) cookieName(name string) string {
	cookieName := "dj_newapi_" + name
	if strings.HasPrefix(h.origin(), "https://") {
		return "__Host-" + cookieName
	}
	return cookieName
}

func (h *NewAPIHandler) cookie(c *gin.Context, name, value string, ttl int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: h.cookieName(name), Path: "/", Value: value, MaxAge: ttl, Secure: strings.HasPrefix(h.origin(), "https://"), HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func (h *NewAPIHandler) start(c *gin.Context) { h.begin(c, 0, "") }

type newAPIPassword struct {
	Password string `json:"password" binding:"required,max=72"`
}

func (h *NewAPIHandler) startBind(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var req newAPIPassword
	if c.ShouldBindJSON(&req) != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	h.begin(c, uid, req.Password)
}

func (h *NewAPIHandler) begin(c *gin.Context, userID uint, password string) {
	address, state, err := h.service.Start(c.Request.Context(), userID, password)
	if err != nil {
		h.failure(c, err)
		return
	}
	h.cookie(c, "state", state, 600)
	response.Success(c, gin.H{"auth_url": address})
}

func (h *NewAPIHandler) callback(c *gin.Context) {
	cookies := c.Request.CookiesNamed(h.cookieName("state"))
	q, err := url.ParseQuery(c.Request.URL.RawQuery)
	state := q.Get("state")
	if len(cookies) != 1 || err != nil || len(q["state"]) != 1 || subtle.ConstantTimeCompare([]byte(state), []byte(cookies[0].Value)) != 1 || len(state) != 43 {
		c.Redirect(http.StatusSeeOther, "/auth/login?newapi=failed")
		return
	}
	h.cookie(c, "state", "", -1)
	code := ""
	if len(q["code"]) == 1 && !q.Has("error") {
		code = q.Get("code")
	}
	handle, bind, err := h.service.Complete(c.Request.Context(), state, code)
	path := "/auth/login?newapi="
	if bind {
		path = "/me/security?newapi="
	}
	if err != nil {
		h.recordFailure(c)
		c.Redirect(http.StatusSeeOther, path+"failed")
		return
	}
	h.cookie(c, "handoff", handle, 90)
	c.Redirect(http.StatusSeeOther, path+"ready")
}

func (h *NewAPIHandler) exchangeBind(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	h.finish(c, uid)
}

func (h *NewAPIHandler) exchange(c *gin.Context) { h.finish(c, 0) }

func (h *NewAPIHandler) finish(c *gin.Context, uid uint) {
	cookies := c.Request.CookiesNamed(h.cookieName("handoff"))
	if len(cookies) != 1 {
		h.failure(c, nil)
		return
	}
	h.cookie(c, "handoff", "", -1)
	res, err := h.service.Exchange(c.Request.Context(), cookies[0].Value, uid)
	if err != nil {
		h.failure(c, err)
		return
	}
	if uid != 0 {
		response.Success(c, gin.H{"bound": true})
		return
	}
	if res != nil && res.InviteRequired {
		response.Success(c, gin.H{"invite_required": true, "invite_ticket": res.InviteTicket})
		return
	}
	if res == nil || res.User == nil {
		h.failure(c, nil)
		return
	}
	if res.RequiresTOTP {
		h.recorder.Record(res.User.Email, res.User.ID, constants.LoginLogStatusSuccess, constants.LoginLogPasswordOK2FAPending, constants.LoginLogSourceNewAPI, c.ClientIP(), c.Request.UserAgent(), c.GetString("request_id"))
		response.Success(c, gin.H{"requires_totp": true, "challenge_token": res.ChallengeToken, "challenge_expires_at": res.ChallengeExpiresAt.Format(time.RFC3339)})
		return
	}
	h.recorder.Record(res.User.Email, res.User.ID, constants.LoginLogStatusSuccess, "", constants.LoginLogSourceNewAPI, c.ClientIP(), c.Request.UserAgent(), c.GetString("request_id"))
	response.Success(c, gin.H{"requires_totp": false, "user": userpresenter.NewUserAuthBriefResp(res.User), "token": res.Token, "expires_at": res.ExpiresAt.Format(time.RFC3339)})
}

func (h *NewAPIHandler) binding(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	bound, name, canManage, err := h.service.Binding(uid)
	if err != nil {
		h.failure(c, err)
		return
	}
	response.Success(c, gin.H{"bound": bound, "username": name, "can_manage": canManage})
}

func (h *NewAPIHandler) unbind(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var req newAPIPassword
	if c.ShouldBindJSON(&req) != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	if err := h.service.Unbind(uid, req.Password); err != nil {
		h.failure(c, err)
		return
	}
	response.Success(c, gin.H{"bound": false})
}

func (h *NewAPIHandler) failure(c *gin.Context, err error) {
	key := "error.newapi_failed"
	switch {
	case errors.Is(err, authhttp.ErrInvalidPassword):
		key = "error.password_old_invalid"
	case errors.Is(err, authhttp.ErrEmailExists):
		key = "error.newapi_email_conflict"
	case errors.Is(err, authhttp.ErrRegistrationDisabled):
		key = "error.registration_disabled"
	case errors.Is(err, authhttp.ErrEmailDomainNotAllowed):
		key = "error.email_domain_not_allowed"
	case errors.Is(err, authhttp.ErrUserDisabled):
		key = "error.user_disabled"
	case errors.Is(err, authhttp.ErrUserOAuthIdentityExists), errors.Is(err, authhttp.ErrUserOAuthAlreadyBound):
		key = "error.newapi_bound"
	}
	h.recordFailure(c)
	ginutil.RespondError(c, response.CodeBadRequest, key, nil)
}

func (h *NewAPIHandler) recordFailure(c *gin.Context) {
	h.recorder.Record("", 0, constants.LoginLogStatusFailed, constants.LoginLogFailReasonBadRequest, constants.LoginLogSourceNewAPI, c.ClientIP(), c.Request.UserAgent(), c.GetString("request_id"))
}
