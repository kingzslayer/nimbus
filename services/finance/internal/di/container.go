package di

import (
	"go.uber.org/dig"

	"nimbus.ai/pkg/client/postgres"
	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/config"
	"nimbus.ai/pkg/health"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/pkg/server"
	financeconfig "nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/handler"
	"nimbus.ai/services/finance/internal/parser"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	rrepository "nimbus.ai/services/finance/internal/repository/redis"
	"nimbus.ai/services/finance/internal/service"
)

func NewContainer() (*dig.Container, error) {
	c := dig.New()

	if err := c.Provide(logger.NewLogger); err != nil {
		return nil, err
	}

	if err := c.Provide(financeconfig.NewDefaultConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(financeconfig.NewOAuthConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(financeconfig.NewSyncConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(financeconfig.NewRulesConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(config.NewConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(config.NewServiceConfig); err != nil {
		return nil, err
	}

	if err := c.Provide(config.NewTimeConfig); err != nil {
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

	if err := c.Provide(orm.NewTxManager); err != nil {
		return nil, err
	}

	if err := c.Provide(health.NewHealthHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(newRegistry); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewGmailService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewAccountService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewSenderService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewIngestService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewSyncService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewTransactionService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewAnalyticsService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewCategoryService); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewDedupeService); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewMailAccountRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewMailSenderRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewMailMessageRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewTransactionRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewCategoryRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(prepository.NewSyncRunRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(rrepository.NewStateRepository); err != nil {
		return nil, err
	}

	if err := c.Provide(service.NewSchedulerService); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewAccountHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewSenderHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewSyncHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewMessageHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewTransactionHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewCategoryHandler); err != nil {
		return nil, err
	}

	if err := c.Provide(handler.NewDedupeHandler); err != nil {
		return nil, err
	}

	return c, nil
}

func newRegistry(cfg *config.TimeConfig) *parser.Registry {
	return parser.NewRegistry(parser.NewHDFC(cfg.Location()))
}
