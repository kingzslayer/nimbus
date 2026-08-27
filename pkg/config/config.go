package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const (
	envFile  = ".env"
	keyDelim = "."
)

var validServiceName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

type DefaultConfig struct {
	Config map[string]any
}

func NewConfig(defaults *DefaultConfig) (*koanf.Koanf, error) {
	k := koanf.New(keyDelim)

	if err := k.Load(confmap.Provider(defaults.Config, keyDelim), nil); err != nil {
		return nil, err
	}

	svcName := k.String("service.name")
	if svcName == "" {
		return nil, fmt.Errorf("service name missing in defaults")
	}
	if !validServiceName.MatchString(svcName) {
		return nil, fmt.Errorf("invalid service name %q: can only contain alphanumeric characters and underscores", svcName)
	}

	prefix := strings.ToUpper(svcName) + "_"
	keyMap := func(s string) string {
		return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(s, prefix)), "_", keyDelim)
	}

	if _, err := os.Stat(envFile); err == nil {
		if err := k.Load(file.Provider(envFile), dotenv.ParserEnv(prefix, keyDelim, keyMap)); err != nil {
			return nil, err
		}
	}

	if err := k.Load(env.Provider(prefix, keyDelim, keyMap), nil); err != nil {
		return nil, err
	}

	return k, nil
}
