package config

import "nimbus.ai/pkg/config"

func NewDefaultConfig() (defaults *config.DefaultConfig) {
	return &config.DefaultConfig{
		Config: map[string]any{
			"service.name": "auth",
			"service.env":  "development",
			"server": map[string]any{
				"host": "0.0.0.0",
				"port": 8000,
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
			"session": map[string]any{
				"sliding": map[string]any{"seconds": 604800},
				"cap":     map[string]any{"seconds": 2592000},
			},
			"google": map[string]any{
				"client":   map[string]any{"id": "", "secret": ""},
				"redirect": map[string]any{"url": "http://localhost:8000/auth/google/callback"},
				"scopes":   "openid,email,profile",
			},
			"callback": map[string]any{
				"url": "http://localhost:3000/auth/callback",
			},
			"resend": map[string]any{
				"api":  map[string]any{"key": ""},
				"from": "no-reply@nimbus.ai",
			},
			"otp": map[string]any{
				"ttl":      map[string]any{"seconds": 600},
				"cooldown": map[string]any{"seconds": 30},
				"max":      map[string]any{"attempts": 5},
			},
		},
	}
}
