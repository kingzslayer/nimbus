package handler

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/scope"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/model/dto"
	"nimbus.ai/services/finance/internal/model/mapper"
	"nimbus.ai/services/finance/internal/service"
)

type AccountHandler struct {
	oauthCfg *config.OAuthConfig
	account  service.AccountService
}

func NewAccountHandler(oauthCfg *config.OAuthConfig, account service.AccountService) *AccountHandler {
	return &AccountHandler{oauthCfg: oauthCfg, account: account}
}

func (h *AccountHandler) Connect(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	authURL, err := h.account.ConnectURL(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ConnectResponse{URL: authURL})
}

func (h *AccountHandler) Callback(c *gin.Context) {
	callback := h.oauthCfg.CallbackURL()

	if reason := c.Query("error"); reason != "" {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s?error=%s", callback, url.QueryEscape(reason)))
		return
	}

	if err := h.account.Complete(c.Request.Context(), c.Query("state"), c.Query("code")); err != nil {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s?error=%s", callback, url.QueryEscape("connect_failed")))
		return
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("%s?connected=1", callback))
}

func (h *AccountHandler) Get(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	account, err := h.account.Get(c.Request.Context(), uid)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mapper.ToAccountResponse(account))
}

func (h *AccountHandler) Disconnect(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	if err := h.account.Disconnect(c.Request.Context(), uid); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMessage(c, "Mailbox disconnected", struct{}{})
}
