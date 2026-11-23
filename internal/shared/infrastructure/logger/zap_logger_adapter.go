package logger

import (
	"go.uber.org/zap"

	"maagi/internal/shared/domain"
)

// ZapLoggerAdapter adapts zap.Logger to implement domain.Logger interface
type ZapLoggerAdapter struct {
	logger *zap.Logger
}

// NewZapLoggerAdapter creates a new ZapLoggerAdapter
func NewZapLoggerAdapter(logger *zap.Logger) *ZapLoggerAdapter {
	return &ZapLoggerAdapter{
		logger: logger,
	}
}

// Debug logs a debug message with optional fields
func (l *ZapLoggerAdapter) Debug(msg string, fields ...domain.Field) {
	zapFields := l.convertFields(fields)
	l.logger.Debug(msg, zapFields...)
}

// Info logs an info message with optional fields
func (l *ZapLoggerAdapter) Info(msg string, fields ...domain.Field) {
	zapFields := l.convertFields(fields)
	l.logger.Info(msg, zapFields...)
}

// Warn logs a warning message with optional fields
func (l *ZapLoggerAdapter) Warn(msg string, fields ...domain.Field) {
	zapFields := l.convertFields(fields)
	l.logger.Warn(msg, zapFields...)
}

// Error logs an error message with optional fields
func (l *ZapLoggerAdapter) Error(msg string, fields ...domain.Field) {
	zapFields := l.convertFields(fields)
	l.logger.Error(msg, zapFields...)
}

// Fatal logs a fatal message with optional fields and exits
func (l *ZapLoggerAdapter) Fatal(msg string, fields ...domain.Field) {
	zapFields := l.convertFields(fields)
	l.logger.Fatal(msg, zapFields...)
}

// With creates a child logger with additional fields
func (l *ZapLoggerAdapter) With(fields ...domain.Field) domain.Logger {
	zapFields := l.convertFields(fields)
	childLogger := l.logger.With(zapFields...)
	return &ZapLoggerAdapter{
		logger: childLogger,
	}
}

// convertFields converts domain.Field slice to zap.Field slice
func (l *ZapLoggerAdapter) convertFields(fields []domain.Field) []zap.Field {
	if len(fields) == 0 {
		return nil
	}

	zapFields := make([]zap.Field, len(fields))
	for i, field := range fields {
		zapFields[i] = zap.Any(field.Key, field.Value)
	}
	return zapFields
}

// NewDomainLogger creates a domain.Logger using Zap with the specified configuration
func NewDomainLogger(level string, env string) (domain.Logger, error) {
	zapLogger, err := NewLogger(level, env)
	if err != nil {
		return nil, err
	}
	return NewZapLoggerAdapter(zapLogger), nil
}

// NewTestDomainLogger creates a domain.Logger for testing
func NewTestDomainLogger() domain.Logger {
	zapLogger := NewTestLogger()
	return NewZapLoggerAdapter(zapLogger)
}

// NewDefaultDomainLogger creates a default domain.Logger
func NewDefaultDomainLogger() domain.Logger {
	zapLogger := NewDefaultLogger()
	return NewZapLoggerAdapter(zapLogger)
}