package watch

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// LogLevel represents the severity level of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ShouldLog determines if a message at this level should be logged given the threshold
func (l LogLevel) ShouldLog(threshold LogLevel) bool {
	return l >= threshold
}

// Logger defines the interface for structured logging
type Logger interface {
	Debug(message string)
	Info(message string)
	Warn(message string)
	Error(message string)
	Important(message string) // Always logged, even in quiet mode
	WithContext(key, value string) Logger
	SetLevel(level LogLevel)
	SetQuiet(quiet bool)
}

// StructuredLogger implements the Logger interface with structured output
type StructuredLogger struct {
	writer  io.Writer
	level   LogLevel
	quiet   bool
	context map[string]string
}

// NewLogger creates a new structured logger instance
func NewLogger(writer io.Writer, level LogLevel, quiet bool) *StructuredLogger {
	return &StructuredLogger{
		writer:  writer,
		level:   level,
		quiet:   quiet,
		context: make(map[string]string),
	}
}

// SetLevel sets the minimum log level for output
func (l *StructuredLogger) SetLevel(level LogLevel) {
	l.level = level
}

// SetQuiet enables or disables quiet mode
// In quiet mode, only ERROR level messages are logged
func (l *StructuredLogger) SetQuiet(quiet bool) {
	l.quiet = quiet
}

// WithContext returns a new logger instance with additional context
func (l *StructuredLogger) WithContext(key, value string) Logger {
	newContext := make(map[string]string)
	for k, v := range l.context {
		newContext[k] = v
	}
	newContext[key] = value

	return &StructuredLogger{
		writer:  l.writer,
		level:   l.level,
		quiet:   l.quiet,
		context: newContext,
	}
}

// Debug logs a debug level message
func (l *StructuredLogger) Debug(message string) {
	l.log(DEBUG, message)
}

// Info logs an info level message
func (l *StructuredLogger) Info(message string) {
	l.log(INFO, message)
}

// Warn logs a warning level message
func (l *StructuredLogger) Warn(message string) {
	l.log(WARN, message)
}

// Error logs an error level message
func (l *StructuredLogger) Error(message string) {
	l.log(ERROR, message)
}

// Important logs an important message that bypasses quiet mode
func (l *StructuredLogger) Important(message string) {
	l.logImportant(INFO, message)
}

// log is the internal logging method that handles formatting and filtering
func (l *StructuredLogger) log(level LogLevel, message string) {
	// Check if message should be logged based on level
	if !level.ShouldLog(l.level) {
		return
	}

	// In quiet mode, only log ERROR messages
	if l.quiet && level != ERROR {
		return
	}

	// Format timestamp
	timestamp := time.Now().UTC().Format(time.RFC3339)

	// Build log entry
	var parts []string
	parts = append(parts, timestamp)
	parts = append(parts, level.String())

	// Add context if present
	if len(l.context) > 0 {
		var contextParts []string
		for key, value := range l.context {
			contextParts = append(contextParts, fmt.Sprintf("%s=%s", key, value))
		}
		parts = append(parts, strings.Join(contextParts, " "))
	}

	// Add message
	parts = append(parts, message)

	// Write to output
	logLine := strings.Join(parts, " ") + "\n"
	l.writer.Write([]byte(logLine))
}

// logImportant is like log but bypasses quiet mode filtering
func (l *StructuredLogger) logImportant(level LogLevel, message string) {
	// Check if message should be logged based on level
	if !level.ShouldLog(l.level) {
		return
	}

	// Important messages bypass quiet mode filtering

	// Format timestamp
	timestamp := time.Now().UTC().Format(time.RFC3339)

	// Build log entry
	var parts []string
	parts = append(parts, timestamp)
	parts = append(parts, level.String())

	// Add context if present
	if len(l.context) > 0 {
		var contextParts []string
		for key, value := range l.context {
			contextParts = append(contextParts, fmt.Sprintf("%s=%s", key, value))
		}
		parts = append(parts, strings.Join(contextParts, " "))
	}

	// Add message
	parts = append(parts, message)

	// Write to output
	logLine := strings.Join(parts, " ") + "\n"
	l.writer.Write([]byte(logLine))
}