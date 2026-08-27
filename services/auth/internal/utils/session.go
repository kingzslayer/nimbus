package utils

import (
	"nimbus.ai/pkg/middleware"
	"nimbus.ai/services/auth/internal/config"
)

func SessionOptions(cfg *config.SessionConfig) middleware.SessionOptions {
	return middleware.SessionOptions{
		KeyPrefix:      config.SessionKeyPrefix,
		SlidingSeconds: cfg.SlidingSeconds(),
		CapSeconds:     cfg.CapSeconds(),
	}
}
