package watch

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewErrorReporter(t *testing.T) {
	reporter := NewErrorReporter()
	
	if reporter.includeStackTrace {
		t.Error("Expected includeStackTrace to be false by default")
	}
	
	if !reporter.includeTimestamp {
		t.Error("Expected includeTimestamp to be true by default")
	}
	
	if !reporter.includeSuggestions {
		t.Error("Expected includeSuggestions to be true by default")
	}
	
	if reporter.maxSuggestions != 5 {
		t.Errorf("Expected maxSuggestions to be 5, got %d", reporter.maxSuggestions)
	}
}

func TestErrorReporter_WithOptions(t *testing.T) {
	reporter := NewErrorReporter().
		WithStackTrace(true).
		WithTimestamp(false).
		WithSuggestions(false).
		WithMaxSuggestions(3)
	
	if !reporter.includeStackTrace {
		t.Error("Expected includeStackTrace to be true")
	}
	
	if reporter.includeTimestamp {
		t.Error("Expected includeTimestamp to be false")
	}
	
	if reporter.includeSuggestions {
		t.Error("Expected includeSuggestions to be false")
	}
	
	if reporter.maxSuggestions != 3 {
		t.Errorf("Expected maxSuggestions to be 3, got %d", reporter.maxSuggestions)
	}
}

func TestErrorReporter_FormatError(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category:  FileSystemError,
		Severity:  SeverityHigh,
		Operation: "watch",
		FilePath:  "/test/file.json",
		Message:   "file not found",
		Cause:     errors.New("no such file or directory"),
		Timestamp: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		Retryable: true,
		Suggestions: []string{
			"Check if the file exists",
			"Verify file permissions",
			"Ensure the path is correct",
		},
		Context: map[string]interface{}{
			"attempt": 1,
			"timeout": "30s",
		},
	}
	
	result := reporter.FormatError(watchErr)
	
	expectedParts := []string{
		"ERROR [FileSystem:High]",
		"2023-01-01 12:00:00",
		"Message: file not found",
		"Operation: watch",
		"File: /test/file.json",
		"Context:",
		"Cause: no such file or directory",
		"Status: Retryable",
		"Suggestions:",
		"• Check if the file exists",
		"• Verify file permissions",
		"• Ensure the path is correct",
	}
	
	for _, expected := range expectedParts {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected formatted error to contain '%s', got:\n%s", expected, result)
		}
	}
}

func TestErrorReporter_FormatError_WithoutTimestamp(t *testing.T) {
	reporter := NewErrorReporter().WithTimestamp(false)
	
	watchErr := &WatchError{
		Category:  ConversionError,
		Severity:  SeverityMedium,
		Message:   "invalid JSON",
		Timestamp: time.Now(),
	}
	
	result := reporter.FormatError(watchErr)
	
	if strings.Contains(result, "at 20") { // Should not contain timestamp
		t.Errorf("Expected formatted error to not contain timestamp, got:\n%s", result)
	}
	
	if !strings.Contains(result, "ERROR [Conversion:Medium]") {
		t.Errorf("Expected formatted error to contain category and severity, got:\n%s", result)
	}
}

func TestErrorReporter_FormatError_WithoutSuggestions(t *testing.T) {
	reporter := NewErrorReporter().WithSuggestions(false)
	
	watchErr := &WatchError{
		Category:  FileSystemError,
		Severity:  SeverityLow,
		Message:   "test error",
		Suggestions: []string{"suggestion 1", "suggestion 2"},
	}
	
	result := reporter.FormatError(watchErr)
	
	if strings.Contains(result, "Suggestions:") {
		t.Errorf("Expected formatted error to not contain suggestions, got:\n%s", result)
	}
}

func TestErrorReporter_FormatError_MaxSuggestions(t *testing.T) {
	reporter := NewErrorReporter().WithMaxSuggestions(2)
	
	watchErr := &WatchError{
		Category:  FileSystemError,
		Severity:  SeverityLow,
		Message:   "test error",
		Suggestions: []string{
			"suggestion 1",
			"suggestion 2",
			"suggestion 3",
			"suggestion 4",
		},
	}
	
	result := reporter.FormatError(watchErr)
	
	// Should contain first 2 suggestions
	if !strings.Contains(result, "suggestion 1") {
		t.Error("Expected to contain suggestion 1")
	}
	if !strings.Contains(result, "suggestion 2") {
		t.Error("Expected to contain suggestion 2")
	}
	
	// Should not contain suggestions 3 and 4 directly
	if strings.Contains(result, "suggestion 3") {
		t.Error("Expected to not contain suggestion 3 directly")
	}
	
	// Should contain "more suggestions" message
	if !strings.Contains(result, "and 2 more suggestions") {
		t.Error("Expected to contain 'more suggestions' message")
	}
}

func TestErrorReporter_FormatErrorBrief(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category:  FileSystemError,
		Severity:  SeverityHigh,
		Operation: "watch",
		FilePath:  "/test/file.json",
		Message:   "file not found",
	}
	
	result := reporter.FormatErrorBrief(watchErr)
	expected := "[FileSystem:High] watch (/test/file.json) file not found"
	
	if result != expected {
		t.Errorf("Expected brief format '%s', got '%s'", expected, result)
	}
}

func TestErrorReporter_FormatErrorBrief_Minimal(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category: ConversionError,
		Severity: SeverityLow,
		Message:  "invalid JSON",
	}
	
	result := reporter.FormatErrorBrief(watchErr)
	expected := "[Conversion:Low] invalid JSON"
	
	if result != expected {
		t.Errorf("Expected brief format '%s', got '%s'", expected, result)
	}
}

func TestErrorReporter_FormatErrorJSON(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category:  FileSystemError,
		Severity:  SeverityHigh,
		Operation: "watch",
		FilePath:  "/test/file.json",
		Message:   "file not found",
		Cause:     errors.New("no such file"),
		Timestamp: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		Retryable: true,
		Suggestions: []string{"check file", "verify path"},
		Context: map[string]interface{}{
			"attempt": 1,
		},
	}
	
	result := reporter.FormatErrorJSON(watchErr)
	
	expectedParts := []string{
		`"category":"FileSystem"`,
		`"severity":"High"`,
		`"message":"file not found"`,
		`"operation":"watch"`,
		`"file_path":"/test/file.json"`,
		`"cause":"no such file"`,
		`"timestamp":"2023-01-01T12:00:00Z"`,
		`"retryable":true`,
		`"suggestions":["check file","verify path"]`,
		`"context":{"attempt":"1"}`,
	}
	
	for _, expected := range expectedParts {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected JSON to contain '%s', got:\n%s", expected, result)
		}
	}
	
	// Verify it's valid JSON structure
	if !strings.HasPrefix(result, "{") || !strings.HasSuffix(result, "}") {
		t.Errorf("Expected JSON format, got: %s", result)
	}
}

func TestEscapeJSON(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`hello "world"`, `hello \"world\"`},
		{"line1\nline2", "line1\\nline2"},
		{"tab\there", "tab\\there"},
		{`path\to\file`, `path\\to\\file`},
		{"carriage\rreturn", "carriage\\rreturn"},
		{"normal text", "normal text"},
	}
	
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result := escapeJSON(test.input)
			if result != test.expected {
				t.Errorf("Expected escapeJSON('%s') to return '%s', got '%s'", test.input, test.expected, result)
			}
		})
	}
}

func TestGenerateErrorSummary(t *testing.T) {
	t.Run("empty errors", func(t *testing.T) {
		summary := GenerateErrorSummary([]*WatchError{})
		
		if summary.TotalErrors != 0 {
			t.Errorf("Expected TotalErrors to be 0, got %d", summary.TotalErrors)
		}
		
		if len(summary.ErrorsByCategory) != 0 {
			t.Errorf("Expected empty ErrorsByCategory, got %v", summary.ErrorsByCategory)
		}
	})
	
	t.Run("multiple errors", func(t *testing.T) {
		errors := []*WatchError{
			{
				Category:  FileSystemError,
				Severity:  SeverityHigh,
				Message:   "file not found",
				Timestamp: time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			},
			{
				Category:  FileSystemError,
				Severity:  SeverityMedium,
				Message:   "permission denied",
				Timestamp: time.Date(2023, 1, 1, 11, 0, 0, 0, time.UTC),
			},
			{
				Category:  ConversionError,
				Severity:  SeverityLow,
				Message:   "file not found", // Same message as first error
				Timestamp: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
		}
		
		summary := GenerateErrorSummary(errors)
		
		if summary.TotalErrors != 3 {
			t.Errorf("Expected TotalErrors to be 3, got %d", summary.TotalErrors)
		}
		
		if summary.ErrorsByCategory[FileSystemError] != 2 {
			t.Errorf("Expected 2 FileSystemErrors, got %d", summary.ErrorsByCategory[FileSystemError])
		}
		
		if summary.ErrorsByCategory[ConversionError] != 1 {
			t.Errorf("Expected 1 ConversionError, got %d", summary.ErrorsByCategory[ConversionError])
		}
		
		if summary.ErrorsBySeverity[SeverityHigh] != 1 {
			t.Errorf("Expected 1 High severity error, got %d", summary.ErrorsBySeverity[SeverityHigh])
		}
		
		if summary.MostCommonError != "file not found" {
			t.Errorf("Expected most common error to be 'file not found', got '%s'", summary.MostCommonError)
		}
		
		expectedFirst := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
		if !summary.FirstError.Equal(expectedFirst) {
			t.Errorf("Expected FirstError to be %v, got %v", expectedFirst, summary.FirstError)
		}
		
		expectedLast := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
		if !summary.LastError.Equal(expectedLast) {
			t.Errorf("Expected LastError to be %v, got %v", expectedLast, summary.LastError)
		}
	})
}

func TestErrorReporter_FormatErrorSummary(t *testing.T) {
	reporter := NewErrorReporter()
	
	t.Run("empty summary", func(t *testing.T) {
		summary := ErrorSummary{}
		result := reporter.FormatErrorSummary(summary)
		
		if result != "No errors recorded" {
			t.Errorf("Expected 'No errors recorded', got '%s'", result)
		}
	})
	
	t.Run("summary with errors", func(t *testing.T) {
		summary := ErrorSummary{
			TotalErrors: 10,
			ErrorsByCategory: map[ErrorCategory]int{
				FileSystemError: 6,
				ConversionError: 4,
			},
			ErrorsBySeverity: map[ErrorSeverity]int{
				SeverityHigh:   3,
				SeverityMedium: 7,
			},
			MostCommonError: "file not found",
			FirstError:      time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			LastError:       time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}
		
		result := reporter.FormatErrorSummary(summary)
		
		expectedParts := []string{
			"Error Summary: 10 total errors",
			"Time range: 10:00:00 to 12:00:00 (duration: 2h0m0s)",
			"Errors by category:",
			"FileSystem: 6 (60.0%)",
			"Conversion: 4 (40.0%)",
			"Errors by severity:",
			"High: 3 (30.0%)",
			"Medium: 7 (70.0%)",
			"Most common error: file not found",
		}
		
		for _, expected := range expectedParts {
			if !strings.Contains(result, expected) {
				t.Errorf("Expected summary to contain '%s', got:\n%s", expected, result)
			}
		}
	})
}

func TestErrorReporter_EnrichError(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category: FileSystemError,
		Severity: SeverityMedium,
		Message:  "test error",
		Context:  make(map[string]interface{}),
	}
	
	context := ErrorContext{
		UserID:      "user123",
		SessionID:   "session456",
		RequestID:   "req789",
		Version:     "1.0.0",
		Environment: "production",
		Hostname:    "server01",
		ProcessID:   12345,
	}
	
	enrichedErr := reporter.EnrichError(watchErr, context)
	
	expectedContext := map[string]interface{}{
		"user_id":     "user123",
		"session_id":  "session456",
		"request_id":  "req789",
		"version":     "1.0.0",
		"environment": "production",
		"hostname":    "server01",
		"process_id":  12345,
	}
	
	for key, expectedValue := range expectedContext {
		if enrichedErr.Context[key] != expectedValue {
			t.Errorf("Expected context[%s] to be %v, got %v", key, expectedValue, enrichedErr.Context[key])
		}
	}
}

func TestGetErrorResolutionSteps(t *testing.T) {
	tests := []struct {
		category     ErrorCategory
		filePath     string
		expectSteps  int
		containsText []string
	}{
		{
			category:     FileSystemError,
			filePath:     "/test/file.json",
			expectSteps:  5,
			containsText: []string{"Verify the file", "permissions", "ls -la '/test/file.json'"},
		},
		{
			category:     ConversionError,
			filePath:     "/test/data.json",
			expectSteps:  5,
			containsText: []string{"JSON syntax", "validator", "cat '/test/data.json'"},
		},
		{
			category:     WatchSystemError,
			filePath:     "",
			expectSteps:  5,
			containsText: []string{"resource limits", "fsnotify", "ulimit"},
		},
		{
			category:     ConfigurationError,
			filePath:     "",
			expectSteps:  5,
			containsText: []string{"configuration parameters", "command-line", "minimal configuration"},
		},
		{
			category:     PermissionError,
			filePath:     "/test/output.md",
			expectSteps:  5,
			containsText: []string{"user permissions", "ownership", "chmod 644 '/test/output.md'"},
		},
		{
			category:     ResourceError,
			filePath:     "",
			expectSteps:  5,
			containsText: []string{"disk space", "memory usage", "df -h"},
		},
	}
	
	for _, test := range tests {
		t.Run(test.category.String(), func(t *testing.T) {
			watchErr := &WatchError{
				Category: test.category,
				FilePath: test.filePath,
			}
			
			steps := GetErrorResolutionSteps(watchErr)
			
			if len(steps) != test.expectSteps {
				t.Errorf("Expected %d steps, got %d", test.expectSteps, len(steps))
			}
			
			allSteps := strings.Join(steps, " ")
			for _, expectedText := range test.containsText {
				if !strings.Contains(allSteps, expectedText) {
					t.Errorf("Expected steps to contain '%s', got: %v", expectedText, steps)
				}
			}
		})
	}
}

func TestErrorReporter_FormatResolutionSteps(t *testing.T) {
	reporter := NewErrorReporter()
	
	watchErr := &WatchError{
		Category: FileSystemError,
		FilePath: "/test/file.json",
	}
	
	result := reporter.FormatResolutionSteps(watchErr)
	
	expectedParts := []string{
		"Resolution steps for FileSystem error:",
		"1. Verify the file or directory exists",
		"2. Check file permissions",
		"5. Test access with: ls -la '/test/file.json'",
	}
	
	for _, expected := range expectedParts {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected resolution steps to contain '%s', got:\n%s", expected, result)
		}
	}
}