package logger

import (
	"context"

	"go.uber.org/zap"
)

var skipWrapper = zap.AddCallerSkip(1)

func Debug(ctx context.Context, msg string, fields ...zap.Field) {
	From(ctx).WithOptions(skipWrapper).Debug(msg, fields...)
}

func Info(ctx context.Context, msg string, fields ...zap.Field) {
	From(ctx).WithOptions(skipWrapper).Info(msg, fields...)
}

func Warn(ctx context.Context, msg string, fields ...zap.Field) {
	From(ctx).WithOptions(skipWrapper).Warn(msg, fields...)
}

func Error(ctx context.Context, msg string, fields ...zap.Field) {
	From(ctx).WithOptions(skipWrapper).Error(msg, fields...)
}
