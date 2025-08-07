package watch

import (
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestPatternFiltering_Integration(t *testing.T) {
	tests := []struct {
		name           string
		configPattern  string
		filePath       string
		shouldProcess  bool
		description    string
	}{
		{
			name:          "JSON pattern matches JSON file",
			configPattern: "*.json",
			filePath:      "config.json",
			shouldProcess: true,
			description:   "Basic JSON pattern should match JSON files",
		},
		{
			name:          "JSON pattern rejects TXT file",
			configPattern: "*.json",
			filePath:      "readme.txt",
			shouldProcess: false,
			description:   "JSON pattern should reject non-JSON files",
		},
		{
			name:          "Directory pattern matches file in directory",
			configPattern: "src/*.json",
			filePath:      "src/config.json",
			shouldProcess: true,
			description:   "Directory patterns should work with path matching",
		},
		{
			name:          "Directory pattern rejects file in wrong directory",
			configPattern: "src/*.json",
			filePath:      "lib/config.json",
			shouldProcess: false,
			description:   "Directory patterns should reject files in wrong directories",
		},
		{
			name:          "Complex pattern with wildcards",
			configPattern: "test-*.json",
			filePath:      "test-data.json",
			shouldProcess: true,
			description:   "Complex patterns with wildcards should work",
		},
		{
			name:          "Double star pattern for recursive matching",
			configPattern: "**/config.json",
			filePath:      "deep/nested/path/config.json",
			shouldProcess: true,
			description:   "Double star patterns should match recursively",
		},
		{
			name:          "Case insensitive matching",
			configPattern: "*.JSON",
			filePath:      "data.json",
			shouldProcess: true,
			description:   "Pattern matching should be case insensitive",
		},
		{
			name:          "Empty pattern matches all JSON files",
			configPattern: "",
			filePath:      "any.json",
			shouldProcess: true,
			description:   "Empty pattern should fall back to extension filtering",
		},
		{
			name:          "Empty pattern rejects non-JSON files",
			configPattern: "",
			filePath:      "any.txt",
			shouldProcess: false,
			description:   "Empty pattern should still filter by extension",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create config with pattern
			config := WatchConfig{
				Pattern:       tt.configPattern,
				DebounceDelay: 50 * time.Millisecond, // Short delay for testing
			}

			// Create event processor with config
			processor := NewEventProcessorWithConfig(config)

			// Track if event was processed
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

			// Wait for debouncing
			time.Sleep(100 * time.Millisecond)

			// Verify result
			if processed != tt.shouldProcess {
				t.Errorf("%s: Event processed = %v, expected %v for pattern '%s' and path '%s'",
					tt.description, processed, tt.shouldProcess, tt.configPattern, tt.filePath)
			}
		})
	}
}

func TestPatternFiltering_MultiplePatterns(t *testing.T) {
	// Test multiple patterns using the EventProcessor API directly
	processor := NewEventProcessor()
	
	// Set multiple patterns
	patterns := []string{"*.json", "*.yaml", "config/*"}
	err := processor.SetPatterns(patterns)
	if err != nil {
		t.Fatalf("SetPatterns() error = %v", err)
	}

	tests := []struct {
		name          string
		filePath      string
		shouldProcess bool
	}{
		{
			name:          "JSON file matches first pattern",
			filePath:      "data.json",
			shouldProcess: true,
		},
		{
			name:          "YAML file matches second pattern",
			filePath:      "config.yaml",
			shouldProcess: true,
		},
		{
			name:          "File in config directory matches third pattern",
			filePath:      "config/app.properties",
			shouldProcess: true,
		},
		{
			name:          "TXT file matches no patterns",
			filePath:      "readme.txt",
			shouldProcess: false,
		},
		{
			name:          "File in wrong directory matches no patterns",
			filePath:      "src/data.json",
			shouldProcess: true, // This should match *.json pattern
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset processor state
			processor.SetDebounceDelay(50 * time.Millisecond)
			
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

			// Wait for debouncing
			time.Sleep(100 * time.Millisecond)

			// Verify result
			if processed != tt.shouldProcess {
				t.Errorf("Event processed = %v, expected %v for patterns %v and path '%s'",
					processed, tt.shouldProcess, patterns, tt.filePath)
			}
		})
	}
}

func TestPatternFiltering_PatternManagement(t *testing.T) {
	processor := NewEventProcessor()

	// Test adding patterns
	err := processor.AddPattern("*.json")
	if err != nil {
		t.Fatalf("AddPattern() error = %v", err)
	}

	err = processor.AddPattern("*.yaml")
	if err != nil {
		t.Fatalf("AddPattern() error = %v", err)
	}

	// Test getting patterns
	patterns := processor.GetPatterns()
	if len(patterns) != 2 {
		t.Errorf("GetPatterns() returned %d patterns, expected 2", len(patterns))
	}

	// Test removing pattern
	processor.RemovePattern("*.yaml")
	patterns = processor.GetPatterns()
	if len(patterns) != 1 {
		t.Errorf("After RemovePattern(), got %d patterns, expected 1", len(patterns))
	}

	// Test clearing patterns
	processor.ClearPatterns()
	patterns = processor.GetPatterns()
	if len(patterns) != 0 {
		t.Errorf("After ClearPatterns(), got %d patterns, expected 0", len(patterns))
	}
}

func TestPatternFiltering_SecurityValidation(t *testing.T) {
	processor := NewEventProcessor()

	// Test invalid patterns
	invalidPatterns := []string{
		"",                    // Empty pattern
		"../../../etc/passwd", // Directory traversal
		"/etc/passwd",         // Absolute path
		"pattern\x00",         // Null byte
		string(make([]byte, 300)), // Too long
	}

	for _, pattern := range invalidPatterns {
		err := processor.AddPattern(pattern)
		if err == nil {
			t.Errorf("AddPattern() should have failed for invalid pattern: %s", pattern)
		}
	}

	// Test setting invalid patterns
	err := processor.SetPatterns(invalidPatterns)
	if err == nil {
		t.Error("SetPatterns() should have failed for invalid patterns")
	}
}