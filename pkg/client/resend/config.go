package resend

import "github.com/knadh/koanf/v2"

type ResendConfig struct{ k *koanf.Koanf }

func NewResendConfig(k *koanf.Koanf) *ResendConfig { return &ResendConfig{k} }

func (c *ResendConfig) APIKey() string { return c.k.String("resend.api.key") }

func (c *ResendConfig) From() string {
	if v := c.k.String("resend.from"); v != "" {
		return v
	}
	return "no-reply@nimbus.ai"
}
