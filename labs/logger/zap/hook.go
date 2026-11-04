package zap

import "go.uber.org/zap/zapcore"

//------------------------------------------
//   hook钩子
//------------------------------------------

var hookRegistry = make(map[string]func(zapcore.Entry) error)

// RegisterHook 注册钩子
func RegisterHook(name string, h func(zapcore.Entry) error) {
	hookRegistry[name] = h
}

func GetHook(name string) func(zapcore.Entry) error {
	v, ok := hookRegistry[name]
	if !ok {
		return nil
	}
	return v
}
