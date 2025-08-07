package main

import (
	"os"
	"testing"
	"time"

	"json-to-markdown-converter/watch"
)

func TestParseWatchFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected WatchFlags
		wantErr  bool
	}{
		{
			name: "basic watch flag",
			args: []string{"--watch", "test.json"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: false,
		},
		{
			name: "watch-dir flag",
			args: []string{"--watch-dir", "./data"},
			expected: WatchFlags{
				WatchDir:      "./data",
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: false,
		},
		{
			name: "watch with multiple paths",
			args: []string{"--watch", "file1.json", "file2.json", "file3.json"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"file1.json", "file2.json", "file3.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: false,
		},
		{
			name: "watch with all options",
			args: []string{"--watch", "test.json", "--recursive", "--output-dir", "./output", "--pattern", "*.json", "--quiet", "--debounce", "1s"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				Recursive:     true,
				OutputDir:     "./output",
				Pattern:       "*.json",
				Quiet:         true,
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 4,
			},
			wantErr: false,
		},
		{
			name:    "conflicting flags",
			args:    []string{"--watch", "test.json", "--watch-dir", "./data"},
			wantErr: true,
		},
		{
			name:    "watch without paths",
			args:    []string{"--watch"},
			wantErr: true,
		},
		{
			name:    "invalid debounce duration",
			args:    []string{"--watch", "test.json", "--debounce", "invalid"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original args
			originalArgs := os.Args
			defer func() { os.Args = originalArgs }()

			// Set test args
			os.Args = append([]string{"test"}, tt.args...)

			flags, err := parseWatchFlags()

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseWatchFlags() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("parseWatchFlags() unexpected error: %v", err)
				return
			}

			// Compare flags
			if flags.Watch != tt.expected.Watch {
				t.Errorf("Watch = %v, want %v", flags.Watch, tt.expected.Watch)
			}
			if flags.WatchDir != tt.expected.WatchDir {
				t.Errorf("WatchDir = %v, want %v", flags.WatchDir, tt.expected.WatchDir)
			}
			if len(flags.WatchPaths) != len(tt.expected.WatchPaths) {
				t.Errorf("WatchPaths length = %v, want %v", len(flags.WatchPaths), len(tt.expected.WatchPaths))
			} else {
				for i, path := range flags.WatchPaths {
					if path != tt.expected.WatchPaths[i] {
						t.Errorf("WatchPaths[%d] = %v, want %v", i, path, tt.expected.WatchPaths[i])
					}
				}
			}
			if flags.Recursive != tt.expected.Recursive {
				t.Errorf("Recursive = %v, want %v", flags.Recursive, tt.expected.Recursive)
			}
			if flags.OutputDir != tt.expected.OutputDir {
				t.Errorf("OutputDir = %v, want %v", flags.OutputDir, tt.expected.OutputDir)
			}
			if flags.Pattern != tt.expected.Pattern {
				t.Errorf("Pattern = %v, want %v", flags.Pattern, tt.expected.Pattern)
			}
			if flags.Quiet != tt.expected.Quiet {
				t.Errorf("Quiet = %v, want %v", flags.Quiet, tt.expected.Quiet)
			}
			if flags.DebounceDelay != tt.expected.DebounceDelay {
				t.Errorf("DebounceDelay = %v, want %v", flags.DebounceDelay, tt.expected.DebounceDelay)
			}
			if flags.MaxConcurrent != tt.expected.MaxConcurrent {
				t.Errorf("MaxConcurrent = %v, want %v", flags.MaxConcurrent, tt.expected.MaxConcurrent)
			}
		})
	}
}

func TestCreateWatchConfig(t *testing.T) {
	tests := []struct {
		name     string
		flags    WatchFlags
		expected watch.WatchConfig
		wantErr  bool
	}{
		{
			name: "basic watch config from flags",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			expected: watch.WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
				IgnorePatterns: []string{
					"*.tmp", "*.swp", "*.swo", "*~", ".#*", "#*#",
					".DS_Store", "Thumbs.db", "*.log", "*.lock", "*.pid",
				},
			},
			wantErr: false,
		},
		{
			name: "watch-dir config",
			flags: WatchFlags{
				WatchDir:      "./data",
				Recursive:     true,
				OutputDir:     "./output",
				Pattern:       "*.json",
				Quiet:         true,
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 8,
			},
			expected: watch.WatchConfig{
				Paths:         []string{"./data"},
				Recursive:     true,
				OutputDir:     "./output",
				Pattern:       "*.json",
				Quiet:         true,
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 8,
				IgnorePatterns: []string{
					"*.tmp", "*.swp", "*.swo", "*~", ".#*", "#*#",
					".DS_Store", "Thumbs.db", "*.log", "*.lock", "*.pid",
				},
			},
			wantErr: false,
		},
		{
			name: "no watch flags specified",
			flags: WatchFlags{
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
		{
			name: "watch with empty paths",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := createWatchConfig(tt.flags)

			if tt.wantErr {
				if err == nil {
					t.Errorf("createWatchConfig() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("createWatchConfig() unexpected error: %v", err)
				return
			}

			// Compare config fields
			if len(config.Paths) != len(tt.expected.Paths) {
				t.Errorf("Paths length = %v, want %v", len(config.Paths), len(tt.expected.Paths))
			} else {
				for i, path := range config.Paths {
					if path != tt.expected.Paths[i] {
						t.Errorf("Paths[%d] = %v, want %v", i, path, tt.expected.Paths[i])
					}
				}
			}
			if config.Recursive != tt.expected.Recursive {
				t.Errorf("Recursive = %v, want %v", config.Recursive, tt.expected.Recursive)
			}
			if config.OutputDir != tt.expected.OutputDir {
				t.Errorf("OutputDir = %v, want %v", config.OutputDir, tt.expected.OutputDir)
			}
			if config.Pattern != tt.expected.Pattern {
				t.Errorf("Pattern = %v, want %v", config.Pattern, tt.expected.Pattern)
			}
			if config.Quiet != tt.expected.Quiet {
				t.Errorf("Quiet = %v, want %v", config.Quiet, tt.expected.Quiet)
			}
			if config.DebounceDelay != tt.expected.DebounceDelay {
				t.Errorf("DebounceDelay = %v, want %v", config.DebounceDelay, tt.expected.DebounceDelay)
			}
			if config.MaxConcurrent != tt.expected.MaxConcurrent {
				t.Errorf("MaxConcurrent = %v, want %v", config.MaxConcurrent, tt.expected.MaxConcurrent)
			}
		})
	}
}

func TestValidateWatchConfig(t *testing.T) {
	// Create a temporary file for testing in the current directory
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

	tests := []struct {
		name    string
		config  watch.WatchConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: watch.WatchConfig{
				Paths:         []string{"test_data/test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: false,
		},
		{
			name: "empty paths",
			config: watch.WatchConfig{
				Paths:         []string{},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
		{
			name: "empty path in list",
			config: watch.WatchConfig{
				Paths:         []string{""},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
		{
			name: "non-existent path",
			config: watch.WatchConfig{
				Paths:         []string{"/non/existent/path.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
		{
			name: "negative debounce delay",
			config: watch.WatchConfig{
				Paths:         []string{"test_data/test.json"},
				DebounceDelay: -1 * time.Millisecond,
				MaxConcurrent: 4,
			},
			wantErr: true,
		},
		{
			name: "zero max concurrent",
			config: watch.WatchConfig{
				Paths:         []string{"test_data/test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 0,
			},
			wantErr: true,
		},
		{
			name: "negative max concurrent",
			config: watch.WatchConfig{
				Paths:         []string{"test_data/test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchConfig(tt.config)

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