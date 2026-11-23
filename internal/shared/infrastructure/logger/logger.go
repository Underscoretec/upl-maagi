package logger

import (
	"os"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// NewLogger creates a new zap logger based on the environment.
//
// The logger writes to stdout/stderr via zap's normal config AND tees every
// entry into the global OTel LoggerProvider via the otelzap bridge. When
// telemetry.Initialize has run, the global provider is the real OTLP/gRPC
// exporter and entries reach Loki via the otel-lgtm collector. When telemetry
// is disabled the global provider is a no-op, so the bridge is a cheap memcpy.
func NewLogger(level string, env string) (*zap.Logger, error) {
	var config zap.Config

	if env == "production" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.MessageKey = "message"
		config.EncoderConfig.LevelKey = "level"
		config.EncoderConfig.CallerKey = "caller"
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// Set log level
	logLevel := zapcore.InfoLevel
	switch level {
	case "debug":
		logLevel = zapcore.DebugLevel
	case "info":
		logLevel = zapcore.InfoLevel
	case "warn":
		logLevel = zapcore.WarnLevel
	case "error":
		logLevel = zapcore.ErrorLevel
	}
	config.Level.SetLevel(logLevel)

	stdoutLogger, err := config.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	if err != nil {
		return nil, err
	}

	// Tee stdout logging into the OTel logs pipeline so every zap line shows
	// up on the Grafana Logs Dashboard.
	otelCore := otelzap.NewCore("maagi.logger")
	teed := zap.New(
		zapcore.NewTee(stdoutLogger.Core(), otelCore),
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	return teed, nil
}

// NewTestLogger creates a logger for testing that doesn't output anything
func NewTestLogger() *zap.Logger {
	return zap.New(zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(os.Stderr),
		zapcore.ErrorLevel,
	))
}

// LoggerFromContext retrieves logger from context or returns default
func NewDefaultLogger() *zap.Logger {
	logger, _ := NewLogger("info", "development")
	return logger
}