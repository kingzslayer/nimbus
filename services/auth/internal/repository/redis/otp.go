package repository

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"nimbus.ai/pkg/client/redis"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/errs"
)

type OTPRepository interface {
	StartCooldown(ctx context.Context, email string) (bool, error)
	Save(ctx context.Context, email, hash string) error
	Get(ctx context.Context, email string) (string, error)
	Attempt(ctx context.Context, email string) (int, error)
	Clear(ctx context.Context, email string)
}

type otpRepository struct {
	rdb *redis.Client
	cfg *config.OTPConfig
}

func NewOTPRepository(rdb *redis.Client, cfg *config.OTPConfig) OTPRepository {
	return &otpRepository{rdb: rdb, cfg: cfg}
}

func (r *otpRepository) StartCooldown(ctx context.Context, email string) (bool, error) {
	ttl := time.Duration(r.cfg.CooldownSeconds()) * time.Second
	ok, err := r.rdb.SetNX(ctx, config.OTPCooldownKeyPrefix+email, "1", ttl).Result()
	if err != nil {
		logger.Error(ctx, "otp cooldown set failed", zap.Error(err))
		return false, httperr.From(err)
	}
	return ok, nil
}

func (r *otpRepository) Save(ctx context.Context, email, hash string) error {
	ttl := time.Duration(r.cfg.TTLSeconds()) * time.Second
	if err := r.rdb.Set(ctx, config.OTPCodeKeyPrefix+email, hash, ttl).Err(); err != nil {
		logger.Error(ctx, "otp store failed", zap.Error(err))
		return httperr.From(err)
	}
	r.rdb.SafeDel(ctx, config.OTPAttemptsKeyPrefix+email)
	return nil
}

func (r *otpRepository) Get(ctx context.Context, email string) (string, error) {
	hash, err := r.rdb.Get(ctx, config.OTPCodeKeyPrefix+email).Result()
	if errors.Is(err, goredis.Nil) {
		logger.Warn(ctx, "otp code expired or missing", zap.String("email", email))
		return "", errs.OTPExpired
	}
	if err != nil {
		logger.Error(ctx, "otp lookup failed", zap.Error(err))
		return "", httperr.From(err)
	}
	return hash, nil
}

func (r *otpRepository) Attempt(ctx context.Context, email string) (int, error) {
	key := config.OTPAttemptsKeyPrefix + email
	count, err := r.rdb.Incr(ctx, key).Result()
	if err != nil {
		logger.Error(ctx, "otp attempt increment failed", zap.Error(err))
		return 0, httperr.From(err)
	}
	if count == 1 {
		r.rdb.SafeExpire(ctx, key, time.Duration(r.cfg.TTLSeconds())*time.Second)
	}
	return int(count), nil
}

func (r *otpRepository) Clear(ctx context.Context, email string) {
	r.rdb.SafeDel(ctx, config.OTPCodeKeyPrefix+email, config.OTPAttemptsKeyPrefix+email)
}
