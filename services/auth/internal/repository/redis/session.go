package repository

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"
	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/middleware"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/utils"
)

type SessionRepository interface {
	Create(ctx context.Context, userID string) (string, error)
	Delete(ctx context.Context, token string) error
}

type sessionRepository struct {
	rdb *redis.Client
	cfg *config.SessionConfig
}

func NewSessionRepository(rdb *redis.Client, cfg *config.SessionConfig) SessionRepository {
	return &sessionRepository{rdb: rdb, cfg: cfg}
}

func (r *sessionRepository) Create(ctx context.Context, userID string) (string, error) {
	token, err := utils.RandomToken()
	if err != nil {
		logger.Error(ctx, "session token generation failed", zap.Error(err))
		return "", httperr.From(err)
	}
	payload, err := json.Marshal(middleware.SessionRecord{UserID: userID, CreatedAt: time.Now().Unix()})
	if err != nil {
		logger.Error(ctx, "session payload marshal failed", zap.Error(err))
		return "", httperr.From(err)
	}
	ttl := time.Duration(min(r.cfg.SlidingSeconds(), r.cfg.CapSeconds())) * time.Second
	if err := r.rdb.Set(ctx, config.SessionKeyPrefix+token, payload, ttl).Err(); err != nil {
		logger.Error(ctx, "session store failed", zap.Error(err))
		return "", httperr.From(err)
	}
	return token, nil
}

func (r *sessionRepository) Delete(ctx context.Context, token string) error {
	if err := r.rdb.Del(ctx, config.SessionKeyPrefix+token).Err(); err != nil {
		logger.Error(ctx, "session delete failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
