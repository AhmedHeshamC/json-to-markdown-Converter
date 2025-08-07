package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchManagerImpl_New(t *testing.T) {
	manager := NewWatchManager()
	
	if manager == nil {
		t.Fatal("NewWatchManager() returned nil")
	}
	
	status := manager.GetStatus()
	if status.IsRunning {
		t.Error("New WatchManager should not be running initially")
	}
	
	if len(status.WatchedPaths) != 0 {
		t.Error("New WatchManager should have no watched paths initially")
	}
	
	if status.ProcessedFiles != 0 {
		t.Error("New WatchManager should have processed 0 files initially")
	}
	
	if status.ErrorCount != 0 {
		t.Error("New WatchManager should have 0 errors initially")
	}
}

func TestWatchManagerImpl_StartWatching_ValidConfig(t *testing.T) {
	// Create temporary directory and test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")
	if err := os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	
	manager := NewWatchManager()
	
	config := WatchConfig{
		Paths:         []string{testFile},
		OutputDir:     filepath.Join(tmpDir, "output"),
		Recursive:     false,
		DebounceDelay: 500 * time.Millisecond,
		MaxConcurrent: 4,
	}
	
	err := manager.StartWatching(config)
	if err != nil {
		t.Errorf("StartWatching() with valid config should not return error, got: %v", err)
	}
	
	status := manager.GetStatus()
	if !status.IsRunning {
		t.Error("WatchManager should be running after StartWatching()")
	}
	
	if status.StartTime.IsZero() {
		t.Error("StartTime should be set after StartWatching()")
	}
}

func TestWatchManagerImpl_StartWatching_InvalidConfig(t *testing.T) {
	manager := NewWatchManager()
	
	// Test with empty paths
	config := WatchConfig{
		Paths: []string{},
	}
	
	err := manager.StartWatching(config)
	if err == nil {
		t.Error("StartWatching() with empty paths should return error")
	}
	
	status := manager.GetStatus()
	if status.IsRunning {
		t.Error("WatchManager should not be running after failed StartWatching()")
	}
}

func TestWatchManagerImpl_StopWatching(t *testing.T) {
	// Create temporary directory and test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")
	if err := os.WriteFile(testFile, []byte(`{"test": "data"}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	
	manager := NewWatchManager()
	
	config := WatchConfig{
		Paths:         []string{testFile},
		DebounceDelay: 500 * time.Millisecond,
		MaxConcurrent: 4,
	}
	
	// Start watching first
	err := manager.StartWatching(config)
	if err != nil {
		t.Fatalf("StartWatching() failed: %v", err)
	}
	
	// Now stop watching
	err = manager.StopWatching()
	if err != nil {
		t.Errorf("StopWatching() should not return error, got: %v", err)
	}
	
	status := manager.GetStatus()
	if status.IsRunning {
		t.Error("WatchManager should not be running after StopWatching()")
	}
}

func TestWatchManagerImpl_StopWatching_NotRunning(t *testing.T) {
	manager := NewWatchManager()
	
	// Try to stop when not running
	err := manager.StopWatching()
	if err == nil {
		t.Error("StopWatching() when not running should return error")
	}
}

func TestWatchConfig_Validation(t *testing.T) {
	tests := []struct {
		name        string
		config      WatchConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config with all fields",
			config: WatchConfig{
				Paths:          []string{"test.json", "data.json"},
				OutputDir:      "./output",
				Recursive:      true,
				Pattern:        "*.json",
				DebounceDelay:  1 * time.Second,
				IgnorePatterns: []string{"*.tmp", "*.swp"},
				Quiet:          false,
				MaxConcurrent:  8,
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
			name: "nil paths",
			config: WatchConfig{
				Paths: nil,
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
		{
			name: "zero max concurrent gets default",
			config: WatchConfig{
				Paths:         []string{"test.json"},
				MaxConcurrent: 0,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			// Update paths to use the sub-test's temporary directory
			for i, p := range tt.config.Paths {
				tt.config.Paths[i] = filepath.Join(tmpDir, filepath.Base(p))
			}
			// Create dummy files for the paths in the config
			for _, p := range tt.config.Paths {
				if err := os.WriteFile(p, []byte(`{}`), 0644); err != nil {
					t.Fatalf("Failed to create test file: %v", err)
				}
			}
			manager := NewWatchManager()
			err := manager.StartWatching(tt.config)
			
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

func TestWatchConfig_Defaults(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.json")
		if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths: []string{testFile},
			// Leave other fields as zero values
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Access the internal config to verify defaults were set
		impl := manager.(*WatchManagerImpl)
		
		if impl.config.DebounceDelay != 500*time.Millisecond {
			t.Errorf("Expected default DebounceDelay to be 500ms, got %v", impl.config.DebounceDelay)
		}
		
		if impl.config.MaxConcurrent != 4 {
			t.Errorf("Expected default MaxConcurrent to be 4, got %d", impl.config.MaxConcurrent)
		}
	})
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if i+len(substr) <= len(s) && s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestWatchManagerImpl_AddPath(t *testing.T) {
	t.Run("add valid path", func(t *testing.T) {
		tmpDir := t.TempDir()
		initialFile := filepath.Join(tmpDir, "initial.json")
		newFile := filepath.Join(tmpDir, "new.json")
		if err := os.WriteFile(initialFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		if err := os.WriteFile(newFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		// Start with initial config
		config := WatchConfig{
			Paths:         []string{initialFile},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Test adding a valid path
		err = manager.AddPath(newFile)
		if err != nil {
			t.Errorf("AddPath() with valid path should not return error, got: %v", err)
		}
		
		status := manager.GetStatus()
		if len(status.WatchedPaths) != 2 {
			t.Errorf("Expected 2 watched paths after AddPath(), got %d", len(status.WatchedPaths))
		}
		
		// Verify the new path is in the list
		found := false
		for _, path := range status.WatchedPaths {
			if path == newFile {
				found = true
				break
			}
		}
		if !found {
			t.Error("New path should be in watched paths list")
		}
	})
}

func TestWatchManagerImpl_AddPath_SecurityValidation(t *testing.T) {
	t.Run("security validation", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.json")
		if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths:         []string{testFile},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Test security-related path validation
		securityTests := []struct {
			name     string
			path     string
			errorMsg string
		}{
			{
				name:     "directory traversal attack",
				path:     "../../../etc/passwd",
				errorMsg: "path traversal not allowed",
			},
			{
				name:     "absolute path outside working directory",
				path:     "/home/user/test.json",
				errorMsg: "absolute paths outside working directory not allowed",
			},
			{
				name:     "empty path",
				path:     "",
				errorMsg: "path cannot be empty",
			},
			{
				name:     "path with null bytes",
				path:     "test\x00.json",
				errorMsg: "path contains invalid characters",
			},
			{
				name:     "path too long",
				path:     string(make([]byte, 5000)), // Very long path
				errorMsg: "path too long",
			},
		}
		
		for _, tt := range securityTests {
			t.Run(tt.name, func(t *testing.T) {
				err := manager.AddPath(tt.path)
				if err == nil {
					t.Errorf("AddPath() with %s should return error", tt.name)
				} else if !contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorMsg, err.Error())
				}
			})
		}
	})
}

func TestWatchManagerImpl_AddPath_NotRunning(t *testing.T) {
	manager := NewWatchManager()
	
	// Try to add path when not running
	err := manager.AddPath("test.json")
	if err == nil {
		t.Error("AddPath() when not running should return error")
	}
}

func TestWatchManagerImpl_AddPath_Duplicate(t *testing.T) {
	t.Run("duplicate path", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.json")
		if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths:         []string{testFile},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Try to add duplicate path
		err = manager.AddPath(testFile)
		if err == nil {
			t.Error("AddPath() with duplicate path should return error")
		}
		
		// Verify paths list didn't change
		status := manager.GetStatus()
		if len(status.WatchedPaths) != 1 {
			t.Errorf("Expected 1 watched path after duplicate AddPath(), got %d", len(status.WatchedPaths))
		}
	})
}

func TestWatchManagerImpl_RemovePath(t *testing.T) {
	t.Run("remove valid path", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile1 := filepath.Join(tmpDir, "test1.json")
		testFile2 := filepath.Join(tmpDir, "test2.json")
		testFile3 := filepath.Join(tmpDir, "test3.json")
		if err := os.WriteFile(testFile1, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		if err := os.WriteFile(testFile2, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		if err := os.WriteFile(testFile3, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths:         []string{testFile1, testFile2, testFile3},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Remove a path
		err = manager.RemovePath(testFile2)
		if err != nil {
			t.Errorf("RemovePath() with valid path should not return error, got: %v", err)
		}
		
		status := manager.GetStatus()
		if len(status.WatchedPaths) != 2 {
			t.Errorf("Expected 2 watched paths after RemovePath(), got %d", len(status.WatchedPaths))
		}
		
		// Verify the path was removed
		for _, path := range status.WatchedPaths {
			if path == testFile2 {
				t.Error("Removed path should not be in watched paths list")
			}
		}
	})
}

func TestWatchManagerImpl_RemovePath_NotFound(t *testing.T) {
	t.Run("path not found", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.json")
		if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths:         []string{testFile},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Try to remove non-existent path
		err = manager.RemovePath("nonexistent.json")
		if err == nil {
			t.Error("RemovePath() with non-existent path should return error")
		}
	})
}

func TestWatchManagerImpl_RemovePath_NotRunning(t *testing.T) {
	manager := NewWatchManager()
	
	// Try to remove path when not running
	err := manager.RemovePath("test.json")
	if err == nil {
		t.Error("RemovePath() when not running should return error")
	}
}

func TestWatchManagerImpl_RemovePath_LastPath(t *testing.T) {
	t.Run("remove last path", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.json")
		if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		manager := NewWatchManager()
		
		config := WatchConfig{
			Paths:         []string{testFile},
			DebounceDelay: 500 * time.Millisecond,
			MaxConcurrent: 4,
		}
		
		err := manager.StartWatching(config)
		if err != nil {
			t.Fatalf("StartWatching failed: %v", err)
		}
		
		// Try to remove the last path
		err = manager.RemovePath(testFile)
		if err == nil {
			t.Error("RemovePath() of last path should return error")
		}
	})
}