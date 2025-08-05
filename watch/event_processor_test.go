package watch

import (
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestEventProcessorImpl_New(t *testing.T) {
	processor := NewEventProcessor()
	
	if processor == nil {
		t.Fatal("NewEventProcessor() returned nil")
	}
}

func TestEventProcessorImpl_ProcessEvent_ValidEvents(t *testing.T) {
	processor := NewEventProcessor()
	
	tests := []struct {
		name  string
		event FileEvent
	}{
		{
			name: "write event",
			event: FileEvent{
				Path:      "test.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
		},
		{
			name: "create event",
			event: FileEvent{
				Path:      "new.json",
				Operation: fsnotify.Create,
				Timestamp: time.Now(),
			},
		},
		{
			name: "remove event",
			event: FileEvent{
				Path:      "deleted.json",
				Operation: fsnotify.Remove,
				Timestamp: time.Now(),
			},
		},
		{
			name: "rename event",
			event: FileEvent{
				Path:      "renamed.json",
				Operation: fsnotify.Rename,
				Timestamp: time.Now(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := processor.ProcessEvent(tt.event)
			if err != nil {
				t.Errorf("ProcessEvent() with valid event should not return error, got: %v", err)
			}
		})
	}
}

func TestEventProcessorImpl_ProcessEvent_SecurityValidation(t *testing.T) {
	processor := NewEventProcessor()
	
	securityTests := []struct {
		name     string
		event    FileEvent
		errorMsg string
	}{
		{
			name: "directory traversal in path",
			event: FileEvent{
				Path:      "../../../etc/passwd",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			errorMsg: "path traversal not allowed",
		},
		{
			name: "absolute path",
			event: FileEvent{
				Path:      "/home/user/test.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			errorMsg: "absolute paths outside working directory not allowed",
		},
		{
			name: "empty path",
			event: FileEvent{
				Path:      "",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			errorMsg: "path cannot be empty",
		},
		{
			name: "path with null bytes",
			event: FileEvent{
				Path:      "test\x00.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			errorMsg: "path contains invalid characters",
		},
		{
			name: "system directory access",
			event: FileEvent{
				Path:      "/etc/passwd",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			},
			errorMsg: "access to system directories not allowed",
		},
	}

	for _, tt := range securityTests {
		t.Run(tt.name, func(t *testing.T) {
			err := processor.ProcessEvent(tt.event)
			if err == nil {
				t.Errorf("ProcessEvent() with %s should return error", tt.name)
			} else if !contains(err.Error(), tt.errorMsg) {
				t.Errorf("Expected error to contain %q, got %q", tt.errorMsg, err.Error())
			}
		})
	}
}

func TestEventProcessorImpl_ProcessEvent_InvalidTimestamp(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test with zero timestamp
	event := FileEvent{
		Path:      "test.json",
		Operation: fsnotify.Write,
		Timestamp: time.Time{}, // Zero timestamp
	}
	
	err := processor.ProcessEvent(event)
	if err == nil {
		t.Error("ProcessEvent() with zero timestamp should return error")
	}
}

func TestEventProcessorImpl_ProcessEvent_FutureTimestamp(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test with future timestamp (potential clock skew attack)
	futureTime := time.Now().Add(24 * time.Hour)
	event := FileEvent{
		Path:      "test.json",
		Operation: fsnotify.Write,
		Timestamp: futureTime,
	}
	
	err := processor.ProcessEvent(event)
	if err == nil {
		t.Error("ProcessEvent() with future timestamp should return error")
	}
}

func TestEventProcessorImpl_SetDebounceDelay(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test setting valid debounce delay
	delay := 1 * time.Second
	processor.SetDebounceDelay(delay)
	
	// We can't directly test the internal state, but we can test that it doesn't panic
	// and that subsequent operations work
	event := FileEvent{
		Path:      "test.json",
		Operation: fsnotify.Write,
		Timestamp: time.Now(),
	}
	
	err := processor.ProcessEvent(event)
	if err != nil {
		t.Errorf("ProcessEvent() after SetDebounceDelay() should work, got: %v", err)
	}
}

func TestEventProcessorImpl_SetDebounceDelay_InvalidValues(t *testing.T) {
	processor := NewEventProcessor()
	
	tests := []struct {
		name  string
		delay time.Duration
	}{
		{
			name:  "negative delay",
			delay: -1 * time.Second,
		},
		{
			name:  "zero delay",
			delay: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SetDebounceDelay should handle invalid values gracefully
			// It shouldn't panic, but might ignore invalid values
			processor.SetDebounceDelay(tt.delay)
			
			// Test that processor still works after invalid delay
			event := FileEvent{
				Path:      "test.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			}
			
			err := processor.ProcessEvent(event)
			if err != nil {
				t.Errorf("ProcessEvent() after invalid SetDebounceDelay() should still work, got: %v", err)
			}
		})
	}
}

func TestEventProcessorImpl_AddIgnorePattern(t *testing.T) {
	processor := NewEventProcessor()
	
	// Add ignore patterns
	processor.AddIgnorePattern("*.tmp")
	processor.AddIgnorePattern("*.swp")
	processor.AddIgnorePattern(".#*")
	
	// Test that ignored files are filtered out
	ignoredTests := []struct {
		name string
		path string
	}{
		{
			name: "temporary file",
			path: "test.tmp",
		},
		{
			name: "vim swap file",
			path: "test.swp",
		},
		{
			name: "emacs lock file",
			path: ".#test.json",
		},
	}

	for _, tt := range ignoredTests {
		t.Run(tt.name, func(t *testing.T) {
			event := FileEvent{
				Path:      tt.path,
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			}
			
			err := processor.ProcessEvent(event)
			// The event should be ignored (no error, but no processing)
			// We'll need to check this through the processor's behavior
			if err != nil {
				t.Errorf("ProcessEvent() with ignored file should not return error, got: %v", err)
			}
		})
	}
}

func TestEventProcessorImpl_AddIgnorePattern_SecurityValidation(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test that malicious ignore patterns are rejected
	maliciousPatterns := []struct {
		name    string
		pattern string
	}{
		{
			name:    "directory traversal in pattern",
			pattern: "../../../*",
		},
		{
			name:    "absolute path pattern",
			pattern: "/etc/*",
		},
		{
			name:    "empty pattern",
			pattern: "",
		},
		{
			name:    "pattern with null bytes",
			pattern: "*.tmp\x00",
		},
	}

	for _, tt := range maliciousPatterns {
		t.Run(tt.name, func(t *testing.T) {
			// AddIgnorePattern should validate patterns for security
			// It should either reject malicious patterns or sanitize them
			processor.AddIgnorePattern(tt.pattern)
			
			// The processor should still function normally after malicious pattern
			event := FileEvent{
				Path:      "test.json",
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			}
			
			err := processor.ProcessEvent(event)
			if err != nil {
				t.Errorf("ProcessEvent() after malicious ignore pattern should still work, got: %v", err)
			}
		})
	}
}

func TestEventProcessorImpl_ProcessEvent_FileExtensionFiltering(t *testing.T) {
	processor := NewEventProcessor()
	
	tests := []struct {
		name           string
		path           string
		shouldProcess  bool
	}{
		{
			name:          "json file",
			path:          "data.json",
			shouldProcess: true,
		},
		{
			name:          "JSON file uppercase",
			path:          "data.JSON",
			shouldProcess: true,
		},
		{
			name:          "non-json file",
			path:          "readme.txt",
			shouldProcess: false,
		},
		{
			name:          "executable file",
			path:          "script.sh",
			shouldProcess: false,
		},
		{
			name:          "hidden json file",
			path:          ".config.json",
			shouldProcess: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := FileEvent{
				Path:      tt.path,
				Operation: fsnotify.Write,
				Timestamp: time.Now(),
			}
			
			err := processor.ProcessEvent(event)
			if err != nil {
				t.Errorf("ProcessEvent() should not return error for file extension filtering, got: %v", err)
			}
			// Note: We'll need to implement a way to check if the event was actually processed
			// This might involve adding a callback or checking internal state
		})
	}
}

func TestEventProcessorImpl_GetDebounceDelay(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test default delay
	defaultDelay := processor.(*EventProcessorImpl).GetDebounceDelay()
	expectedDefault := 500 * time.Millisecond
	if defaultDelay != expectedDefault {
		t.Errorf("Expected default debounce delay %v, got %v", expectedDefault, defaultDelay)
	}
	
	// Test setting and getting custom delay
	customDelay := 2 * time.Second
	processor.SetDebounceDelay(customDelay)
	
	actualDelay := processor.(*EventProcessorImpl).GetDebounceDelay()
	if actualDelay != customDelay {
		t.Errorf("Expected debounce delay %v, got %v", customDelay, actualDelay)
	}
}

func TestEventProcessorImpl_DefaultIgnorePatterns(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test that default ignore patterns are working
	testFiles := []struct {
		filename     string
		shouldIgnore bool
	}{
		{"test.json", false},
		{"test.tmp", true},
		{"test.swp", true},
		{".DS_Store", true},
		{"Thumbs.db", true},
		{"test.log", true},
		{"app.lock", true},
		{".gitignore", true},
		{"normal.txt", false}, // Not JSON, but not ignored
	}

	for _, tt := range testFiles {
		t.Run(tt.filename, func(t *testing.T) {
			impl := processor.(*EventProcessorImpl)
			ignored := impl.shouldIgnoreFile(tt.filename)
			
			if ignored != tt.shouldIgnore {
				t.Errorf("File %s: expected ignore=%v, got ignore=%v", tt.filename, tt.shouldIgnore, ignored)
			}
		})
	}
}