package config

import (
	"github.com/knadh/koanf/v2"
)

type Env string

const (
	EnvDevelopment Env = "development"
	EnvProduction  Env = "production"
)

type ServiceConfig struct{ k *koanf.Koanf }

func NewServiceConfig(k *koanf.Koanf) *ServiceConfig { return &ServiceConfig{k} }

func (c *ServiceConfig) Name() string { return c.k.String("service.name") }

func (c *ServiceConfig) Env() Env {
	switch e := Env(c.k.String("service.env")); e {
	case EnvProduction, EnvDevelopment:
		return e
	default:
		return EnvDevelopment
	}
}
