package utils

import (
	"context"
	"log"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	loggerInstance *zap.Logger
	once           sync.Once
)

// LoggerKey is the type used for storing the logger in context
type LoggerKey struct{}

// RequestIDKey is the type used for storing the request ID in context
type RequestIDKey struct{}

func getOrCreateLogger() *zap.Logger {
	once.Do(func() {
		var err error

		// Define the configuration for the logger
		config := zap.Config{
			Encoding:         "json", // or "console"
			Level:            zap.NewAtomicLevelAt(zap.InfoLevel),
			OutputPaths:      []string{"stdout"},
			ErrorOutputPaths: []string{"stderr"},
			EncoderConfig: zapcore.EncoderConfig{
				TimeKey:        "time",
				LevelKey:       "level",
				NameKey:        "logger",
				CallerKey:      "caller",
				MessageKey:     "msg",
				LineEnding:     zapcore.DefaultLineEnding,
				EncodeLevel:    zapcore.LowercaseLevelEncoder, // or zapcore.CapitalLevelEncoder
				EncodeTime:     zapcore.ISO8601TimeEncoder,
				EncodeDuration: zapcore.StringDurationEncoder,
				EncodeCaller:   zapcore.ShortCallerEncoder,
			},
		}

		// Build the logger
		loggerInstance, err = config.Build()
		if err != nil {
			log.Fatalf("Error initializing logger: %v", err)
		}

		// Ensure the logger is flushed on application exit
		defer loggerInstance.Sync()
	})
	return loggerInstance
}

// GetLogger returns the global logger instance
func GetLoggerWithoutCtx() *zap.Logger {
	return getOrCreateLogger()
}

// GetLogger retrieves the logger from the context
func GetLogger(ctx context.Context) *zap.Logger {
	logger, ok := ctx.Value(LoggerKey{}).(*zap.Logger)
	if !ok {
		return zap.NewNop() // Return a no-op logger if no logger is found
	}
	return logger
}

// GetRequestID retrieves the request ID from the context
func GetRequestID(ctx context.Context) string {
	requestId, ok := ctx.Value(RequestIDKey{}).(string)
	if !ok {
		return "unknown"
	}
	return requestId
}

// LogInfo logs an info message with the requestId
func LogInfo(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetLogger(ctx)
	requestId := GetRequestID(ctx)
	extendedFields := append(fields, zap.String("requestId", requestId))
	logger.Info(msg, extendedFields...)
}

// LogError logs an error message with the requestId
func LogError(ctx context.Context, err error, fields ...zap.Field) {
	logger := GetLogger(ctx)
	requestId := GetRequestID(ctx)
	extendedFields := append(fields, zap.String("requestId", requestId))
	logger.Error(err.Error(), extendedFields...)
}

// LogErrorWithStacktrace logs an error message with the requestId and stacktrace
func LogErrorWithStacktrace(ctx context.Context, err error, fields ...zap.Field) {
	logger := GetLogger(ctx)
	requestId := GetRequestID(ctx)
	extendedFields := append(fields, zap.String("requestId", requestId), zap.Stack("stacktrace"))
	logger.Error(err.Error(), extendedFields...)
}

// LogError logs an error message with the requestId
func LogDebug(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetLogger(ctx)
	requestId := GetRequestID(ctx)
	extendedFields := append(fields, zap.String("requestId", requestId))
	logger.Debug(msg, extendedFields...)
}

// Note: It should be avoided kindly use LogInfo (LogInfoWithoutCtx logs an info message without context)
func LogInfoWithoutCtx(msg string, fields ...zap.Field) {
	logger := GetLoggerWithoutCtx()
	logger.Info(msg, fields...)
}

// Note: It should be avoided kindly use LogError (LogErrorWithoutCtx logs an err message without context)
func LogErrorWithoutCtx(err error, fields ...zap.Field) {
	logger := GetLoggerWithoutCtx()
	logger.Error(err.Error(), fields...)
}
