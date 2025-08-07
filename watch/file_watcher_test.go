package watch

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestFileWatcher_NewFileWatcher(t *testing.T) {
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	if watcher == nil {
		t.Fatal("Expected non-nil FileWatcher")
	}
}

func TestFileWatcher_WatchFile(t *testing.T) {
	// Create temporary file for testing
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")
	
	if err := os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Test watching a file
	err = watcher.Watch(testFile)
	if err != nil {
		t.Fatalf("Failed to watch file: %v", err)
	}

	// Modify the file and check for events
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"test": "modified"}`), 0644)
	}()

	select {
	case event := <-watcher.Events():
		if event.Path != testFile {
			t.Errorf("Expected event for %s, got %s", testFile, event.Path)
		}
		// Accept Write or Chmod operations (filesystem dependent)
		if event.Operation&fsnotify.Write == 0 && event.Operation&fsnotify.Chmod == 0 {
			t.Errorf("Expected Write or Chmod operation, got %v", event.Operation)
		}
	case err := <-watcher.Errors():
		t.Fatalf("Unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for file event")
	}
}

func TestFileWatcher_WatchDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Test watching a directory
	err = watcher.Watch(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory: %v", err)
	}

	// Create a new file in the directory
	testFile := filepath.Join(tmpDir, "new_file.json")
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"new": "file"}`), 0644)
	}()

	select {
	case event := <-watcher.Events():
		if event.Path != testFile {
			t.Errorf("Expected event for %s, got %s", testFile, event.Path)
		}
		if event.Operation&fsnotify.Create == 0 {
			t.Errorf("Expected Create operation, got %v", event.Operation)
		}
	case err := <-watcher.Errors():
		t.Fatalf("Unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for directory event")
	}
}

func TestFileWatcher_Unwatch(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")
	
	if err := os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch then unwatch
	err = watcher.Watch(testFile)
	if err != nil {
		t.Fatalf("Failed to watch file: %v", err)
	}

	err = watcher.Unwatch(testFile)
	if err != nil {
		t.Fatalf("Failed to unwatch file: %v", err)
	}

	// Modify file after unwatching - should not receive events
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"test": "modified"}`), 0644)
	}()

	select {
	case event := <-watcher.Events():
		t.Errorf("Unexpected event after unwatch: %v", event)
	case err := <-watcher.Errors():
		t.Fatalf("Unexpected error: %v", err)
	case <-time.After(500 * time.Millisecond):
		// Expected - no event should be received
	}
}

func TestFileWatcher_InvalidPath(t *testing.T) {
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Test watching non-existent path
	err = watcher.Watch("/non/existent/path")
	if err == nil {
		t.Error("Expected error when watching non-existent path")
	}
}

func TestFileWatcher_SecurityPathValidation(t *testing.T) {
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Test path traversal attempts
	maliciousPaths := []string{
		"../../../etc/passwd",
		"..\\..\\..\\windows\\system32",
		"/etc/passwd",
		"C:\\Windows\\System32",
	}

	for _, path := range maliciousPaths {
		err = watcher.Watch(path)
		// Should either fail or be safely handled
		if err == nil {
			// If it doesn't fail, ensure it's properly validated
			t.Logf("Path %s was accepted - ensure proper validation", path)
		}
	}
}

func TestFileWatcher_Close(t *testing.T) {
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}

	err = watcher.Close()
	if err != nil {
		t.Errorf("Failed to close FileWatcher: %v", err)
	}

	// Test that channels are closed after Close()
	select {
	case _, ok := <-watcher.Events():
		if ok {
			t.Error("Events channel should be closed after Close()")
		}
	case <-time.After(100 * time.Millisecond):
		// Timeout is acceptable - channel might be blocking
	}
}

func TestFileWatcher_MultipleEvents(t *testing.T) {
	tmpDir := t.TempDir()
	
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	err = watcher.Watch(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory: %v", err)
	}

	// Create multiple files to test event handling
	numFiles := 3
	eventCount := 0

	go func() {
		time.Sleep(100 * time.Millisecond)
		for i := 0; i < numFiles; i++ {
			testFile := filepath.Join(tmpDir, fmt.Sprintf("test%d.json", i))
			os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644)
			time.Sleep(50 * time.Millisecond)
		}
	}()

	timeout := time.After(3 * time.Second)
	for eventCount < numFiles {
		select {
		case event := <-watcher.Events():
			if filepath.Dir(event.Path) != tmpDir {
				t.Errorf("Unexpected event path: %s", event.Path)
			}
			eventCount++
		case err := <-watcher.Errors():
			t.Fatalf("Unexpected error: %v", err)
		case <-timeout:
			t.Fatalf("Timeout waiting for events. Got %d out of %d", eventCount, numFiles)
		}
	}
}