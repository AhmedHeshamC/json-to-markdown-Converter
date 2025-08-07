package watch

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

// TestDebouncing_IntegrationExample demonstrates the debouncing mechanism in action
func TestDebouncing_IntegrationExample(t *testing.T) {
	// Create a processor with a short debounce delay for testing
	processor := NewEventProcessor().(*EventProcessorImpl)
	processor.SetDebounceDelay(100 * time.Millisecond)
	
	// Track processed events with timestamps
	type ProcessedEvent struct {
		Event     FileEvent
		ProcessedAt time.Time
	}
	
	var processedEvents []ProcessedEvent
	var mutex sync.Mutex
	
	// Set up callback to track when events are actually processed
	processor.SetEventCallback(func(event FileEvent) error {
		mutex.Lock()
		processedEvents = append(processedEvents, ProcessedEvent{
			Event:       event,
			ProcessedAt: time.Now(),
		})
		mutex.Unlock()
		
		fmt.Printf("Processed: %s at %v\n", event.Path, time.Now().Format("15:04:05.000"))
		return nil
	})
	
	fmt.Println("=== Debouncing Integration Test ===")
	fmt.Println("Sending rapid events for the same file...")
	
	// Send rapid successive events for the same file
	startTime := time.Now()
	events := []FileEvent{
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: startTime},
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: startTime.Add(10 * time.Millisecond)},
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: startTime.Add(20 * time.Millisecond)},
		{Path: "test.json", Operation: fsnotify.Write, Timestamp: startTime.Add(30 * time.Millisecond)},
	}
	
	for i, event := range events {
		fmt.Printf("Sending event %d: %s at %v\n", i+1, event.Path, time.Now().Format("15:04:05.000"))
		err := processor.ProcessEvent(event)
		if err != nil {
			t.Fatalf("ProcessEvent() failed: %v", err)
		}
		time.Sleep(5 * time.Millisecond) // Small delay between events
	}
	
	fmt.Println("Waiting for debounce period...")
	
	// Wait for debounce period plus buffer
	time.Sleep(150 * time.Millisecond)
	
	// Check results
	mutex.Lock()
	finalCount := len(processedEvents)
	mutex.Unlock()
	
	fmt.Printf("Final result: %d events processed (expected: 1)\n", finalCount)
	
	if finalCount != 1 {
		t.Errorf("Expected 1 processed event due to debouncing, got %d", finalCount)
	}
	
	// Test multiple files
	fmt.Println("\n=== Testing Multiple Files ===")
	fmt.Println("Sending events for different files...")
	
	// Clear previous results
	mutex.Lock()
	processedEvents = nil
	mutex.Unlock()
	
	multiFileEvents := []FileEvent{
		{Path: "file1.json", Operation: fsnotify.Write, Timestamp: time.Now()},
		{Path: "file2.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(10 * time.Millisecond)},
		{Path: "file3.json", Operation: fsnotify.Write, Timestamp: time.Now().Add(20 * time.Millisecond)},
	}
	
	for i, event := range multiFileEvents {
		fmt.Printf("Sending event %d: %s at %v\n", i+1, event.Path, time.Now().Format("15:04:05.000"))
		err := processor.ProcessEvent(event)
		if err != nil {
			t.Fatalf("ProcessEvent() failed: %v", err)
		}
	}
	
	// Wait for debounce period
	time.Sleep(150 * time.Millisecond)
	
	// Check results
	mutex.Lock()
	multiFileCount := len(processedEvents)
	mutex.Unlock()
	
	fmt.Printf("Final result: %d events processed (expected: 3)\n", multiFileCount)
	
	if multiFileCount != 3 {
		t.Errorf("Expected 3 processed events (one per file), got %d", multiFileCount)
	}
	
	// Clean up
	processor.Stop()
	fmt.Println("\n=== Test Complete ===")
}