package redis

import "github.com/knadh/koanf/v2"

const (
	defaultPoolSize   = 10
	defaultMaxRetries = 3
)

type RedisConfig struct{ k *koanf.Koanf }

func NewRedisConfig(k *koanf.Koanf) *RedisConfig { return &RedisConfig{k} }

func (c *RedisConfig) URL() string { return c.k.String("redis.url") }

func (c *RedisConfig) PoolSize() int {
	if v := c.k.Int("redis.pool.size"); v > 0 {
		return v
	}
	return defaultPoolSize
}

func (c *RedisConfig) MaxRetries() int {
	if v := c.k.Int("redis.max.retries"); v > 0 {
		return v
	}
	return defaultMaxRetries
}
