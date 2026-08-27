package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/health"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/middleware"
	"nimbus.ai/pkg/server"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/di"
	"nimbus.ai/services/auth/internal/handler"
	authmiddleware "nimbus.ai/services/auth/internal/middleware"
	repository "nimbus.ai/services/auth/internal/repository/postgres"
	"nimbus.ai/services/auth/internal/utils"
)

func main() {
	container, err := di.NewContainer()
	if err != nil {
		panic(err)
	}

	if err := container.Invoke(run); err != nil {
		panic(err)
	}
}

func run(
	l *zap.Logger,
	e *gin.Engine,
	s *server.Server,
	rdb *redis.Client,
	sc *config.SessionConfig,
	auth *handler.AuthHandler,
	health *health.HealthHandler,
	user repository.UserRepository,
) error {
	defer func() { _ = l.Sync() }()
	ctx := logger.Into(context.Background(), l)
	logger.Info(ctx, "server starting")

	e.GET("/health", health.Health)

	public := e.Group("/auth")
	{
		public.GET("/google", auth.GoogleRedirect)
		public.GET("/google/callback", auth.GoogleCallback)
		public.POST("/otp", auth.SendOTP)
		public.POST("/otp/verify", auth.VerifyOTP)
	}

	private := e.Group("auth")
	private.Use(middleware.Session(rdb, utils.SessionOptions(sc)), authmiddleware.UserStatus(rdb, user))
	{
		private.GET("/me", auth.Me)
		private.PATCH("/profile", auth.UpdateProfile)
		private.POST("/logout", auth.Logout)
	}

	return s.Run(ctx)
}
