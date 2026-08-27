package di

import (
	"go.uber.org/dig"

	"nimbus.ai/pkg/client/postgres"
	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/client/resend"
	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/health"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/pkg/server"
	authconfig "nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/handler"
	"nimbus.ai/services/auth/internal/notifications"
	prepository "nimbus.ai/services/auth/internal/repository/postgres"
	rrepository "nimbus.ai/services/auth/internal/repository/redis"
	"nimbus.ai/services/auth/internal/service"
)

func NewContainer() (*dig.Container, error) {
	c := dig.New()

	if err := c.Provide(logger.NewLogger); err != nil {
		return nil, err
	}

	if err := c.Provide(authconfig.NewDefaultConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(authconfig.NewSessionConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(authconfig.NewOAuthConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(authconfig.NewOTPConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(config.NewConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(config.NewServiceConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(server.NewServerConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(server.NewEngine); err != nil {
		return nil, err
	}

	if err := c.Provide(server.NewServer); err != nil {
		return nil, err
	}

	if err := c.Provide(postgres.NewPostgresConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(postgres.NewClient); err != nil {
		return nil, err
	}

	if err := c.Provide(redis.NewRedisConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(redis.NewClient); err != nil {
		return nil, err
	}

	if err := c.Provide(resend.NewResendConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(resend.NewClient); err != nil {
		return nil, err
	}

	if err := c.Provide(notifications.NewRenderer); err != nil {
		return nil, err
	}

	if err := c.Provide(orm.NewTxManager); err != nil {
		return nil, err
	}

	if err := c.Provide(health.NewHealthHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewAuthHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewGoogleService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewOTPService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewProfileService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewSessionService); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewUserRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(rrepository.NewOTPRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(rrepository.NewSessionRepository); err != nil {
		return nil, err
	}
	return c, nil
}
