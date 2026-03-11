package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New creates a new zap logger based on environment
func New(env string) *zap.Logger {
	var config zap.Config

	if env == "production" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.Level = zap.NewAtomicLevelAt(zapcore.DebugLevel)
	}

	logger, err := config.Build()
	if err != nil {
		panic(err)
	}

	return logger
}

// Sync flushes any buffered log entries
func Sync(log *zap.Logger) {
	_ = log.Sync()
}

// WithRequestID adds request ID to logger
func WithRequestID(log *zap.Logger, requestID string) *zap.Logger {
	return log.With(zap.String("requestId", requestID))
}

// Default creates a default logger for development
func Default() *zap.Logger {
	env := os.Getenv("GOENV")
	if env == "" {
		env = "development"
	}
	return New(env)
}
