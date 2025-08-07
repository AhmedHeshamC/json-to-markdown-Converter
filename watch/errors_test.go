package watch

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestErrorCategory_String(t *testing.T) {
	tests := []struct {
		category ErrorCategory
		expected string
	}{
		{FileSystemError, "FileSystem"},
		{ConversionError, "Conversion"},
		{WatchSystemError, "WatchSystem"},
		{ConfigurationError, "Configuration"},
		{PermissionError, "Permission"},
		{ResourceError, "Resource"},
		{ErrorCategory(999), "Unknown"},
	}
	
	for _, test := range tests {
		t.Run(test.expected, func(t *testing.T) {
			result := test.category.String()
			if result != test.expected {
				t.Errorf("Expected %s, got %s", test.expected, result)
			}
		})
	}
}

func TestErrorSeverity_String(t *testing.T) {
	tests := []struct {
		severity ErrorSeverity
		expected string
	}{
		{SeverityLow, "Low"},
		{SeverityMedium, "Medium"},
		{SeverityHigh, "High"},
		{SeverityCritical, "Critical"},
		{ErrorSeverity(999), "Unknown"},
	}
	
	for _, test := range tests {
		t.Run(test.expected, func(t *testing.T) {
			result := test.severity.String()
			if result != test.expected {
				t.Errorf("Expected %s, got %s", test.expected, result)
			}
		})
	}
}

func TestWatchError_Error(t *testing.T) {
	tests := []struct {
		name     string
		error    *WatchError
		contains []string
	}{
		{
			name: "complete error",
			error: &WatchError{
				Category:  FileSystemError,
				Severity:  SeverityHigh,
				Operation: "watch",
				FilePath:  "/test/file.json",
				Message:   "file not found",
				Cause:     errors.New("no such file"),
				Timestamp: time.Now(),
			},
			contains: []string{"FileSystem:High", "Operation: watch", "File: /test/file.json", "file not found", "Cause: no such file"},
		},
		{
			name: "minimal error",
			error: &WatchError{
				Category: ConversionError,
				Severity: SeverityLow,
				Message:  "conversion failed",
			},
			contains: []string{"Conversion:Low", "conversion failed"},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := test.error.Error()
			for _, expected := range test.contains {
				if !strings.Contains(result, expected) {
					t.Errorf("Expected error message to contain '%s', got: %s", expected, result)
				}
			}
		})
	}
}

func TestWatchError_Unwrap(t *testing.T) {
	cause := errors.New("underlying error")
	watchErr := &WatchError{
		Category: FileSystemError,
		Severity: SeverityMedium,
		Message:  "test error",
		Cause:    cause,
	}
	
	unwrapped := watchErr.Unwrap()
	if unwrapped != cause {
		t.Errorf("Expected unwrapped error to be %v, got %v", cause, unwrapped)
	}
}

func TestWatchError_IsRetryable(t *testing.T) {
	tests := []struct {
		name      string
		error     *WatchError
		retryable bool
	}{
		{
			name: "retryable error",
			error: &WatchError{
				Category:  FileSystemError,
				Severity:  SeverityMedium,
				Retryable: true,
			},
			retryable: true,
		},
		{
			name: "non-retryable error",
			error: &WatchError{
				Category:  ConfigurationError,
				Severity:  SeverityHigh,
				Retryable: false,
			},
			retryable: false,
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := test.error.IsRetryable()
			if result != test.retryable {
				t.Errorf("Expected IsRetryable() to return %v, got %v", test.retryable, result)
			}
		})
	}
}

func TestWatchError_WithContext(t *testing.T) {
	watchErr := &WatchError{
		Category: FileSystemError,
		Severity: SeverityMedium,
		Message:  "test error",
		Context:  make(map[string]interface{}),
	}
	
	result := watchErr.WithContext("key", "value")
	
	if result != watchErr {
		t.Error("WithContext should return the same error instance")
	}
	
	if watchErr.Context["key"] != "value" {
		t.Error("Context was not set correctly")
	}
}

func TestDetermineRetryability(t *testing.T) {
	tests := []struct {
		name      string
		category  ErrorCategory
		severity  ErrorSeverity
		cause     error
		retryable bool
	}{
		{
			name:      "critical error not retryable",
			category:  FileSystemError,
			severity:  SeverityCritical,
			cause:     nil,
			retryable: false,
		},
		{
			name:      "configuration error not retryable",
			category:  ConfigurationError,
			severity:  SeverityMedium,
			cause:     nil,
			retryable: false,
		},
		{
			name:      "permission error not retryable",
			category:  PermissionError,
			severity:  SeverityHigh,
			cause:     nil,
			retryable: false,
		},
		{
			name:      "permission denied cause not retryable",
			category:  FileSystemError,
			severity:  SeverityMedium,
			cause:     errors.New("permission denied"),
			retryable: false,
		},
		{
			name:      "timeout cause retryable",
			category:  FileSystemError,
			severity:  SeverityMedium,
			cause:     errors.New("connection timeout"),
			retryable: true,
		},
		{
			name:      "filesystem error medium severity retryable",
			category:  FileSystemError,
			severity:  SeverityMedium,
			cause:     nil,
			retryable: true,
		},
		{
			name:      "conversion error low severity retryable",
			category:  ConversionError,
			severity:  SeverityLow,
			cause:     nil,
			retryable: true,
		},
		{
			name:      "conversion error high severity not retryable",
			category:  ConversionError,
			severity:  SeverityHigh,
			cause:     nil,
			retryable: false,
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := determineRetryability(test.category, test.severity, test.cause)
			if result != test.retryable {
				t.Errorf("Expected retryability to be %v, got %v", test.retryable, result)
			}
		})
	}
}

func TestGenerateSuggestions(t *testing.T) {
	tests := []struct {
		name        string
		category    ErrorCategory
		severity    ErrorSeverity
		operation   string
		filePath    string
		cause       error
		expectCount int
		contains    []string
	}{
		{
			name:        "filesystem error suggestions",
			category:    FileSystemError,
			severity:    SeverityMedium,
			operation:   "watch",
			filePath:    "/test/file.json",
			cause:       nil,
			expectCount: 3,
			contains:    []string{"Check if the file", "permissions", "/test/file.json"},
		},
		{
			name:        "conversion error suggestions",
			category:    ConversionError,
			severity:    SeverityMedium,
			operation:   "convert",
			filePath:    "/test/file.json",
			cause:       nil,
			expectCount: 3,
			contains:    []string{"JSON syntax", "unsupported", "/test/file.json"},
		},
		{
			name:        "permission denied suggestions",
			category:    PermissionError,
			severity:    SeverityHigh,
			operation:   "write",
			filePath:    "/test/output.md",
			cause:       errors.New("permission denied"),
			expectCount: 4,
			contains:    []string{"permissions", "different user", "ls -la"},
		},
		{
			name:        "critical severity suggestions",
			category:    WatchSystemError,
			severity:    SeverityCritical,
			operation:   "initialize",
			filePath:    "",
			cause:       nil,
			expectCount: 5,
			contains:    []string{"restarting", "system logs"},
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			suggestions := generateSuggestions(test.category, test.severity, test.operation, test.filePath, test.cause)
			
			if len(suggestions) < test.expectCount {
				t.Errorf("Expected at least %d suggestions, got %d", test.expectCount, len(suggestions))
			}
			
			for _, expected := range test.contains {
				found := false
				for _, suggestion := range suggestions {
					if strings.Contains(suggestion, expected) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected suggestions to contain '%s', got: %v", expected, suggestions)
				}
			}
		})
	}
}

func TestNewWatchError(t *testing.T) {
	cause := errors.New("test cause")
	watchErr := NewWatchError(FileSystemError, SeverityMedium, "watch", "/test/file.json", "test message", cause)
	
	if watchErr.Category != FileSystemError {
		t.Errorf("Expected category FileSystemError, got %v", watchErr.Category)
	}
	
	if watchErr.Severity != SeverityMedium {
		t.Errorf("Expected severity SeverityMedium, got %v", watchErr.Severity)
	}
	
	if watchErr.Operation != "watch" {
		t.Errorf("Expected operation 'watch', got %s", watchErr.Operation)
	}
	
	if watchErr.FilePath != "/test/file.json" {
		t.Errorf("Expected file path '/test/file.json', got %s", watchErr.FilePath)
	}
	
	if watchErr.Message != "test message" {
		t.Errorf("Expected message 'test message', got %s", watchErr.Message)
	}
	
	if watchErr.Cause != cause {
		t.Errorf("Expected cause to be %v, got %v", cause, watchErr.Cause)
	}
	
	if watchErr.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}
	
	if watchErr.Context == nil {
		t.Error("Expected context to be initialized")
	}
	
	if len(watchErr.Suggestions) == 0 {
		t.Error("Expected suggestions to be generated")
	}
}

func TestErrorConstructors(t *testing.T) {
	t.Run("NewFileSystemError", func(t *testing.T) {
		err := NewFileSystemError("watch", "/test/file.json", "file not found", nil)
		if err.Category != FileSystemError {
			t.Errorf("Expected FileSystemError category, got %v", err.Category)
		}
		if err.Operation != "watch" {
			t.Errorf("Expected operation 'watch', got %s", err.Operation)
		}
	})
	
	t.Run("NewConversionError", func(t *testing.T) {
		err := NewConversionError("/test/file.json", "invalid JSON", nil)
		if err.Category != ConversionError {
			t.Errorf("Expected ConversionError category, got %v", err.Category)
		}
		if err.Operation != "convert" {
			t.Errorf("Expected operation 'convert', got %s", err.Operation)
		}
	})
	
	t.Run("NewWatchSystemError", func(t *testing.T) {
		err := NewWatchSystemError("initialize", "fsnotify failed", nil)
		if err.Category != WatchSystemError {
			t.Errorf("Expected WatchSystemError category, got %v", err.Category)
		}
		if err.Operation != "initialize" {
			t.Errorf("Expected operation 'initialize', got %s", err.Operation)
		}
	})
	
	t.Run("NewConfigurationError", func(t *testing.T) {
		err := NewConfigurationError("invalid config", nil)
		if err.Category != ConfigurationError {
			t.Errorf("Expected ConfigurationError category, got %v", err.Category)
		}
		if err.Severity != SeverityHigh {
			t.Errorf("Expected SeverityHigh, got %v", err.Severity)
		}
	})
	
	t.Run("NewPermissionError", func(t *testing.T) {
		err := NewPermissionError("write", "/test/file.json", "access denied", nil)
		if err.Category != PermissionError {
			t.Errorf("Expected PermissionError category, got %v", err.Category)
		}
		if err.Severity != SeverityHigh {
			t.Errorf("Expected SeverityHigh, got %v", err.Severity)
		}
	})
	
	t.Run("NewResourceError", func(t *testing.T) {
		err := NewResourceError("allocate", "out of memory", nil)
		if err.Category != ResourceError {
			t.Errorf("Expected ResourceError category, got %v", err.Category)
		}
		if err.Operation != "allocate" {
			t.Errorf("Expected operation 'allocate', got %s", err.Operation)
		}
	})
}