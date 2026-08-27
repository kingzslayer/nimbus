package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"nimbus.ai/pkg/config"
)

func NewLogger(svc *config.ServiceConfig) (*zap.Logger, error) {
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	cfg := zap.Config{
		Level:            zap.NewAtomicLevelAt(zap.DebugLevel),
		Encoding:         "json",
		EncoderConfig:    encoderCfg,
		OutputPaths:      []string{"stderr"},
		ErrorOutputPaths: []string{"stderr"},
		InitialFields:    map[string]any{"service": svc.Name()},
	}

	if svc.Env() == config.EnvProduction {
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		cfg.Sampling = &zap.SamplingConfig{Initial: 100, Thereafter: 100}
	}

	l, err := cfg.Build(zap.AddStacktrace(zapcore.PanicLevel))
	if err != nil {
		return nil, err
	}
	zap.ReplaceGlobals(l)

	return l, nil
}
