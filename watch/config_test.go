package watch

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	
	if config.DebounceDelay != 500*time.Millisecond {
		t.Errorf("Expected default DebounceDelay to be 500ms, got %v", config.DebounceDelay)
	}
	
	if config.MaxConcurrent != 4 {
		t.Errorf("Expected default MaxConcurrent to be 4, got %d", config.MaxConcurrent)
	}
	
	if config.Quiet != false {
		t.Errorf("Expected default Quiet to be false, got %v", config.Quiet)
	}
	
	if config.Recursive != false {
		t.Errorf("Expected default Recursive to be false, got %v", config.Recursive)
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      WatchConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 2,
			},
			expectError: false,
		},
		{
			name: "empty paths",
			config: WatchConfig{
				Paths: []string{},
			},
			expectError: true,
			errorMsg:    "no paths specified",
		},
		{
			name: "negative debounce delay",
			config: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: -1 * time.Second,
			},
			expectError: true,
			errorMsg:    "debounce delay cannot be negative",
		},
		{
			name: "negative max concurrent",
			config: WatchConfig{
				Paths:         []string{"test.json"},
				MaxConcurrent: -1,
			},
			expectError: true,
			errorMsg:    "max concurrent cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.config)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestApplyDefaults(t *testing.T) {
	tests := []struct {
		name     string
		input    WatchConfig
		expected WatchConfig
	}{
		{
			name: "apply all defaults",
			input: WatchConfig{
				Paths: []string{"test.json"},
			},
			expected: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "preserve existing values",
			input: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 8,
			},
			expected: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 8,
			},
		},
		{
			name: "partial defaults",
			input: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 2 * time.Second,
				// MaxConcurrent is 0, should get default
			},
			expected: WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 2 * time.Second,
				MaxConcurrent: 4,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyDefaults(tt.input)
			
			if result.DebounceDelay != tt.expected.DebounceDelay {
				t.Errorf("Expected DebounceDelay %v, got %v", tt.expected.DebounceDelay, result.DebounceDelay)
			}
			
			if result.MaxConcurrent != tt.expected.MaxConcurrent {
				t.Errorf("Expected MaxConcurrent %d, got %d", tt.expected.MaxConcurrent, result.MaxConcurrent)
			}
			
			if len(result.Paths) != len(tt.expected.Paths) {
				t.Errorf("Expected %d paths, got %d", len(tt.expected.Paths), len(result.Paths))
			}
		})
	}
}