package logging

import (
    "context"
    "fmt"
    "strings"

    "github.com/daffahilmyf/split-bill-go/internal/config"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

type ctxKey struct{}

func New(cfg *config.Config, service string) (*zap.Logger, error) {
    var zcfg zap.Config
    if strings.EqualFold(cfg.Env, "development") {
        zcfg = zap.NewDevelopmentConfig()
    } else {
        zcfg = zap.NewProductionConfig()
        zcfg.Sampling = &zap.SamplingConfig{
            Initial:    100,
            Thereafter: 100,
        }
    }

    lvl, err := zapcore.ParseLevel(cfg.LogLevel)
    if err != nil {
        return nil, fmt.Errorf("parse log level: %w", err)
    }
    zcfg.Level = zap.NewAtomicLevelAt(lvl)

    logger, err := zcfg.Build()
    if err != nil {
        return nil, fmt.Errorf("build logger: %w", err)
    }

    return logger.With(
        zap.String("service", service),
        zap.String("env", cfg.Env),
    ), nil
}

func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
    return context.WithValue(ctx, ctxKey{}, logger)
}

func FromContext(ctx context.Context) *zap.Logger {
    if ctx == nil {
        return zap.NewNop()
    }
    if logger, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok && logger != nil {
        return logger
    }
    return zap.NewNop()
}
