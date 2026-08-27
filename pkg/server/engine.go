package server

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/http/httpx"
	"nimbus.ai/pkg/middleware"
)

func NewEngine(logger *zap.Logger, svc *config.ServiceConfig, sc *ServerConfig) (*gin.Engine, error) {
	if svc.Env() == config.EnvProduction {
		gin.SetMode(gin.ReleaseMode)
	}
	e := gin.New()
	e.RedirectTrailingSlash = false
	e.Use(
		CORS(),
		SecurityHeaders(),
		middleware.RequestContext(logger),
		middleware.RequestLogger(),
		Recovery(),
		BodyLimit(sc.BodyLimitBytes()),
	)

	if err := e.SetTrustedProxies(sc.TrustedProxies()); err != nil {
		return nil, err
	}
	e.HandleMethodNotAllowed = true
	e.NoRoute(func(c *gin.Context) { httpx.Error(c, httperr.NotFound) })
	e.NoMethod(func(c *gin.Context) { httpx.Error(c, httperr.MethodNotAllowed) })
	return e, nil
}
