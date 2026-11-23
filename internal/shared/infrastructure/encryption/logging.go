package encryption

// Logger defines the logging interface for the encryption package
// This abstraction allows using any logging implementation
type Logger interface {
	Debug(msg string, fields ...LogField)
	Info(msg string, fields ...LogField)
	Warn(msg string, fields ...LogField)
	Error(msg string, fields ...LogField)
}

// LogField represents a key-value pair for structured logging
type LogField struct {
	Key   string
	Value interface{}
}

// NoOpLogger implements Logger but does nothing (for testing)
type NoOpLogger struct{}

func (l *NoOpLogger) Debug(msg string, fields ...LogField) {}
func (l *NoOpLogger) Info(msg string, fields ...LogField)  {}
func (l *NoOpLogger) Warn(msg string, fields ...LogField)  {}
func (l *NoOpLogger) Error(msg string, fields ...LogField) {}

// Ensure NoOpLogger implements Logger
var _ Logger = (*NoOpLogger)(nil)
