package main

import (
	"context"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/di"
	"nimbus.ai/services/finance/internal/service"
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

func run(l *zap.Logger, scheduler service.SchedulerService) error {
	defer func() { _ = l.Sync() }()

	ctx, stop := signal.NotifyContext(logger.Into(context.Background(), l), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info(ctx, "worker starting")
	scheduler.Start(ctx)

	<-ctx.Done()
	logger.Info(ctx, "worker stopping")
	scheduler.Wait()
	logger.Info(ctx, "worker stopped")
	return nil
}
