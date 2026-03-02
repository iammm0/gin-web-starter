package initialize

import (
	"fmt"
	"os"
	"strings"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	. "gin-web-starter/global"
)

// InitLogger 初始化logger
func InitLogger() {
	logPath := fmt.Sprintf("%s/%s", strings.TrimRight(LogPath, "/"), "api.log")
	var logger *zap.Logger

	hook := lumberjack.Logger{
		Filename: logPath,
		// 最大50mb
		MaxSize: 50,
		// 做多保存历史文件数量
		MaxBackups: 20,
		// 最多保存7天
		MaxAge:   7,
		Compress: true,
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "file",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.FullCallerEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	var core zapcore.Core
	atomicLevel := zap.NewAtomicLevel()
	atomicLevel.SetLevel(zap.InfoLevel)
	core = zapcore.NewCore(
		// 输出json格式
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(&hook)),
		atomicLevel,
	)
	logger = zap.New(core)
	Logger = logger
}
