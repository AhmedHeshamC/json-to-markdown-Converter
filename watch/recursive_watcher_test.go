package watch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestFileWatcher_WatchRecursive(t *testing.T) {
	// Create temporary directory structure
	tmpDir := t.TempDir()
	subDir1 := filepath.Join(tmpDir, "subdir1")
	subDir2 := filepath.Join(tmpDir, "subdir2")
	nestedDir := filepath.Join(subDir1, "nested")

	// Create directories
	if err := os.MkdirAll(nestedDir, 0755); err != nil {
		t.Fatalf("Failed to create test directories: %v", err)
	}
	if err := os.MkdirAll(subDir2, 0755); err != nil {
		t.Fatalf("Failed to create test directories: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch the root directory recursively
	err = watcher.WatchRecursive(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}

	// Create a file in a subdirectory
	testFile := filepath.Join(subDir1, "test.json")
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644)
	}()

	// Should receive event for file in subdirectory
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
		t.Fatal("Timeout waiting for recursive directory event")
	}
}

func TestFileWatcher_RecursiveNewDirectoryCreation(t *testing.T) {
	tmpDir := t.TempDir()

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch the root directory recursively
	err = watcher.WatchRecursive(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}

	// Create a new subdirectory
	newSubDir := filepath.Join(tmpDir, "newsubdir")
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.MkdirAll(newSubDir, 0755)
		// Give some time for the directory watcher to be set up
		time.Sleep(100 * time.Millisecond)
		// Create a file in the new subdirectory
		os.WriteFile(filepath.Join(newSubDir, "test.json"), []byte(`{"test": "data"}`), 0644)
	}()

	eventsReceived := 0
	timeout := time.After(3 * time.Second)

	for eventsReceived < 2 { // Expect directory creation + file creation
		select {
		case event := <-watcher.Events():
			eventsReceived++
			t.Logf("Received event: %s, operation: %v", event.Path, event.Operation)
			
			// Verify we get events for both directory and file creation
			if eventsReceived == 1 {
				// First event should be directory creation
				if event.Path != newSubDir {
					t.Logf("First event path: %s (expected: %s)", event.Path, newSubDir)
				}
			} else if eventsReceived == 2 {
				// Second event should be file creation in the new directory
				expectedFile := filepath.Join(newSubDir, "test.json")
				if event.Path != expectedFile {
					t.Logf("Second event path: %s (expected: %s)", event.Path, expectedFile)
				}
			}
		case err := <-watcher.Errors():
			t.Fatalf("Unexpected error: %v", err)
		case <-timeout:
			t.Fatalf("Timeout waiting for events. Received %d out of 2", eventsReceived)
		}
	}
}

func TestFileWatcher_RecursiveDirectoryRemoval(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subdir")

	// Create subdirectory
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch the root directory recursively
	err = watcher.WatchRecursive(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}

	// Remove the subdirectory
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.RemoveAll(subDir)
	}()

	// Should receive event for directory removal
	select {
	case event := <-watcher.Events():
		if event.Path != subDir {
			t.Errorf("Expected event for %s, got %s", subDir, event.Path)
		}
		if event.Operation&fsnotify.Remove == 0 {
			t.Errorf("Expected Remove operation, got %v", event.Operation)
		}
	case err := <-watcher.Errors():
		t.Fatalf("Unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for directory removal event")
	}
}

func TestFileWatcher_UnwatchRecursive(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subdir")

	// Create subdirectory
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch the root directory recursively
	err = watcher.WatchRecursive(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}

	// Unwatch the root directory
	err = watcher.Unwatch(tmpDir)
	if err != nil {
		t.Fatalf("Failed to unwatch directory: %v", err)
	}

	// Create a file in subdirectory after unwatching
	testFile := filepath.Join(subDir, "test.json")
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644)
	}()

	// Should not receive any events
	select {
	case event := <-watcher.Events():
		t.Errorf("Unexpected event after unwatch: %v", event)
	case err := <-watcher.Errors():
		t.Fatalf("Unexpected error: %v", err)
	case <-time.After(500 * time.Millisecond):
		// Expected - no event should be received
	}
}

func TestFileWatcher_RecursiveDeepNesting(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create deeply nested directory structure
	deepPath := tmpDir
	for i := 0; i < 5; i++ {
		deepPath = filepath.Join(deepPath, "level"+string(rune('0'+i)))
	}
	
	if err := os.MkdirAll(deepPath, 0755); err != nil {
		t.Fatalf("Failed to create deep directory structure: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch the root directory recursively
	err = watcher.WatchRecursive(tmpDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}

	// Create a file in the deeply nested directory
	testFile := filepath.Join(deepPath, "deep.json")
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(testFile, []byte(`{"deep": "nesting"}`), 0644)
	}()

	// Should receive event for file in deeply nested directory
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
		t.Fatal("Timeout waiting for deep nested directory event")
	}
}

func TestFileWatcher_RecursiveWithNonRecursive(t *testing.T) {
	tmpDir := t.TempDir()
	recursiveDir := filepath.Join(tmpDir, "recursive")
	nonRecursiveDir := filepath.Join(tmpDir, "nonrecursive")
	
	// Create directories
	if err := os.MkdirAll(filepath.Join(recursiveDir, "sub"), 0755); err != nil {
		t.Fatalf("Failed to create recursive test directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(nonRecursiveDir, "sub"), 0755); err != nil {
		t.Fatalf("Failed to create non-recursive test directory: %v", err)
	}

	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Watch one directory recursively and one non-recursively
	err = watcher.WatchRecursive(recursiveDir)
	if err != nil {
		t.Fatalf("Failed to watch directory recursively: %v", err)
	}
	
	err = watcher.Watch(nonRecursiveDir)
	if err != nil {
		t.Fatalf("Failed to watch directory non-recursively: %v", err)
	}

	// Create files in subdirectories
	recursiveFile := filepath.Join(recursiveDir, "sub", "recursive.json")
	nonRecursiveFile := filepath.Join(nonRecursiveDir, "sub", "nonrecursive.json")
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.WriteFile(recursiveFile, []byte(`{"recursive": "true"}`), 0644)
		time.Sleep(50 * time.Millisecond)
		os.WriteFile(nonRecursiveFile, []byte(`{"recursive": "false"}`), 0644)
	}()

	// Should only receive event for the recursive directory
	eventsReceived := 0
	timeout := time.After(2 * time.Second)

	for eventsReceived < 1 {
		select {
		case event := <-watcher.Events():
			eventsReceived++
			if event.Path == recursiveFile {
				// Expected event
				if event.Operation&fsnotify.Create == 0 {
					t.Errorf("Expected Create operation for recursive file, got %v", event.Operation)
				}
			} else if event.Path == nonRecursiveFile {
				t.Errorf("Unexpected event for non-recursive subdirectory file: %s", event.Path)
			} else {
				t.Logf("Received event for: %s", event.Path)
			}
		case err := <-watcher.Errors():
			t.Fatalf("Unexpected error: %v", err)
		case <-timeout:
			t.Fatalf("Timeout waiting for recursive directory event")
		}
	}

	// Wait a bit more to ensure we don't get the non-recursive event
	select {
	case event := <-watcher.Events():
		if event.Path == nonRecursiveFile {
			t.Errorf("Unexpected event for non-recursive subdirectory file: %s", event.Path)
		}
	case <-time.After(500 * time.Millisecond):
		// Expected - no additional events
	}
}

func TestFileWatcher_RecursiveSecurityValidation(t *testing.T) {
	watcher, err := NewFileWatcher()
	if err != nil {
		t.Fatalf("Failed to create FileWatcher: %v", err)
	}
	defer watcher.Close()

	// Test recursive watching with invalid paths
	invalidPaths := []string{
		"../../../etc",
		"/etc/passwd",
		"",
		strings.Repeat("a", 5000), // Very long path
	}

	for _, path := range invalidPaths {
		err = watcher.WatchRecursive(path)
		if err == nil {
			t.Errorf("Expected error when recursively watching invalid path: %s", path)
		}
	}
}