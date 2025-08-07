package main

import (
	"os"
	"testing"
	"time"

	"json-to-markdown-converter/watch"
)

func TestInitializeWatchMode_Integration(t *testing.T) {
	// Create a temporary directory and file for testing in the current directory
	err := os.MkdirAll("test_data", 0755)
	if err != nil {
		t.Fatalf("Failed to create test_data dir: %v", err)
	}
	defer os.RemoveAll("test_data")

	tmpFile, err := os.Create("test_data/test.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()

	tmpDir := "test_data"

	tests := []struct {
		name    string
		flags   WatchFlags
		wantErr bool
	}{
		{
			name: "successful initialization with watch flag",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test_data/test.json"},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true, // Suppress output during tests
			},
			wantErr: false,
		},
		{
			name: "successful initialization with watch-dir flag",
			flags: WatchFlags{
				WatchDir:      tmpDir,
				Recursive:     true,
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true,
			},
			wantErr: false,
		},
		{
			name: "initialization with output directory",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test_data/test.json"},
				OutputDir:     "test_data/output",
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true,
			},
			wantErr: false,
		},
		{
			name: "initialization with pattern filtering",
			flags: WatchFlags{
				WatchDir:      tmpDir,
				Pattern:       "*.json",
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true,
			},
			wantErr: false,
		},
		{
			name: "initialization failure with non-existent path",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"/non/existent/path.json"},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true,
			},
			wantErr: true,
		},
		{
			name: "initialization failure with invalid config",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
				Quiet:         true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test the initialization process step by step
			
			// Step 1: Create watch configuration from flags
			config, err := createWatchConfig(tt.flags)
			if err != nil {
				if tt.wantErr {
					return // Expected error during config creation
				}
				t.Errorf("createWatchConfig() unexpected error: %v", err)
				return
			}

			// Step 2: Validate the configuration
			if err := validateWatchConfig(config); err != nil {
				if tt.wantErr {
					return // Expected error during validation
				}
				t.Errorf("validateWatchConfig() unexpected error: %v", err)
				return
			}

			// If we reach here and expected an error, that's a problem
			if tt.wantErr {
				t.Errorf("Expected error but got none")
				return
			}

			// Step 3: Create watch manager
			manager := watch.NewWatchManager()
			if manager == nil {
				t.Errorf("NewWatchManager() returned nil")
				return
			}

			// Step 4: Start watching (this would normally run indefinitely)
			// We'll just test that it starts without error
			err = manager.StartWatching(config)
			if err != nil {
				t.Errorf("StartWatching() unexpected error: %v", err)
				return
			}

			// Step 5: Verify the manager status
			status := manager.GetStatus()
			if !status.IsRunning {
				t.Errorf("Expected manager to be running")
			}
			if len(status.WatchedPaths) != len(config.Paths) {
				t.Errorf("Expected %d watched paths, got %d", len(config.Paths), len(status.WatchedPaths))
			}

			// Step 6: Stop watching to clean up
			err = manager.StopWatching()
			if err != nil {
				t.Errorf("StopWatching() unexpected error: %v", err)
			}

			// Verify it stopped
			status = manager.GetStatus()
			if status.IsRunning {
				t.Errorf("Expected manager to be stopped")
			}
		})
	}
}

func TestWatchModeArgumentValidation_Security(t *testing.T) {
	tests := []struct {
		name    string
		flags   WatchFlags
		wantErr bool
	}{
		{
			name: "directory traversal attempt",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"../../../etc/passwd"},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			wantErr: true,
		},
		{
			name: "absolute path outside working directory",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"/etc/passwd"},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			wantErr: true,
		},
		{
			name: "path with null bytes",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test\x00.json"},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			wantErr: true,
		},
		{
			name: "extremely long path",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{string(make([]byte, 5000))},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := createWatchConfig(tt.flags)
			if err != nil {
				if tt.wantErr {
					return // Expected error during config creation
				}
				t.Errorf("createWatchConfig() unexpected error: %v", err)
				return
			}

			err = validateWatchConfig(config)
			if tt.wantErr {
				if err == nil {
					t.Errorf("validateWatchConfig() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("validateWatchConfig() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestWatchModeErrorReporting(t *testing.T) {
	tests := []struct {
		name          string
		flags         WatchFlags
		expectedError string
	}{
		{
			name: "conflicting watch flags",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				WatchDir:      "./data",
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			expectedError: "cannot specify both --watch and --watch-dir",
		},
		{
			name: "watch without paths",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{},
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			expectedError: "--watch flag requires at least one file path",
		},
		{
			name: "neither watch nor watch-dir specified",
			flags: WatchFlags{
				DebounceDelay: 100 * time.Millisecond,
				MaxConcurrent: 2,
			},
			expectedError: "neither --watch nor --watch-dir specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// First validate the flags
			if err := validateWatchFlags(tt.flags); err != nil {
				if err.Error() != tt.expectedError {
					t.Errorf("validateWatchFlags() error = %v, want %v", err.Error(), tt.expectedError)
				}
				return
			}

			// Then try to create config
			_, err := createWatchConfig(tt.flags)
			if err == nil {
				t.Errorf("createWatchConfig() expected error, got nil")
				return
			}

			if err.Error() != tt.expectedError {
				t.Errorf("createWatchConfig() error = %v, want %v", err.Error(), tt.expectedError)
			}
		})
	}
}