package watch

import (
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestEventProcessorImpl_IgnorePatterns_DefaultPatterns(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Test that default ignore patterns are comprehensive
	testFiles := []struct {
		filename     string
		shouldIgnore bool
		description  string
	}{
		// Should NOT be ignored (valid JSON files)
		{"data.json", false, "regular JSON file"},
		{"config.JSON", false, "uppercase JSON file"},
		{"nested/path/file.json", false, "JSON file in subdirectory"},
		
		// Common temporary files - should be ignored
		{"temp.tmp", true, "temporary file"},
		{"backup.bak", true, "backup file"},
		{"original.orig", true, "original file"},
		{"data.backup", true, "backup file with backup extension"},
		
		// Editor temporary files - should be ignored
		{"file.swp", true, "vim swap file"},
		{"file.swo", true, "vim swap file variant"},
		{"file~", true, "emacs backup file"},
		{".#file.json", true, "emacs lock file"},
		{"#file.json#", true, "emacs auto-save file"},
		
		// IDE files - should be ignored
		{"project.sublime-workspace", true, "sublime workspace"},
		{"project.sublime-project", true, "sublime project"},
		
		// System files - should be ignored
		{".DS_Store", true, "macOS system file"},
		{"Thumbs.db", true, "Windows thumbnail cache"},
		{"desktop.ini", true, "Windows desktop config"},
		{"ehthumbs.db", true, "Windows thumbnail cache variant"},
		
		// Log files - should be ignored
		{"app.log", true, "log file"},
		{"debug.log.1", true, "rotated log file"},
		
		// Lock files - should be ignored
		{"app.lock", true, "lock file"},
		{"process.pid", true, "PID file"},
		{"file.lck", true, "lock file variant"},
		
		// Compiled files - should be ignored
		{"program.exe", true, "Windows executable"},
		{"library.dll", true, "Windows library"},
		{"library.so", true, "Linux shared library"},
		{"library.dylib", true, "macOS dynamic library"},
		{"object.o", true, "object file"},
		
		// Archive files - should be ignored
		{"archive.zip", true, "zip archive"},
		{"backup.tar.gz", true, "compressed tar archive"},
		{"data.rar", true, "rar archive"},
	}

	for _, tt := range testFiles {
		t.Run(tt.description, func(t *testing.T) {
			ignored := processor.shouldIgnoreFile(tt.filename)
			
			if ignored != tt.shouldIgnore {
				t.Errorf("File %s (%s): expected ignore=%v, got ignore=%v", 
					tt.filename, tt.description, tt.shouldIgnore, ignored)
			}
		})
	}
}

func TestEventProcessorImpl_IgnorePatterns_CustomPatterns(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Add custom ignore patterns
	processor.AddIgnorePattern("*.custom")
	processor.AddIgnorePattern("test_*")
	processor.AddIgnorePattern("*_backup.json")
	
	testFiles := []struct {
		filename     string
		shouldIgnore bool
		description  string
	}{
		{"file.custom", true, "custom extension"},
		{"test_file.json", true, "test prefix pattern"},
		{"data_backup.json", true, "backup suffix pattern"},
		{"normal.json", false, "normal file not matching custom patterns"},
		{"custom.json", false, "file not matching custom extension"},
	}

	for _, tt := range testFiles {
		t.Run(tt.description, func(t *testing.T) {
			ignored := processor.shouldIgnoreFile(tt.filename)
			
			if ignored != tt.shouldIgnore {
				t.Errorf("File %s (%s): expected ignore=%v, got ignore=%v", 
					tt.filename, tt.description, tt.shouldIgnore, ignored)
			}
		})
	}
}

func TestEventProcessorImpl_IgnorePatterns_PathMatching(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Add path-based ignore patterns
	processor.AddIgnorePattern("temp/*")
	processor.AddIgnorePattern("*/cache/*")
	processor.AddIgnorePattern("build/output/*")
	
	testFiles := []struct {
		fullPath     string
		shouldIgnore bool
		description  string
	}{
		{"temp/file.json", true, "file in temp directory"},
		{"project/cache/data.json", true, "file in cache subdirectory"},
		{"build/output/result.json", true, "file in build output"},
		{"src/main.json", false, "file in non-ignored directory"},
		{"temp_file.json", false, "file with temp in name but not in temp dir"},
	}

	for _, tt := range testFiles {
		t.Run(tt.description, func(t *testing.T) {
			ignored := processor.shouldIgnoreFile(tt.fullPath)
			
			if ignored != tt.shouldIgnore {
				t.Errorf("File %s (%s): expected ignore=%v, got ignore=%v", 
					tt.fullPath, tt.description, tt.shouldIgnore, ignored)
			}
		})
	}
}

func TestEventProcessorImpl_IgnorePatterns_GlobPatternMatching(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Test various glob patterns
	testCases := []struct {
		pattern      string
		testFiles    []struct {
			filename     string
			shouldIgnore bool
		}
		description string
	}{
		{
			pattern: "*.test.*",
			testFiles: []struct {
				filename     string
				shouldIgnore bool
			}{
				{"file.test.json", true},
				{"data.test.bak", true},
				{"test.json", false},
				{"file.json", false},
			},
			description: "middle wildcard pattern",
		},
		{
			pattern: "test_*_file.*",
			testFiles: []struct {
				filename     string
				shouldIgnore bool
			}{
				{"test_data_file.json", true},
				{"test_config_file.xml", true},
				{"test_file.json", false},
				{"data_test_file.json", false},
			},
			description: "multiple wildcard pattern",
		},
		{
			pattern: "[Tt]emp*",
			testFiles: []struct {
				filename     string
				shouldIgnore bool
			}{
				{"Temp.json", true},
				{"temp.json", true},
				{"Temperature.json", true},
				{"atemp.json", false},
			},
			description: "character class pattern",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			// Clear patterns and add the test pattern
			processor.ClearIgnorePatterns()
			processor.AddIgnorePattern(tc.pattern)
			
			for _, tf := range tc.testFiles {
				ignored := processor.shouldIgnoreFile(tf.filename)
				if ignored != tf.shouldIgnore {
					t.Errorf("Pattern %s, file %s: expected ignore=%v, got ignore=%v", 
						tc.pattern, tf.filename, tf.shouldIgnore, ignored)
				}
			}
		})
	}
}

func TestEventProcessorImpl_IgnorePatterns_ConfigurationIntegration(t *testing.T) {
	config := WatchConfig{
		DebounceDelay: 100 * time.Millisecond,
		IgnorePatterns: []string{
			"*.config",
			"temp_*",
			"*/logs/*",
		},
	}
	
	processor := NewEventProcessorWithConfig(config).(*EventProcessorImpl)
	
	testFiles := []struct {
		filename     string
		shouldIgnore bool
		description  string
	}{
		// Default patterns should still work
		{"file.tmp", true, "default temporary file"},
		{".DS_Store", true, "default system file"},
		
		// Custom patterns from config
		{"app.config", true, "config file from custom pattern"},
		{"temp_data.json", true, "temp prefix from custom pattern"},
		{"project/logs/app.log", true, "file in logs directory"},
		
		// Should not be ignored
		{"normal.json", false, "normal JSON file"},
		{"config.json", false, "JSON file with config in name"},
	}

	for _, tt := range testFiles {
		t.Run(tt.description, func(t *testing.T) {
			ignored := processor.shouldIgnoreFile(tt.filename)
			
			if ignored != tt.shouldIgnore {
				t.Errorf("File %s (%s): expected ignore=%v, got ignore=%v", 
					tt.filename, tt.description, tt.shouldIgnore, ignored)
			}
		})
	}
}

func TestEventProcessorImpl_IgnorePatterns_GetIgnorePatterns(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Get initial patterns
	initialPatterns := processor.GetIgnorePatterns()
	
	// Should have default patterns
	if len(initialPatterns) == 0 {
		t.Error("Expected default ignore patterns, got empty list")
	}
	
	// Add a custom pattern
	processor.AddIgnorePattern("*.custom")
	
	// Get updated patterns
	updatedPatterns := processor.GetIgnorePatterns()
	
	// Should have one more pattern
	if len(updatedPatterns) != len(initialPatterns)+1 {
		t.Errorf("Expected %d patterns after adding one, got %d", 
			len(initialPatterns)+1, len(updatedPatterns))
	}
	
	// Check that the custom pattern is included
	found := false
	for _, pattern := range updatedPatterns {
		if pattern == "*.custom" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Custom pattern '*.custom' not found in ignore patterns")
	}
	
	// Verify that modifying the returned slice doesn't affect internal state
	updatedPatterns[0] = "modified"
	newPatterns := processor.GetIgnorePatterns()
	if newPatterns[0] == "modified" {
		t.Error("Modifying returned patterns affected internal state")
	}
}

func TestEventProcessorImpl_IgnorePatterns_ClearIgnorePatterns(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Add custom patterns
	processor.AddIgnorePattern("*.custom1")
	processor.AddIgnorePattern("*.custom2")
	processor.AddIgnorePattern("*.custom3")
	
	// Verify patterns were added
	patterns := processor.GetIgnorePatterns()
	customCount := 0
	for _, pattern := range patterns {
		if pattern == "*.custom1" || pattern == "*.custom2" || pattern == "*.custom3" {
			customCount++
		}
	}
	if customCount != 3 {
		t.Errorf("Expected 3 custom patterns, found %d", customCount)
	}
	
	// Clear patterns
	processor.ClearIgnorePatterns()
	
	// Should only have default patterns
	clearedPatterns := processor.GetIgnorePatterns()
	defaultPatterns := getDefaultIgnorePatterns()
	
	if len(clearedPatterns) != len(defaultPatterns) {
		t.Errorf("Expected %d default patterns after clear, got %d", 
			len(defaultPatterns), len(clearedPatterns))
	}
	
	// Verify custom patterns are gone
	for _, pattern := range clearedPatterns {
		if pattern == "*.custom1" || pattern == "*.custom2" || pattern == "*.custom3" {
			t.Errorf("Custom pattern %s should have been cleared", pattern)
		}
	}
}

func TestEventProcessorImpl_IgnorePatterns_DuplicatePrevention(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	initialCount := len(processor.GetIgnorePatterns())
	
	// Add the same pattern multiple times
	processor.AddIgnorePattern("*.duplicate")
	processor.AddIgnorePattern("*.duplicate")
	processor.AddIgnorePattern("*.duplicate")
	
	finalCount := len(processor.GetIgnorePatterns())
	
	// Should only have added one pattern
	if finalCount != initialCount+1 {
		t.Errorf("Expected %d patterns after adding duplicate, got %d", 
			initialCount+1, finalCount)
	}
}

func TestEventProcessorImpl_IgnorePatterns_SecurityValidation(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	initialCount := len(processor.GetIgnorePatterns())
	
	// Test malicious patterns that should be rejected
	maliciousPatterns := []string{
		"../../../*",           // Directory traversal
		"/etc/*",               // Absolute path
		"",                     // Empty pattern
		"pattern\x00with\x00nulls", // Null bytes
		string(make([]byte, 300)), // Too long pattern
	}
	
	for _, pattern := range maliciousPatterns {
		processor.AddIgnorePattern(pattern)
	}
	
	finalCount := len(processor.GetIgnorePatterns())
	
	// Should not have added any malicious patterns
	if finalCount != initialCount {
		t.Errorf("Expected %d patterns after adding malicious patterns, got %d", 
			initialCount, finalCount)
	}
}

func TestEventProcessorImpl_IgnorePatterns_ProcessEventIntegration(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Add custom ignore pattern
	processor.AddIgnorePattern("*.ignore")
	
	// Track processed events
	processedEvents := make([]FileEvent, 0)
	processor.SetEventCallback(func(event FileEvent) error {
		processedEvents = append(processedEvents, event)
		return nil
	})
	
	testEvents := []struct {
		event        FileEvent
		shouldProcess bool
		description   string
	}{
		{
			event: FileEvent{
				Path:      "data.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			shouldProcess: true,
			description:   "normal JSON file",
		},
		{
			event: FileEvent{
				Path:      "temp.tmp",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			shouldProcess: false,
			description:   "default ignored file",
		},
		{
			event: FileEvent{
				Path:      "file.ignore",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			shouldProcess: false,
			description:   "custom ignored file",
		},
		{
			event: FileEvent{
				Path:      "readme.txt",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			shouldProcess: false,
			description:   "non-JSON file (filtered by extension)",
		},
	}
	
	for _, tt := range testEvents {
		t.Run(tt.description, func(t *testing.T) {
			initialCount := len(processedEvents)
			
			err := processor.ProcessEvent(tt.event)
			if err != nil {
				t.Errorf("ProcessEvent() should not return error, got: %v", err)
			}
			
			// Wait for debouncing
			time.Sleep(600 * time.Millisecond)
			
			finalCount := len(processedEvents)
			processed := finalCount > initialCount
			
			if processed != tt.shouldProcess {
				t.Errorf("Event %s: expected processed=%v, got processed=%v", 
					tt.description, tt.shouldProcess, processed)
			}
		})
	}
	
	// Clean up
	processor.Stop()
}

func TestEventProcessorImpl_IgnorePatterns_AdvancedGlobMatching(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Test advanced glob pattern matching
	testCases := []struct {
		pattern     string
		filename    string
		fullPath    string
		shouldMatch bool
		description string
	}{
		// Extension matching
		{"*.tmp", "file.tmp", "dir/file.tmp", true, "extension match"},
		{"*.TMP", "file.tmp", "dir/file.tmp", true, "case insensitive extension"},
		
		// Directory matching
		{"temp/*", "file.json", "temp/file.json", true, "directory pattern"},
		{"*/cache/*", "data.json", "app/cache/data.json", true, "nested directory pattern"},
		
		// Complex patterns
		{"test_*.json", "test_data.json", "test_data.json", true, "prefix with extension"},
		{"*_backup.*", "data_backup.json", "data_backup.json", true, "suffix pattern"},
		
		// Should not match
		{"*.tmp", "file.json", "file.json", false, "different extension"},
		{"temp/*", "file.json", "other/file.json", false, "different directory"},
	}
	
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			// Clear and add test pattern
			processor.ClearIgnorePatterns()
			processor.AddIgnorePattern(tc.pattern)
			
			matched := processor.matchesIgnorePattern(tc.pattern, tc.filename, tc.fullPath)
			
			if matched != tc.shouldMatch {
				t.Errorf("Pattern %s, file %s (path: %s): expected match=%v, got match=%v", 
					tc.pattern, tc.filename, tc.fullPath, tc.shouldMatch, matched)
			}
		})
	}
}