package zap

import (
    "fmt"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

//-------------------------------------------------
//   配置文件参数
//-------------------------------------------------

// ConfigOptions 选项
type ConfigOptions struct {
    //日志级别
    Level      string
    AddCaller  bool
    CallerSkip int
    //AddStacktrace 打印栈信息
    AddStacktrace zapcore.Level
    EnableHooks   []string
}


// BuildZapOptions 构造选项
func BuildZapOptions(cfg ConfigOptions) []zap.Option {
    var opts []zap.Option

    if cfg.AddCaller {
        opts = append(opts, zap.AddCaller())
    }

    if cfg.AddStacktrace != zapcore.Level(-1) {
        opts = append(opts, zap.AddStacktrace(cfg.AddStacktrace))
    }

    if cfg.CallerSkip > 0 {
        opts = append(opts, zap.AddCallerSkip(cfg.CallerSkip))
    }

    var hooks []func(zapcore.Entry) error
    for _, name := range cfg.EnableHooks {
        if h, ok := hookRegistry[name]; ok {
            hooks = append(hooks, h)
        }
    }
    if len(hooks) > 0 {
        opts = append(opts, zap.Hooks(hooks...))
    }
    return opts
}

//-------------------------------------------------
//   构造参数参数
//-------------------------------------------------

//CoreBuildOption 构建core
type CoreBuildOption struct{
    // 编码器配置
    EncoderType string // json / console
    EncoderCfg  zapcore.EncoderConfig

    // 输出目标集合：file、stdout、remote、errorFile 全部塞这里
    Writers []zapcore.WriteSyncer

    // 日志级别
    Level zapcore.LevelEnabler

    // 全局固定字段，每个日志都带上（env/node等）
    InitialFields []zap.Field

    // zap hooks
    Hooks []func(zapcore.Entry) error
    // zap额外option，比如AddCaller、AddStacktrace
    ZapOptions []zap.Option
}

//NewDefaultCoreOption 默认参数
func NewDefaultCoreOption() CoreBuildOption {
    encCfg := zap.NewProductionEncoderConfig()
    encCfg.EncodeName = zapcore.FullNameEncoder

    return CoreBuildOption{
        EncoderType: "json",
        EncoderCfg:  encCfg,
        ZapOptions: []zap.Option{
            zap.AddCaller(),
        },
    }
}

//-------------------------------------------------
//   构造入口
//-------------------------------------------------

//BuildCore 构建core
func BuildCore(opt CoreBuildOption) (zapcore.Core, *zap.Logger, error) {
    var enc zapcore.Encoder
    switch opt.EncoderType {
    case "json":
        enc = zapcore.NewJSONEncoder(opt.EncoderCfg)
    case "console":
        enc = zapcore.NewConsoleEncoder(opt.EncoderCfg)
    default:
        return nil, nil, fmt.Errorf("unsupported encoder type: %s", opt.EncoderType)
    }

    // 多路输出：多个WriteSyncer
    multiWs := zapcore.NewMultiWriteSyncer(opt.Writers...)

    //多core
    core := zapcore.NewCore(enc, multiWs, opt.Level)

    //创建logger
    zl := zap.New(core, opt.ZapOptions...)

    //固定fields
    if len(opt.InitialFields) > 0 {
        zl = zl.With(opt.InitialFields...)
    }

    //钩子
    for _, h := range opt.Hooks {
        zl = zl.WithOptions(zap.Hooks(h))
    }
    return core, zl, nil
}
