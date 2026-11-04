package zap

import (
	"fmt"
	"os"
	"testing"

	"github.com/miaoyin/go-logger/lumberjack"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestZap_base(t *testing.T) {
	type Config struct {
		//文件选项
		lumberjack.FileOptions
		//zap选项
		ConfigOptions
		//标识：main / api / error / access
		Name    string
		Console bool
		// json / console
		Encoder string
		// 是否抄送error_sink
		CopyToErr bool
	}
	apiSink := Config{
		Name: "api",
		FileOptions: lumberjack.FileOptions{
			FilePath: "d:/a.log",
		},
		Encoder: "console",
	}
	fileWs := lumberjack.BuildLogger(apiSink.FileOptions)
	allWs := []zapcore.WriteSyncer{zapcore.AddSync(fileWs), zapcore.AddSync(os.Stdout)}
	encoder, err := NewDefaultEncoder("console")
	assert.NoError(t, err)
	core := zapcore.NewCore(encoder, zapcore.NewMultiWriteSyncer(allWs...),  zapcore.InfoLevel)
	opts := BuildZapOptions(apiSink.ConfigOptions)
	logger := zap.New(core, opts...)
	logger.Info("hello world")
}

// TestFileWrite_close 文件类型关闭
func TestFileWrite_close(t *testing.T) {
	w := zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(os.Stderr))
	fmt.Println(w)
}
