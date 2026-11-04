package zap

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

//------------------------------------------
//   encoder编码
//------------------------------------------

type EncoderFactory func(zapcore.EncoderConfig) zapcore.Encoder

var encoderRegistry = map[string]EncoderFactory{
	"json":    zapcore.NewJSONEncoder,
	"console": zapcore.NewConsoleEncoder,
}

// RegisterEncoder 注册钩子
func RegisterEncoder(name string, fn EncoderFactory) {
	encoderRegistry[name] = fn
}

func GetEncoder(name string) EncoderFactory {
	v, ok := encoderRegistry[name]
	if !ok {
		return nil
	}
	return v
}

// ------------------------------------------
//	encoder 构建函数
// ------------------------------------------

// NewDefaultEncoder 默认encoder
func NewDefaultEncoder(name string) (zapcore.Encoder, error) {
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "ts"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	fn := GetEncoder(name)
	if fn == nil {
		return nil, fmt.Errorf("unknown encoder %s", name)
	}
	return fn(encCfg), nil
}
