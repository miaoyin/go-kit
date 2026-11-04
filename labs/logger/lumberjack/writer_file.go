package lumberjack

import (
	"gopkg.in/natefinch/lumberjack.v2"
)

// FileOptions 文件选项
type FileOptions struct {
	FilePath   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
	LocalTime  bool
}

func NewDefaultFileOptions() FileOptions{
	return FileOptions{
		MaxSize:    30,
		MaxBackups: 100,
		MaxAge:     90,
		Compress:   true,
		LocalTime:  true,
	}
}

func BuildLogger(opts FileOptions) *lumberjack.Logger{
	return &lumberjack.Logger{
		Filename:   opts.FilePath,
		MaxSize:    opts.MaxSize,
		MaxBackups: opts.MaxBackups,
		MaxAge:     opts.MaxAge,
		Compress:   opts.Compress,
		LocalTime:  opts.LocalTime,
	}
}
