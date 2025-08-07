package watch

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{DEBUG, "DEBUG"},
		{INFO, "INFO"},
		{WARN, "WARN"},
		{ERROR, "ERROR"},
		{LogLevel(99), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.level.String(); got != tt.expected {
				t.Errorf("LogLevel.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestLogLevel_ShouldLog(t *testing.T) {
	tests := []struct {
		name      string
		level     LogLevel
		threshold LogLevel
		expected  bool
	}{
		{"DEBUG should log at DEBUG", DEBUG, DEBUG, true},
		{"INFO should log at DEBUG", INFO, DEBUG, true},
		{"WARN should log at DEBUG", WARN, DEBUG, true},
		{"ERROR should log at DEBUG", ERROR, DEBUG, true},
		{"DEBUG should not log at INFO", DEBUG, INFO, false},
		{"INFO should log at INFO", INFO, INFO, true},
		{"WARN should log at INFO", WARN, INFO, true},
		{"ERROR should log at INFO", ERROR, INFO, true},
		{"DEBUG should not log at WARN", DEBUG, WARN, false},
		{"INFO should not log at WARN", INFO, WARN, false},
		{"WARN should log at WARN", WARN, WARN, true},
		{"ERROR should log at WARN", ERROR, WARN, true},
		{"DEBUG should not log at ERROR", DEBUG, ERROR, false},
		{"INFO should not log at ERROR", INFO, ERROR, false},
		{"WARN should not log at ERROR", WARN, ERROR, false},
		{"ERROR should log at ERROR", ERROR, ERROR, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.level.ShouldLog(tt.threshold); got != tt.expected {
				t.Errorf("LogLevel.ShouldLog() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	if logger == nil {
		t.Fatal("NewLogger() returned nil")
	}

	// Test that logger implements Logger interface
	var _ Logger = logger
}

func TestLogger_SetLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	logger.SetLevel(DEBUG)
	
	// Test by logging a DEBUG message
	logger.Debug("test debug message")
	
	output := buf.String()
	if !strings.Contains(output, "DEBUG") {
		t.Error("Expected DEBUG message to be logged after setting level to DEBUG")
	}
}

func TestLogger_SetQuiet(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	// Test non-quiet mode
	logger.Info("test info message")
	if buf.Len() == 0 {
		t.Error("Expected message to be logged in non-quiet mode")
	}

	// Reset buffer and test quiet mode
	buf.Reset()
	logger.SetQuiet(true)
	logger.Info("test info message")
	if buf.Len() > 0 {
		t.Error("Expected no message to be logged in quiet mode for INFO level")
	}

	// Error messages should still be logged in quiet mode
	logger.Error("test error message")
	if buf.Len() == 0 {
		t.Error("Expected ERROR message to be logged even in quiet mode")
	}
}

func TestLogger_LogMethods(t *testing.T) {
	tests := []struct {
		name     string
		logFunc  func(*StructuredLogger, string)
		level    LogLevel
		expected string
	}{
		{"Debug", (*StructuredLogger).Debug, DEBUG, "DEBUG"},
		{"Info", (*StructuredLogger).Info, INFO, "INFO"},
		{"Warn", (*StructuredLogger).Warn, WARN, "WARN"},
		{"Error", (*StructuredLogger).Error, ERROR, "ERROR"},
		{"Important", (*StructuredLogger).Important, INFO, "INFO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := NewLogger(&buf, DEBUG, false)

			tt.logFunc(logger, "test message")

			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("Expected log output to contain %s, got: %s", tt.expected, output)
			}
			if !strings.Contains(output, "test message") {
				t.Errorf("Expected log output to contain message, got: %s", output)
			}
		})
	}
}

func TestLogger_WithContext(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	logger.WithContext("file", "test.json").Info("processing file")

	output := buf.String()
	if !strings.Contains(output, "file=test.json") {
		t.Errorf("Expected log output to contain context, got: %s", output)
	}
	if !strings.Contains(output, "processing file") {
		t.Errorf("Expected log output to contain message, got: %s", output)
	}
}

func TestLogger_WithMultipleContext(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	logger.WithContext("file", "test.json").
		WithContext("operation", "convert").
		Info("processing")

	output := buf.String()
	if !strings.Contains(output, "file=test.json") {
		t.Errorf("Expected log output to contain file context, got: %s", output)
	}
	if !strings.Contains(output, "operation=convert") {
		t.Errorf("Expected log output to contain operation context, got: %s", output)
	}
}

func TestLogger_Formatting(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)

	// Test timestamp format
	before := time.Now()
	logger.Info("test message")
	after := time.Now()

	output := buf.String()
	
	// Should contain timestamp in ISO format
	if !strings.Contains(output, "T") || !strings.Contains(output, "Z") {
		t.Errorf("Expected ISO timestamp format in output: %s", output)
	}

	// Parse timestamp to verify it's within expected range
	parts := strings.Fields(output)
	if len(parts) < 1 {
		t.Fatal("Expected timestamp in log output")
	}
	
	timestamp, err := time.Parse(time.RFC3339, parts[0])
	if err != nil {
		t.Errorf("Failed to parse timestamp: %v", err)
	}
	
	if timestamp.Before(before.Add(-time.Second)) || timestamp.After(after.Add(time.Second)) {
		t.Errorf("Timestamp %v not within expected range [%v, %v]", timestamp, before, after)
	}
}

func TestLogger_QuietModeFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Start in quiet mode

	// INFO and below should be filtered in quiet mode
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	
	if buf.Len() > 0 {
		t.Errorf("Expected no output in quiet mode for DEBUG/INFO/WARN, got: %s", buf.String())
	}

	// ERROR should still be logged
	logger.Error("error message")
	if buf.Len() == 0 {
		t.Error("Expected ERROR message to be logged even in quiet mode")
	}
	
	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("Expected ERROR level in output: %s", output)
	}
}

func TestLogger_LevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, WARN, false) // Only WARN and ERROR

	logger.Debug("debug message")
	logger.Info("info message")
	
	if buf.Len() > 0 {
		t.Errorf("Expected no output for DEBUG/INFO at WARN level, got: %s", buf.String())
	}

	logger.Warn("warn message")
	if !strings.Contains(buf.String(), "WARN") {
		t.Error("Expected WARN message to be logged")
	}

	buf.Reset()
	logger.Error("error message")
	if !strings.Contains(buf.String(), "ERROR") {
		t.Error("Expected ERROR message to be logged")
	}
}

func TestLogger_ImportantBypassesQuietMode(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Quiet mode

	// Regular INFO should be filtered
	logger.Info("regular info message")
	if buf.Len() > 0 {
		t.Errorf("Expected no output for regular INFO in quiet mode, got: %s", buf.String())
	}

	// Important should bypass quiet mode
	logger.Important("important message")
	if buf.Len() == 0 {
		t.Error("Expected Important message to be logged even in quiet mode")
	}
	
	output := buf.String()
	if !strings.Contains(output, "important message") {
		t.Errorf("Expected important message in output: %s", output)
	}
	if !strings.Contains(output, "INFO") {
		t.Errorf("Expected INFO level for important message: %s", output)
	}
}