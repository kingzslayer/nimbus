package config

import "github.com/knadh/koanf/v2"

const (
	SessionKeyPrefix          = "auth:session:"
	UserStatusCacheKeyPrefix  = "auth:user:status:"
	UserStatusCacheTTLSeconds = 60
	defaultSlidingSeconds     = 604800
	defaultCapSeconds         = 2592000
)

type SessionConfig struct{ k *koanf.Koanf }

func NewSessionConfig(k *koanf.Koanf) *SessionConfig { return &SessionConfig{k} }

func (c *SessionConfig) SlidingSeconds() int {
	if v := c.k.Int("session.sliding.seconds"); v > 0 {
		return v
	}
	return defaultSlidingSeconds
}

func (c *SessionConfig) CapSeconds() int {
	if v := c.k.Int("session.cap.seconds"); v > 0 {
		return v
	}
	return defaultCapSeconds
}
