package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
)

type StateRepository interface {
	Save(ctx context.Context, state string, userID uuid.UUID) error
	Consume(ctx context.Context, state string) (uuid.UUID, error)
}

type stateRepository struct {
	rdb *redis.Client
}

func NewStateRepository(rdb *redis.Client) StateRepository {
	return &stateRepository{rdb: rdb}
}

func (r *stateRepository) Save(ctx context.Context, state string, userID uuid.UUID) error {
	ttl := time.Duration(config.OAuthStateTTLSeconds) * time.Second
	if err := r.rdb.Set(ctx, config.OAuthStateKeyPrefix+state, userID.String(), ttl).Err(); err != nil {
		logger.Error(ctx, "oauth state store failed", zap.String("user_id", userID.String()), zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *stateRepository) Consume(ctx context.Context, state string) (uuid.UUID, error) {
	key := config.OAuthStateKeyPrefix + state
	raw, err := r.rdb.GetDel(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		logger.Warn(ctx, "oauth state missing or already used")
		return uuid.Nil, errs.GoogleStateInvalid
	}
	if err != nil {
		logger.Error(ctx, "oauth state lookup failed", zap.Error(err))
		return uuid.Nil, httperr.From(err)
	}

	userID, err := uuid.Parse(raw)
	if err != nil {
		logger.Error(ctx, "oauth state held an invalid user id", zap.String("raw", raw), zap.Error(err))
		return uuid.Nil, errs.GoogleStateInvalid.Wrap(err)
	}
	return userID, nil
}
