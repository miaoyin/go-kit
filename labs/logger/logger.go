package logger

import (
    "context"
)

type Logger interface {
    Debug(msg string, fields ...Field)
    Info(msg string, fields ...Field)
    Warn(msg string, fields ...Field)
    Error(msg string, fields ...Field)
    With(fields ...Field) Logger
}

type ContextLogger interface {
    Logger
    WithContext(ctx context.Context) Logger
}

type Field struct {
    Key   string
    Value any
}

//Any 支持基础类型, []基础类型, time, duration
func Any(k string, v any) Field { return Field{Key: k, Value: v} }
func Bool(k string, v bool) Field { return Field{Key: k, Value: v} }
func String(k string, v string) Field { return Field{Key: k, Value: v} }
func Int(k string, v int) Field { return Field{Key: k, Value: v} }

func Error(err error) Field             { return Field{Key: "error", Value: err.Error()} }


//--------------------------------------------
//  空实现
//--------------------------------------------
var _ Logger = (*NopLogger)(nil)

//NopLogger 空实现
type NopLogger struct{}

func (l *NopLogger) Debug(msg string, fields ...Field) {}
func (l *NopLogger) Info(msg string, fields ...Field)  {}
func (l *NopLogger) Warn(msg string, fields ...Field)  {}
func (l *NopLogger) Error(msg string, fields ...Field) {}
func (l *NopLogger) With(fields ...Field) Logger { return &NopLogger{} }
