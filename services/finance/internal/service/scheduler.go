package service

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
)

type SchedulerService interface {
	Start(ctx context.Context)
	Wait()
}

type schedulerService struct {
	cfg    *config.SyncConfig
	worker SyncWorker
	rdb    *redis.Client
	wg     sync.WaitGroup
}

func NewSchedulerService(cfg *config.SyncConfig, worker SyncWorker, rdb *redis.Client) SchedulerService {
	return &schedulerService{cfg: cfg, worker: worker, rdb: rdb}
}

func (s *schedulerService) Start(ctx context.Context) {
	s.spawn(func() { s.drain(ctx) })

	if !s.cfg.SchedulerEnabled() {
		logger.Warn(ctx, "periodic sync is disabled, worker will only drain queued runs")
		return
	}
	s.spawn(func() { s.enqueue(ctx) })
}

func (s *schedulerService) Wait() { s.wg.Wait() }

func (s *schedulerService) spawn(fn func()) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		fn()
	}()
}

func (s *schedulerService) drain(ctx context.Context) {
	interval := s.cfg.ClaimInterval()
	logger.Info(ctx, "queue drain started",
		zap.Duration("interval", interval),
		zap.Int("batch", s.cfg.ClaimBatch()),
	)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "queue drain stopped")
			return
		case <-ticker.C:
			if err := s.worker.ProcessQueued(ctx, s.cfg.ClaimBatch()); err != nil {
				logger.Error(ctx, "draining the sync queue failed", zap.Error(err))
			}
		}
	}
}

func (s *schedulerService) enqueue(ctx context.Context) {
	interval := s.cfg.Interval()
	logger.Info(ctx, "periodic sync started", zap.Duration("interval", interval))

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "periodic sync stopped")
			return
		case <-ticker.C:
			acquired, err := s.rdb.SetNX(ctx, config.SyncLockKey, "1", interval).Result()
			if err != nil {
				logger.Error(ctx, "sync lock could not be taken", zap.Error(err))
				continue
			}
			if !acquired {
				logger.Warn(ctx, "another worker holds the enqueue lock, skipping this tick")
				continue
			}

			if err := s.worker.EnqueueAll(ctx); err != nil {
				logger.Error(ctx, "queueing the periodic sync failed", zap.Error(err))
			}
			s.rdb.SafeDel(ctx, config.SyncLockKey)
		}
	}
}
