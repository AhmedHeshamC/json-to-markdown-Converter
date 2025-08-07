package watch

import (
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestPatternFilter_MatchesPattern(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		filePath string
		expected bool
	}{
		{
			name:     "single pattern matches",
			patterns: []string{"*.json"},
			filePath: "/path/to/file.json",
			expected: true,
		},
		{
			name:     "single pattern does not match",
			patterns: []string{"*.json"},
			filePath: "/path/to/file.txt",
			expected: false,
		},
		{
			name:     "multiple patterns with OR logic - first matches",
			patterns: []string{"*.json", "*.yaml"},
			filePath: "/path/to/config.json",
			expected: true,
		},
		{
			name:     "multiple patterns with OR logic - second matches",
			patterns: []string{"*.json", "*.yaml"},
			filePath: "/path/to/config.yaml",
			expected: true,
		},
		{
			name:     "multiple patterns with OR logic - none match",
			patterns: []string{"*.json", "*.yaml"},
			filePath: "/path/to/file.txt",
			expected: false,
		},
		{
			name:     "empty patterns list matches all",
			patterns: []string{},
			filePath: "/path/to/any-file.txt",
			expected: true,
		},
		{
			name:     "nil patterns list matches all",
			patterns: nil,
			filePath: "/path/to/any-file.txt",
			expected: true,
		},
		{
			name:     "pattern with directory path",
			patterns: []string{"src/*.json"},
			filePath: "/project/src/config.json",
			expected: true,
		},
		{
			name:     "pattern with directory path - no match",
			patterns: []string{"src/*.json"},
			filePath: "/project/lib/config.json",
			expected: false,
		},
		{
			name:     "case insensitive matching",
			patterns: []string{"*.JSON"},
			filePath: "/path/to/file.json",
			expected: true,
		},
		{
			name:     "complex glob pattern",
			patterns: []string{"**/config*.json"},
			filePath: "/deep/nested/path/config-dev.json",
			expected: true,
		},
		{
			name:     "wildcard in middle of filename",
			patterns: []string{"test-*.json"},
			filePath: "/path/test-data.json",
			expected: true,
		},
		{
			name:     "multiple wildcards",
			patterns: []string{"*-test-*.json"},
			filePath: "/path/my-test-file.json",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewPatternFilter(tt.patterns)
			result := filter.MatchesPattern(tt.filePath)
			if result != tt.expected {
				t.Errorf("MatchesPattern() = %v, expected %v for patterns %v and path %s", 
					result, tt.expected, tt.patterns, tt.filePath)
			}
		})
	}
}

func TestPatternFilter_ValidatePatterns(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		wantErr  bool
	}{
		{
			name:     "valid patterns",
			patterns: []string{"*.json", "*.yaml", "src/*.go"},
			wantErr:  false,
		},
		{
			name:     "empty pattern",
			patterns: []string{""},
			wantErr:  true,
		},
		{
			name:     "pattern with null byte",
			patterns: []string{"*.json\x00"},
			wantErr:  true,
		},
		{
			name:     "pattern with directory traversal",
			patterns: []string{"../../../etc/passwd"},
			wantErr:  true,
		},
		{
			name:     "absolute path pattern",
			patterns: []string{"/etc/config.json"},
			wantErr:  true,
		},
		{
			name:     "pattern too long",
			patterns: []string{string(make([]byte, 300))},
			wantErr:  true,
		},
		{
			name:     "valid empty list",
			patterns: []string{},
			wantErr:  false,
		},
		{
			name:     "valid nil list",
			patterns: nil,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPatternFilterWithValidation(tt.patterns)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPatternFilterWithValidation() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEventProcessor_WithPatternFiltering(t *testing.T) {
	tests := []struct {
		name           string
		patterns       []string
		filePath       string
		shouldProcess  bool
	}{
		{
			name:          "JSON file matches JSON pattern",
			patterns:      []string{"*.json"},
			filePath:      "data.json",
			shouldProcess: true,
		},
		{
			name:          "TXT file does not match JSON pattern",
			patterns:      []string{"*.json"},
			filePath:      "data.txt",
			shouldProcess: false,
		},
		{
			name:          "Multiple patterns - first matches",
			patterns:      []string{"*.json", "*.yaml"},
			filePath:      "config.json",
			shouldProcess: true,
		},
		{
			name:          "Multiple patterns - second matches",
			patterns:      []string{"*.json", "*.yaml"},
			filePath:      "config.yaml",
			shouldProcess: true,
		},
		{
			name:          "No patterns means process all JSON files",
			patterns:      []string{},
			filePath:      "any.json",
			shouldProcess: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create event processor with default config
			config := WatchConfig{
				DebounceDelay: 100 * time.Millisecond, // Shorter delay for testing
			}
			processor := NewEventProcessorWithConfig(config)
			
			// Set up pattern filtering
			if len(tt.patterns) > 0 {
				err := processor.SetPatterns(tt.patterns)
				if err != nil {
					t.Fatalf("SetPatterns() error = %v", err)
				}
			}

			processed := false
			processor.SetEventCallback(func(event FileEvent) error {
				processed = true
				return nil
			})

			// Create test event
			event := FileEvent{
				Path:      tt.filePath,
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			}

			// Process the event
			err := processor.ProcessEvent(event)
			if err != nil {
				t.Fatalf("ProcessEvent() error = %v", err)
			}

			// Wait for debouncing to complete
			time.Sleep(200 * time.Millisecond)

			if processed != tt.shouldProcess {
				t.Errorf("Event processed = %v, expected %v for patterns %v and path %s",
					processed, tt.shouldProcess, tt.patterns, tt.filePath)
			}
		})
	}
}

func TestPatternFilter_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		filePath string
		expected bool
	}{
		{
			name:     "Windows path separators",
			patterns: []string{"src\\*.json"},
			filePath: "src\\config.json",
			expected: true,
		},
		{
			name:     "Mixed path separators",
			patterns: []string{"src/*.json"},
			filePath: "src\\config.json",
			expected: true,
		},
		{
			name:     "Relative path with dots",
			patterns: []string{"./config/*.json"},
			filePath: "./config/app.json",
			expected: true,
		},
		{
			name:     "Pattern with question mark wildcard",
			patterns: []string{"test?.json"},
			filePath: "/path/test1.json",
			expected: true,
		},
		{
			name:     "Pattern with character class",
			patterns: []string{"test[0-9].json"},
			filePath: "/path/test5.json",
			expected: true,
		},
		{
			name:     "Unicode filename",
			patterns: []string{"*.json"},
			filePath: "/path/测试文件.json",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewPatternFilter(tt.patterns)
			result := filter.MatchesPattern(tt.filePath)
			if result != tt.expected {
				t.Errorf("MatchesPattern() = %v, expected %v for patterns %v and path %s",
					result, tt.expected, tt.patterns, tt.filePath)
			}
		})
	}
}

func TestPatternFilter_Performance(t *testing.T) {
	// Test with many patterns to ensure performance is acceptable
	patterns := make([]string, 100)
	for i := 0; i < 100; i++ {
		patterns[i] = "*.json"
	}
	
	filter := NewPatternFilter(patterns)
	
	// Test many file paths
	testPaths := []string{
		"/path/to/file1.json",
		"/path/to/file2.txt",
		"/path/to/file3.json",
		"/path/to/file4.yaml",
		"/path/to/file5.json",
	}
	
	start := time.Now()
	for i := 0; i < 1000; i++ {
		for _, path := range testPaths {
			filter.MatchesPattern(path)
		}
	}
	duration := time.Since(start)
	
	// Should complete in reasonable time (less than 1 second for 5000 operations)
	if duration > time.Second {
		t.Errorf("Pattern matching took too long: %v", duration)
	}
}