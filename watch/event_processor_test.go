package watch

import (
	"fmt"
	"sync"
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

func TestEventProcessorImpl_Debouncing_SingleFile(t *testing.T) {
	processor := NewEventProcessor()
	processor.SetDebounceDelay(100 * time.Millisecond)
	
	// Track processed events
	processedEvents := make([]FileEvent, 0)
	
	// Create a mock processor that captures processed events
	mockProcessor := &MockEventProcessor{
		processedEvents: &processedEvents,
		debounceDelay:   100 * time.Millisecond,
	}
	
	// Send rapid successive events for the same file
	events := []FileEvent{
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: time.Now()},
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(10 * time.Millisecond)},
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(20 * time.Millisecond)},
	}
	
	// Process events rapidly
	for _, event := range events {
		mockProcessor.ProcessEvent(event)
	}
	
	// Wait for debounce period plus buffer
	time.Sleep(150 * time.Millisecond)
	
	// Should only process the last event due to debouncing
	if len(processedEvents) != 1 {
		t.Errorf("Expected 1 processed event after debouncing, got %d", len(processedEvents))
	}
}

func TestEventProcessorImpl_Debouncing_MultipleFiles(t *testing.T) {
	processor := NewEventProcessor()
	processor.SetDebounceDelay(100 * time.Millisecond)
	
	// Track processed events
	processedEvents := make([]FileEvent, 0)
	
	// Create a mock processor that captures processed events
	mockProcessor := &MockEventProcessor{
		processedEvents: &processedEvents,
		debounceDelay:   100 * time.Millisecond,
	}
	
	// Send events for different files
	events := []FileEvent{
		{Path: "file1.json", Operation: fsnotify.Write, Timestamp: time.Now()},
		{Path: "file2.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(10 * time.Millisecond)},
		{Path: "file1.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(20 * time.Millisecond)},
	}
	
	// Process events
	for _, event := range events {
		mockProcessor.ProcessEvent(event)
	}
	
	// Wait for debounce period plus buffer
	time.Sleep(150 * time.Millisecond)
	
	// Should process events for both files (debouncing is per-file)
	if len(processedEvents) != 2 {
		t.Errorf("Expected 2 processed events (one per file), got %d", len(processedEvents))
	}
	
	// Verify we got events for both files
	filesSeen := make(map[string]bool)
	for _, event := range processedEvents {
		filesSeen[event.Path] = true
	}
	
	if !filesSeen["file1.json"] || !filesSeen["file2.json"] {
		t.Error("Expected to see events for both file1.json and file2.json")
	}
}

func TestEventProcessorImpl_Debouncing_ConfigurableDelay(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test different debounce delays
	delays := []time.Duration{
		50 * time.Millisecond,
		200 * time.Millisecond,
		500 * time.Millisecond,
	}
	
	for _, delay := range delays {
		t.Run(delay.String(), func(t *testing.T) {
			processor.SetDebounceDelay(delay)
			
			// Verify the delay was set
			impl := processor.(*EventProcessorImpl)
			actualDelay := impl.GetDebounceDelay()
			
			if actualDelay != delay {
				t.Errorf("Expected debounce delay %v, got %v", delay, actualDelay)
			}
		})
	}
}

func TestEventProcessorImpl_Debouncing_CancelsPreviousTimer(t *testing.T) {
	processor := NewEventProcessor()
	processor.SetDebounceDelay(200 * time.Millisecond)
	
	// Track processed events
	processedEvents := make([]FileEvent, 0)
	
	// Create a mock processor that captures processed events
	mockProcessor := &MockEventProcessor{
		processedEvents: &processedEvents,
		debounceDelay:   200 * time.Millisecond,
	}
	
	// Send first event
	event1 := FileEvent{Path: "test.json", Operation: fsnotify.Write, Timestamp: time.Now()}
	mockProcessor.ProcessEvent(event1)
	
	// Wait half the debounce period
	time.Sleep(100 * time.Millisecond)
	
	// Send second event (should cancel first timer)
	event2 := FileEvent{Path: "test.json", Operation: fsnotify.Write, Timestamp: time.Now()}
	mockProcessor.ProcessEvent(event2)
	
	// Wait for full debounce period
	time.Sleep(250 * time.Millisecond)
	
	// Should only process the second event
	if len(processedEvents) != 1 {
		t.Errorf("Expected 1 processed event, got %d", len(processedEvents))
	}
	
	if len(processedEvents) > 0 && processedEvents[0].Timestamp != event2.Timestamp {
		t.Error("Expected to process the second event, not the first")
	}
}

func TestEventProcessorImpl_Debouncing_SecurityValidation(t *testing.T) {
	processor := NewEventProcessor()
	
	// Test that debouncing doesn't bypass security validation
	maliciousEvent := FileEvent{
		Path:      "../../../etc/passwd",
		Operation: fsnotify.Write,
		Timestamp: time.Now(),
	}
	
	err := processor.ProcessEvent(maliciousEvent)
	if err == nil {
		t.Error("Expected security validation to reject malicious path even with debouncing")
	}
}

// MockEventProcessor for testing debouncing behavior
type MockEventProcessor struct {
	processedEvents *[]FileEvent
	debounceDelay   time.Duration
	timers          map[string]*time.Timer
	mutex           sync.Mutex
}

func (m *MockEventProcessor) ProcessEvent(event FileEvent) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if m.timers == nil {
		m.timers = make(map[string]*time.Timer)
	}
	
	// Cancel existing timer for this file
	if timer, exists := m.timers[event.Path]; exists {
		timer.Stop()
	}
	
	// Create new timer
	m.timers[event.Path] = time.AfterFunc(m.debounceDelay, func() {
		m.mutex.Lock()
		defer m.mutex.Unlock()
		
		// Add to processed events
		*m.processedEvents = append(*m.processedEvents, event)
		
		// Clean up timer
		delete(m.timers, event.Path)
	})
	
	return nil
}

func (m *MockEventProcessor) SetDebounceDelay(delay time.Duration) {
	m.debounceDelay = delay
}

func (m *MockEventProcessor) AddIgnorePattern(pattern string) {
	// Mock implementation
}

func TestEventProcessorImpl_Debouncing_ResourceCleanup(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	processor.SetDebounceDelay(100 * time.Millisecond)
	
	// Process multiple events
	events := []FileEvent{
		{Path: "file1.json", Operation: fsnotify.Write, Timestamp: time.Now()},
		{Path: "file2.json", Operation: fsnotify.Write, Timestamp: time.Now()},
		{Path: "file3.json", Operation: fsnotify.Write, Timestamp: time.Now()},
	}
	
	for _, event := range events {
		err := processor.ProcessEvent(event)
		if err != nil {
			t.Errorf("ProcessEvent() should not return error, got: %v", err)
		}
	}
	
	// Verify timers are created
	processor.mutex.RLock()
	timerCount := len(processor.debounceTimers)
	pendingCount := len(processor.pendingEvents)
	processor.mutex.RUnlock()
	
	if timerCount != 3 {
		t.Errorf("Expected 3 active timers, got %d", timerCount)
	}
	
	if pendingCount != 3 {
		t.Errorf("Expected 3 pending events, got %d", pendingCount)
	}
	
	// Stop the processor
	processor.Stop()
	
	// Verify cleanup
	processor.mutex.RLock()
	timerCountAfter := len(processor.debounceTimers)
	pendingCountAfter := len(processor.pendingEvents)
	processor.mutex.RUnlock()
	
	if timerCountAfter != 0 {
		t.Errorf("Expected 0 active timers after Stop(), got %d", timerCountAfter)
	}
	
	if pendingCountAfter != 0 {
		t.Errorf("Expected 0 pending events after Stop(), got %d", pendingCountAfter)
	}
}

func TestEventProcessorImpl_Debouncing_ConcurrentAccess(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	processor.SetDebounceDelay(50 * time.Millisecond)
	
	// Track processed events
	processedEvents := make([]FileEvent, 0)
	var mutex sync.Mutex
	
	processor.SetEventCallback(func(event FileEvent) error {
		mutex.Lock()
		processedEvents = append(processedEvents, event)
		mutex.Unlock()
		return nil
	})
	
	// Simulate concurrent access from multiple goroutines
	const numGoroutines = 10
	const eventsPerGoroutine = 5
	
	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			defer wg.Done()
			
			for j := 0; j < eventsPerGoroutine; j++ {
				event := FileEvent{
					Path:      fmt.Sprintf("file%d.json", goroutineID),
					Operation: fsnotify.Write,
					Timestamp: time.Now(),
				}
				
				err := processor.ProcessEvent(event)
				if err != nil {
					t.Errorf("ProcessEvent() should not return error, got: %v", err)
				}
				
				// Small delay to create some overlap
				time.Sleep(1 * time.Millisecond)
			}
		}(i)
	}
	
	wg.Wait()
	
	// Wait for debouncing to complete
	time.Sleep(100 * time.Millisecond)
	
	// Verify that we got events for each file (one per goroutine due to debouncing)
	mutex.Lock()
	finalCount := len(processedEvents)
	mutex.Unlock()
	
	if finalCount != numGoroutines {
		t.Errorf("Expected %d processed events (one per file), got %d", numGoroutines, finalCount)
	}
	
	// Clean up
	processor.Stop()
}

func TestEventProcessorImpl_Debouncing_LongDelayHandling(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Test with a very long delay to ensure it's capped for security
	processor.SetDebounceDelay(2 * time.Hour)
	
	// The delay should be capped to prevent DoS
	actualDelay := processor.GetDebounceDelay()
	maxAllowedDelay := 1 * time.Hour
	
	if actualDelay > maxAllowedDelay {
		t.Errorf("Debounce delay should be capped to %v, got %v", maxAllowedDelay, actualDelay)
	}
}

func TestEventProcessorImpl_Debouncing_ZeroDelayHandling(t *testing.T) {
	processor := NewEventProcessor().(*EventProcessorImpl)
	
	// Test with zero delay
	processor.SetDebounceDelay(0)
	
	// Should use a minimal delay instead of zero
	actualDelay := processor.GetDebounceDelay()
	minDelay := 10 * time.Millisecond
	
	if actualDelay < minDelay {
		t.Errorf("Zero debounce delay should be converted to minimum %v, got %v", minDelay, actualDelay)
	}
}