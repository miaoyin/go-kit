package zap

import (
    "github.com/miaoyin/go-logger"
    "go.uber.org/zap"
)

//zapLogger 适配通用接口
type zapLogger struct {
    raw *zap.Logger
}

func New(raw *zap.Logger) logger.Logger {
    return &zapLogger{raw: raw.WithOptions(zap.AddCallerSkip(2))}
}

func (z *zapLogger) Debug(msg string, fields ...logger.Field) {
    z.raw.Debug(msg, convertFields(fields)...)
}

func (z *zapLogger) Info(msg string, fields ...logger.Field) {
    z.raw.Info(msg, convertFields(fields)...)
}

func (z *zapLogger) Warn(msg string, fields ...logger.Field) {
    z.raw.Warn(msg, convertFields(fields)...)
}

func (z *zapLogger) Error(msg string, fields ...logger.Field) {
    z.raw.Error(msg, convertFields(fields)...)
}

func (z *zapLogger) With(fields ...logger.Field) logger.Logger {
    newZap :=z.raw.With(convertFields(fields)...)
    return New(newZap)
}

func convertFields(fs []logger.Field) []zap.Field {
    out := make([]zap.Field, 0, len(fs))
    for _, f := range fs {
        out = append(out, zap.Any(f.Key, f.Value))
    }
    return out
}
