package initial

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func InitZap(isRelease bool, path string, maxSize int, maxBackups int, maxAge int, compress bool) (*zap.Logger, error) {
	writer := zapcore.AddSync(&lumberjack.Logger{
		Filename:   path,       // 日志文件路径
		MaxSize:    maxSize,    // 单个日志文件最大尺寸(MB)
		MaxBackups: maxBackups, // 最多保留 5 个备用日志文件
		MaxAge:     maxAge,     // 最多保留 30 天日志文件
		Compress:   compress,   // 是否压缩日志文件
	})

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	var core zapcore.Core
	if isRelease {
		// json格式输出
		core = zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			writer,
			zapcore.InfoLevel,
		)
	} else {
		core = zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			writer,
			zapcore.DebugLevel,
		)
	}

	Logger := zap.New(core, zap.AddCaller())
	zap.ReplaceGlobals(Logger)

	return Logger, nil
}
