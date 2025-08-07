package watch

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewStatusReporter(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	
	reporter := NewStatusReporter(logger)
	if reporter == nil {
		t.Fatal("NewStatusReporter() returned nil")
	}
	
	// Test that reporter implements StatusReporter interface
	var _ StatusReporter = reporter
}

func TestStatusReporter_ReportStartup(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	config := WatchConfig{
		Paths:     []string{"/path/to/file1.json", "/path/to/dir"},
		Recursive: true,
		Pattern:   "*.json",
		Quiet:     false,
	}
	
	reporter.ReportStartup(config)
	
	output := buf.String()
	
	// Should contain startup message
	if !strings.Contains(output, "Starting watch mode") {
		t.Errorf("Expected startup message, got: %s", output)
	}
	
	// Should list watched paths
	if !strings.Contains(output, "/path/to/file1.json") {
		t.Errorf("Expected watched file path, got: %s", output)
	}
	if !strings.Contains(output, "/path/to/dir") {
		t.Errorf("Expected watched directory path, got: %s", output)
	}
	
	// Should mention recursive mode
	if !strings.Contains(output, "Recursive directory monitoring enabled") {
		t.Errorf("Expected recursive mode mention, got: %s", output)
	}
	
	// Should mention pattern
	if !strings.Contains(output, "*.json") {
		t.Errorf("Expected pattern mention, got: %s", output)
	}
}

func TestStatusReporter_ReportStartupQuietMode(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Quiet mode
	reporter := NewStatusReporter(logger)
	
	config := WatchConfig{
		Paths: []string{"/path/to/file.json"},
		Quiet: true,
	}
	
	reporter.ReportStartup(config)
	
	output := buf.String()
	
	// Should not produce output in quiet mode
	if len(output) > 0 {
		t.Errorf("Expected no output in quiet mode, got: %s", output)
	}
}

func TestStatusReporter_ReportFileChange(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	event := FileEvent{
		Path:      "/path/to/test.json",
		Operation: 2, // fsnotify.Write
		Timestamp: time.Now(),
	}
	
	reporter.ReportFileChange(event)
	
	output := buf.String()
	
	// Should contain file change message
	if !strings.Contains(output, "File changed") {
		t.Errorf("Expected file change message, got: %s", output)
	}
	
	// Should contain file path
	if !strings.Contains(output, "/path/to/test.json") {
		t.Errorf("Expected file path, got: %s", output)
	}
	
	// Should contain operation type
	if !strings.Contains(output, "WRITE") {
		t.Errorf("Expected operation type, got: %s", output)
	}
}

func TestStatusReporter_ReportConversionStart(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	reporter.ReportConversionStart("/input/test.json", "/output/test.md")
	
	output := buf.String()
	
	// Should contain conversion start message
	if !strings.Contains(output, "Converting") {
		t.Errorf("Expected conversion start message, got: %s", output)
	}
	
	// Should contain input and output paths
	if !strings.Contains(output, "/input/test.json") {
		t.Errorf("Expected input path, got: %s", output)
	}
	if !strings.Contains(output, "/output/test.md") {
		t.Errorf("Expected output path, got: %s", output)
	}
}

func TestStatusReporter_ReportConversionSuccess(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	duration := 150 * time.Millisecond
	reporter.ReportConversionSuccess("/input/test.json", "/output/test.md", duration)
	
	output := buf.String()
	
	// Should contain success message
	if !strings.Contains(output, "Successfully converted") {
		t.Errorf("Expected success message, got: %s", output)
	}
	
	// Should contain paths
	if !strings.Contains(output, "/input/test.json") {
		t.Errorf("Expected input path, got: %s", output)
	}
	if !strings.Contains(output, "/output/test.md") {
		t.Errorf("Expected output path, got: %s", output)
	}
	
	// Should contain duration
	if !strings.Contains(output, "150ms") {
		t.Errorf("Expected duration, got: %s", output)
	}
}

func TestStatusReporter_ReportConversionError(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	err := errors.New("invalid JSON syntax")
	reporter.ReportConversionError("/input/test.json", err)
	
	output := buf.String()
	
	// Should contain error message
	if !strings.Contains(output, "Conversion failed") {
		t.Errorf("Expected error message, got: %s", output)
	}
	
	// Should contain file path
	if !strings.Contains(output, "/input/test.json") {
		t.Errorf("Expected file path, got: %s", output)
	}
	
	// Should contain error details
	if !strings.Contains(output, "invalid JSON syntax") {
		t.Errorf("Expected error details, got: %s", output)
	}
	
	// Should use ERROR level
	if !strings.Contains(output, "ERROR") {
		t.Errorf("Expected ERROR level, got: %s", output)
	}
}

func TestStatusReporter_ReportWatchingStatus(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	reporter := NewStatusReporter(logger)
	
	status := WatchStatus{
		IsRunning:      true,
		WatchedPaths:   []string{"/path1", "/path2"},
		ProcessedFiles: 5,
		ErrorCount:     1,
		StartTime:      time.Now().Add(-5 * time.Minute),
		LastActivity:   time.Now().Add(-30 * time.Second),
	}
	
	reporter.ReportWatchingStatus(status)
	
	output := buf.String()
	
	// Should contain status information
	if !strings.Contains(output, "Watch status") {
		t.Errorf("Expected status message, got: %s", output)
	}
	
	// Should contain statistics
	if !strings.Contains(output, "5 files processed") {
		t.Errorf("Expected processed files count, got: %s", output)
	}
	if !strings.Contains(output, "1 errors") {
		t.Errorf("Expected error count, got: %s", output)
	}
	if !strings.Contains(output, "2 paths") {
		t.Errorf("Expected watched paths count, got: %s", output)
	}
}

func TestStatusReporter_QuietModeFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Quiet mode
	reporter := NewStatusReporter(logger)
	
	// These should not produce output in quiet mode
	reporter.ReportConversionStart("/test.json", "/test.md")
	reporter.ReportConversionSuccess("/test.json", "/test.md", 100*time.Millisecond)
	
	if buf.Len() > 0 {
		t.Errorf("Expected no output in quiet mode for success messages, got: %s", buf.String())
	}
	
	// Errors should still be reported
	err := errors.New("test error")
	reporter.ReportConversionError("/test.json", err)
	
	if buf.Len() == 0 {
		t.Error("Expected error message to be logged even in quiet mode")
	}
	
	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("Expected ERROR level in quiet mode, got: %s", output)
	}
}

func TestFormatOperation(t *testing.T) {
	tests := []struct {
		op       uint32
		expected string
	}{
		{1, "CREATE"},   // fsnotify.Create
		{2, "WRITE"},    // fsnotify.Write
		{4, "REMOVE"},   // fsnotify.Remove
		{8, "RENAME"},   // fsnotify.Rename
		{16, "CHMOD"},   // fsnotify.Chmod
		{99, "UNKNOWN"}, // Unknown operation
	}
	
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := formatOperation(tt.op); got != tt.expected {
				t.Errorf("formatOperation(%d) = %v, want %v", tt.op, got, tt.expected)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{50 * time.Millisecond, "50ms"},
		{1500 * time.Millisecond, "1.5s"},
		{2 * time.Second, "2s"},
		{90 * time.Second, "1m30s"},
		{3661 * time.Second, "1h1m1s"},
	}
	
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := formatDuration(tt.duration); got != tt.expected {
				t.Errorf("formatDuration(%v) = %v, want %v", tt.duration, got, tt.expected)
			}
		})
	}
}