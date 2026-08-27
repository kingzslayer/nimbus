package config

import (
	"time"

	"github.com/knadh/koanf/v2"
)

const (
	defaultRulePriority   = 100
	defaultRuleBatch      = 200
	defaultDedupeSeconds  = 600
	defaultOutlierFactor  = 300
	defaultRecurringDays  = 120
	defaultRecurringCount = 3
)

type RulesConfig struct{ k *koanf.Koanf }

func NewRulesConfig(k *koanf.Koanf) *RulesConfig { return &RulesConfig{k} }

func (c *RulesConfig) Priority() int {
	if v := c.k.Int("rules.priority"); v > 0 {
		return v
	}
	return defaultRulePriority
}

func (c *RulesConfig) Batch() int {
	if v := c.k.Int("rules.batch"); v > 0 {
		return v
	}
	return defaultRuleBatch
}

func (c *RulesConfig) DedupeWindow() time.Duration {
	v := c.k.Int("dedupe.window.seconds")
	if v <= 0 {
		v = defaultDedupeSeconds
	}
	return time.Duration(v) * time.Second
}

func (c *RulesConfig) OutlierBasis() int {
	if v := c.k.Int("outlier.basis"); v > 0 {
		return v
	}
	return defaultOutlierFactor
}

func (c *RulesConfig) RecurringDays() int {
	if v := c.k.Int("recurring.days"); v > 0 {
		return v
	}
	return defaultRecurringDays
}

func (c *RulesConfig) RecurringCount() int {
	if v := c.k.Int("recurring.count"); v > 0 {
		return v
	}
	return defaultRecurringCount
}
