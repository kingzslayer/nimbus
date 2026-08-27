package handler

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/model/dto"
	"nimbus.ai/services/auth/internal/model/mapper"
	"nimbus.ai/services/auth/internal/service"
)

type AuthHandler struct {
	oauthCfg *config.OAuthConfig
	google   service.GoogleService
	otp      service.OTPService
	profile  service.ProfileService
	session  service.SessionService
}

func NewAuthHandler(
	oauthCfg *config.OAuthConfig,
	google service.GoogleService,
	otp service.OTPService,
	profile service.ProfileService,
	session service.SessionService,
) *AuthHandler {
	return &AuthHandler{
		oauthCfg: oauthCfg,
		google:   google,
		otp:      otp,
		profile:  profile,
		session:  session,
	}
}

func (a *AuthHandler) GoogleRedirect(c *gin.Context) {
	authURL, err := a.google.AuthURL(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.Redirect(http.StatusFound, authURL)
}

func (a *AuthHandler) GoogleCallback(c *gin.Context) {
	callback := a.oauthCfg.AuthCallbackURL()

	if reason := c.Query("error"); reason != "" {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s#error=%s", callback, url.QueryEscape(reason)))
		return
	}
	state := c.Query("state")
	code := c.Query("code")
	if state == "" || code == "" {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s#error=invalid_request", callback))
		return
	}
	token, err := a.google.Exchange(c.Request.Context(), state, code)
	if err != nil {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s#error=signin_failed", callback))
		return
	}
	c.Redirect(http.StatusFound, fmt.Sprintf("%s#token=%s", callback, url.QueryEscape(token)))
}

func (a *AuthHandler) SendOTP(c *gin.Context) {
	var in dto.SendOTPRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	if err := a.otp.Request(c.Request.Context(), in.Email); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMessage(c, "Verification code sent", struct{}{})
}

func (a *AuthHandler) VerifyOTP(c *gin.Context) {
	var in dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	token, err := a.otp.Verify(c.Request.Context(), in.Email, in.Code)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToVerifyOTPResponse(token))
}

func (a *AuthHandler) Me(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	user, err := a.profile.Get(c.Request.Context(), uid.String())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToMeResponse(user))
}

func (a *AuthHandler) UpdateProfile(c *gin.Context) {
	var in dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	uid := scope.MustUser(c.Request.Context())
	user, err := a.profile.Update(c.Request.Context(), uid.String(), in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToUpdateProfileResponse(user))
}

func (a *AuthHandler) Logout(c *gin.Context) {
	token := httpx.BearerToken(c)
	if token != "" {
		if err := a.session.Logout(c.Request.Context(), token); err != nil {
			httpx.Error(c, err)
			return
		}
	}
	httpx.OKWithMessage(c, "Logged out", struct{}{})
}
