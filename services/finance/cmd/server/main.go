package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"nimbus.ai/pkg/health"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/middleware"
	"nimbus.ai/pkg/server"
	"nimbus.ai/services/finance/internal/di"
	"nimbus.ai/services/finance/internal/handler"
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
	account *handler.AccountHandler,
	sender *handler.SenderHandler,
	sync *handler.SyncHandler,
	message *handler.MessageHandler,
	transaction *handler.TransactionHandler,
	category *handler.CategoryHandler,
	dedupe *handler.DedupeHandler,
	health *health.HealthHandler,
) error {
	defer func() { _ = l.Sync() }()
	ctx := logger.Into(context.Background(), l)
	logger.Info(ctx, "server starting")

	e.GET("/health", health.Health)
	e.GET("/oauth/google/callback", account.Callback)

	private := e.Group("")
	private.Use(middleware.User())
	{
		private.GET("/oauth/google", account.Connect)
		private.DELETE("/oauth/google", account.Disconnect)

		private.GET("/finance/account", account.Get)

		private.GET("/finance/parsers", sender.Parsers)
		private.GET("/finance/senders", sender.List)
		private.POST("/finance/senders", sender.Create)
		private.PATCH("/finance/senders/:id", sender.Update)
		private.DELETE("/finance/senders/:id", sender.Delete)

		private.POST("/finance/sync", sync.Start)
		private.GET("/finance/sync/runs", sync.History)
		private.GET("/finance/sync/runs/:id", sync.Status)

		private.POST("/finance/messages/replay", message.Replay)
		private.GET("/finance/messages/unmatched", message.Unmatched)

		private.GET("/finance/transactions", transaction.List)
		private.PATCH("/finance/transactions/:id", transaction.Update)

		private.GET("/finance/duplicates", dedupe.Open)
		private.GET("/finance/duplicates/impact", dedupe.Impact)
		private.POST("/finance/transactions/:id/duplicate", dedupe.Mark)

		private.GET("/finance/categories", category.List)
		private.POST("/finance/categories", category.Create)
		private.PATCH("/finance/categories/:id", category.Update)
		private.DELETE("/finance/categories/:id", category.Delete)

		private.GET("/finance/rules", category.ListRules)
		private.POST("/finance/rules", category.CreateRule)
		private.PATCH("/finance/rules/:id", category.UpdateRule)
		private.DELETE("/finance/rules/:id", category.DeleteRule)
		private.POST("/finance/rules/rerun", category.Rerun)

		private.GET("/finance/analytics/summary", transaction.Summary)
		private.GET("/finance/analytics/series", transaction.Series)
		private.GET("/finance/analytics/merchants", transaction.Merchants)
		private.GET("/finance/analytics/categories", transaction.Categories)
		private.GET("/finance/analytics/deltas", transaction.Deltas)
		private.GET("/finance/analytics/recurring", transaction.Recurring)
		private.GET("/finance/analytics/outliers", transaction.Outliers)
		private.GET("/finance/analytics/health", transaction.Health)
	}

	return s.Run(ctx)
}
