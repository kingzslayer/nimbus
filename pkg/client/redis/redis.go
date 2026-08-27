package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const redisPingTimeout = 5 * time.Second

type Client struct {
	*redis.Client
}

func NewClient(c *RedisConfig) (*Client, error) {
	opt, err := redis.ParseURL(c.URL())
	if err != nil {
		return nil, err
	}
	opt.PoolSize = c.PoolSize()
	opt.MaxRetries = c.MaxRetries()
	client := redis.NewClient(opt)

	if err := pingRedis(client); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &Client{Client: client}, nil
}

func pingRedis(client *redis.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), redisPingTimeout)
	defer cancel()
	return client.Ping(ctx).Err()
}
