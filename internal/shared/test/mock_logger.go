package test

import (
	"maagi/internal/shared/domain"
)

// MockLogger provides a mock implementation of domain.Logger for testing
type MockLogger struct {
	logs []string
}

// NewMockLogger creates a new mock logger
func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs: make([]string, 0),
	}
}

// Info logs an info message
func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "INFO: "+msg)
}

// Warn logs a warning message
func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "WARN: "+msg)
}

// Error logs an error message
func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "ERROR: "+msg)
}

// Debug logs a debug message
func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "DEBUG: "+msg)
}

// Fatal logs a fatal message
func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	m.logs = append(m.logs, "FATAL: "+msg)
}

// With returns a logger with additional fields
func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	return m
}

// GetLogs returns all logged messages for testing assertions
func (m *MockLogger) GetLogs() []string {
	return m.logs
}

// Clear clears all logged messages
func (m *MockLogger) Clear() {
	m.logs = make([]string, 0)
}