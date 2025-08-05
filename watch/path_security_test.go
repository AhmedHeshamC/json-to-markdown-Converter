package watch

import (
	"strings"
	"testing"
)

func TestValidatePath(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid relative path",
			path:        "data/test.json",
			expectError: false,
		},
		{
			name:        "valid file in current directory",
			path:        "test.json",
			expectError: false,
		},
		{
			name:        "empty path",
			path:        "",
			expectError: true,
			errorMsg:    "path cannot be empty",
		},
		{
			name:        "path with null byte",
			path:        "test\x00.json",
			expectError: true,
			errorMsg:    "path contains invalid characters",
		},
		{
			name:        "directory traversal with ..",
			path:        "../../../etc/passwd",
			expectError: true,
			errorMsg:    "path traversal not allowed",
		},
		{
			name:        "directory traversal in middle",
			path:        "data/../../../etc/passwd",
			expectError: true,
			errorMsg:    "path traversal not allowed",
		},
		{
			name:        "absolute path",
			path:        "/home/user/test.json",
			expectError: true,
			errorMsg:    "absolute paths outside working directory not allowed",
		},
		{
			name:        "windows absolute path",
			path:        "C:\\Windows\\System32\\config",
			expectError: true,
			errorMsg:    "access to system directories not allowed",
		},
		{
			name:        "access to /etc directory",
			path:        "/etc/passwd",
			expectError: true,
			errorMsg:    "access to system directories not allowed",
		},
		{
			name:        "access to /proc directory",
			path:        "/proc/version",
			expectError: true,
			errorMsg:    "access to system directories not allowed",
		},
		{
			name:        "path too long",
			path:        strings.Repeat("a", MaxPathLength+1),
			expectError: true,
			errorMsg:    "path too long",
		},
		{
			name:        "maximum allowed path length",
			path:        strings.Repeat("a", MaxPathLength),
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePath(tt.path)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("ValidatePath() expected error but got none")
				} else if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("ValidatePath() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestSanitizePath(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		expectError bool
	}{
		{
			name:     "clean relative path",
			input:    "data/test.json",
			expected: "data/test.json",
		},
		{
			name:     "path with redundant separators",
			input:    "data//test.json",
			expected: "data/test.json",
		},
		{
			name:     "path with current directory references",
			input:    "./data/./test.json",
			expected: "data/test.json",
		},
		{
			name:        "invalid path with traversal",
			input:       "../../../etc/passwd",
			expectError: true,
		},
		{
			name:        "empty path",
			input:       "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SanitizePath(tt.input)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("SanitizePath() expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("SanitizePath() unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("SanitizePath() = %q, expected %q", result, tt.expected)
				}
			}
		})
	}
}

func TestMaxPathLength(t *testing.T) {
	if MaxPathLength <= 0 {
		t.Error("MaxPathLength should be positive")
	}
	
	if MaxPathLength < 256 {
		t.Error("MaxPathLength should be at least 256 for reasonable file paths")
	}
	
	if MaxPathLength > 65536 {
		t.Error("MaxPathLength should not be excessively large to prevent memory issues")
	}
}

// Note: contains function is defined in manager_test.go