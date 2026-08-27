package redis

import (
	"context"
	"time"

	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
)

func (c *Client) SafeExpire(ctx context.Context, key string, ttl time.Duration) {
	if err := c.Expire(ctx, key, ttl).Err(); err != nil {
		logger.Warn(ctx, "redis expire failed", zap.String("key", key), zap.Error(err))
	}
}

func (c *Client) SafeDel(ctx context.Context, keys ...string) {
	if err := c.Del(ctx, keys...).Err(); err != nil {
		logger.Warn(ctx, "redis del failed", zap.Strings("keys", keys), zap.Error(err))
	}
}

func (c *Client) SafeSet(ctx context.Context, key string, value any, ttl time.Duration) {
	if err := c.Set(ctx, key, value, ttl).Err(); err != nil {
		logger.Warn(ctx, "redis set failed", zap.String("key", key), zap.Error(err))
	}
}
