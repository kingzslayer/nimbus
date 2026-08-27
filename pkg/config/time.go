package config

import (
	"fmt"
	"time"

	"github.com/knadh/koanf/v2"
)

const defaultTimezone = "Asia/Kolkata"

type TimeConfig struct{ loc *time.Location }

func NewTimeConfig(k *koanf.Koanf) (*TimeConfig, error) {
	name := k.String("timezone")
	if name == "" {
		name = defaultTimezone
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone %q: %w", name, err)
	}
	return &TimeConfig{loc: loc}, nil
}

func (c *TimeConfig) Location() *time.Location { return c.loc }
