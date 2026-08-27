package config

import (
	"strings"

	"github.com/knadh/koanf/v2"
)

const (
	OAuthStateKeyPrefix  = "auth:oauth:state:"
	OAuthStateTTLSeconds = 300
)

type OAuthConfig struct{ k *koanf.Koanf }

func NewOAuthConfig(k *koanf.Koanf) *OAuthConfig { return &OAuthConfig{k} }

func (c *OAuthConfig) ClientID() string { return c.k.String("google.client.id") }

func (c *OAuthConfig) ClientSecret() string { return c.k.String("google.client.secret") }

func (c *OAuthConfig) RedirectURL() string { return c.k.String("google.redirect.url") }

func (c *OAuthConfig) Scopes() []string { return strings.Split(c.k.String("google.scopes"), ",") }

func (c *OAuthConfig) AuthCallbackURL() string { return c.k.String("callback.url") }
