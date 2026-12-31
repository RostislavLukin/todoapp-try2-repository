package core_logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type loggerContextKey struct{}

var (
	logKey = loggerContextKey{}
)

type Logger struct {
	File *os.File
	Log  *zap.Logger
}

func (l *Logger) Close() {
	l.File.Close()
}

func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{
		File: l.File,
		Log:  l.Log.With(fields...),
	}
}

func ToContext(ctx context.Context, log *Logger) context.Context {
	context := context.WithValue(ctx, logKey, log)
	return context
}

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(logKey).(*Logger)

	if !ok {
		panic("FromContext: no logger in context")
	}

	return log
}

func NewLogger(config Config) (*Logger, error) {
	logLvl := zap.NewAtomicLevel()
	if err := logLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal log level: %w", err)
	}

	if err := os.MkdirAll(config.Folder, 0744); err != nil {
		return nil, fmt.Errorf(
			"MkdirAll for logger: %w",
			err,
		)
	}

	timeStamp := time.Now().Format("2006-01-02T15-04-05")

	filePath := filepath.Join(config.Folder, fmt.Sprintf("%s.log", timeStamp))

	file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE, 0755)

	if err != nil {
		return nil, fmt.Errorf(
			"OpenFile for logger: %w",
			err,
		)
	}

	encoderConfig := zap.NewDevelopmentEncoderConfig()

	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05")

	encoder := zapcore.NewConsoleEncoder(encoderConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, os.Stdout, logLvl),
		zapcore.NewCore(encoder, file, logLvl),
	)

	logger := zap.New(core, zap.AddCaller())

	return &Logger{
		File: file,
		Log:  logger,
	}, nil
}
