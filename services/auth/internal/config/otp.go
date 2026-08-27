package config

import "github.com/knadh/koanf/v2"

const (
	OTPCodeKeyPrefix     = "auth:otp:code:"
	OTPAttemptsKeyPrefix = "auth:otp:attempts:"
	OTPCooldownKeyPrefix = "auth:otp:cooldown:"
	OTPCodeLength        = 6

	defaultOTPTTLSeconds      = 600
	defaultOTPCooldownSeconds = 30
	defaultOTPMaxAttempts     = 5
)

type OTPConfig struct{ k *koanf.Koanf }

func NewOTPConfig(k *koanf.Koanf) *OTPConfig { return &OTPConfig{k} }

func (c *OTPConfig) TTLSeconds() int {
	if v := c.k.Int("otp.ttl.seconds"); v > 0 {
		return v
	}
	return defaultOTPTTLSeconds
}

func (c *OTPConfig) CooldownSeconds() int {
	if v := c.k.Int("otp.cooldown.seconds"); v > 0 {
		return v
	}
	return defaultOTPCooldownSeconds
}

func (c *OTPConfig) MaxAttempts() int {
	if v := c.k.Int("otp.max.attempts"); v > 0 {
		return v
	}
	return defaultOTPMaxAttempts
}
