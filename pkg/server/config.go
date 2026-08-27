package server

import (
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/knadh/koanf/v2"
)

const (
	defaultBodyLimitBytes         = 1 << 20
	defaultReadTimeoutSeconds     = 15
	defaultWriteTimeoutSeconds    = 15
	defaultIdleTimeoutSeconds     = 60
	defaultShutdownTimeoutSeconds = 10
)

type ServerConfig struct{ k *koanf.Koanf }

func NewServerConfig(k *koanf.Koanf) *ServerConfig { return &ServerConfig{k} }

func (c *ServerConfig) Host() string {
	if h := c.k.String("server.host"); h != "" {
		return h
	}
	return "0.0.0.0"
}

func (c *ServerConfig) Port() int {
	if p := c.k.Int("server.port"); p > 0 {
		return p
	}
	return 8000
}

func (c *ServerConfig) Addr() string {
	return net.JoinHostPort(c.Host(), strconv.Itoa(c.Port()))
}

func (c *ServerConfig) ReadTimeout() time.Duration {
	return c.seconds("server.timeout.read", defaultReadTimeoutSeconds)
}

func (c *ServerConfig) WriteTimeout() time.Duration {
	return c.seconds("server.timeout.write", defaultWriteTimeoutSeconds)
}

func (c *ServerConfig) IdleTimeout() time.Duration {
	return c.seconds("server.timeout.idle", defaultIdleTimeoutSeconds)
}

func (c *ServerConfig) ShutdownTimeout() time.Duration {
	return c.seconds("server.timeout.shutdown", defaultShutdownTimeoutSeconds)
}

func (c *ServerConfig) TrustedProxies() []string {
	v := strings.TrimSpace(c.k.String("server.trusted.proxies"))
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

func (c *ServerConfig) BodyLimitBytes() int64 {
	if v := c.k.Int64("server.body.limit.bytes"); v > 0 {
		return v
	}
	return defaultBodyLimitBytes
}

func (c *ServerConfig) seconds(key string, def int) time.Duration {
	v := c.k.Int(key)
	if v <= 0 {
		v = def
	}
	return time.Duration(v) * time.Second
}
