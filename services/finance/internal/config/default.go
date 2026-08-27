package config

import "nimbus.ai/pkg/config"

func NewDefaultConfig() (defaults *config.DefaultConfig) {
	return &config.DefaultConfig{
		Config: map[string]any{
			"service.name": "finance",
			"service.env":  "development",
			"server": map[string]any{
				"host": "0.0.0.0",
				"port": 8100,
			},
			"redis": map[string]any{
				"url":  "redis://localhost:6379/0",
				"pool": map[string]any{"size": 10},
				"max":  map[string]any{"retries": 3},
			},
			"postgres": map[string]any{"db": map[string]any{
				"host":     "localhost",
				"port":     5432,
				"user":     "nimbus",
				"password": "nimbus",
				"name":     "nimbus",
				"ssl":      map[string]any{"mode": "disable"},
				"pool":     map[string]any{"max": map[string]any{"open": 25, "idle": 5}},
			}},
			"google": map[string]any{
				"client":   map[string]any{"id": "", "secret": ""},
				"redirect": map[string]any{"url": "http://localhost:8100/oauth/google/callback"},
				"scopes":   "https://www.googleapis.com/auth/gmail.readonly",
			},
			"callback": map[string]any{
				"url": "http://localhost:3000/finance",
			},
			"sync": map[string]any{
				"claim":     map[string]any{"seconds": 5, "batch": 3},
				"interval":  map[string]any{"seconds": 900},
				"backfill":  map[string]any{"days": 90},
				"page":      map[string]any{"size": 100},
				"fetch":     map[string]any{"concurrency": 5},
				"lookback":  map[string]any{"days": 7},
				"max":       map[string]any{"pages": 50},
				"replay":    map[string]any{"batch": 200},
				"stale":     map[string]any{"minutes": 30},
				"scheduler": map[string]any{"enabled": true},
			},
			"timezone": "Asia/Kolkata",
		},
	}
}
