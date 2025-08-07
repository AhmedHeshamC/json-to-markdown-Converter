package main

import (
	"os"
	"testing"
	"time"

	"json-to-markdown-converter/watch"
)

func TestParseWatchFlags_ValidFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected WatchFlags
	}{
		{
			name: "watch with single file",
			args: []string{"--watch", "test.json"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "watch with multiple files",
			args: []string{"--watch", "file1.json", "file2.json"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"file1.json", "file2.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "watch directory",
			args: []string{"--watch-dir", "./data"},
			expected: WatchFlags{
				WatchDir:      "./data",
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "watch directory with recursive",
			args: []string{"--watch-dir", "./data", "--recursive"},
			expected: WatchFlags{
				WatchDir:      "./data",
				Recursive:     true,
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "watch with all options",
			args: []string{"--watch", "test.json", "--output-dir", "./output", "--pattern", "*.json", "--quiet", "--debounce", "1s"},
			expected: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				OutputDir:     "./output",
				Pattern:       "*.json",
				Quiet:         true,
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 4,
			},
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
			if err != nil {
				t.Errorf("parseWatchFlags() returned error: %v", err)
				return
			}

			// Compare flags
			if flags.Watch != tt.expected.Watch {
				t.Errorf("Watch: expected %v, got %v", tt.expected.Watch, flags.Watch)
			}
			if flags.WatchDir != tt.expected.WatchDir {
				t.Errorf("WatchDir: expected %v, got %v", tt.expected.WatchDir, flags.WatchDir)
			}
			if len(flags.WatchPaths) != len(tt.expected.WatchPaths) {
				t.Errorf("WatchPaths length: expected %d, got %d", len(tt.expected.WatchPaths), len(flags.WatchPaths))
			} else {
				for i, path := range tt.expected.WatchPaths {
					if flags.WatchPaths[i] != path {
						t.Errorf("WatchPaths[%d]: expected %v, got %v", i, path, flags.WatchPaths[i])
					}
				}
			}
			if flags.Recursive != tt.expected.Recursive {
				t.Errorf("Recursive: expected %v, got %v", tt.expected.Recursive, flags.Recursive)
			}
			if flags.OutputDir != tt.expected.OutputDir {
				t.Errorf("OutputDir: expected %v, got %v", tt.expected.OutputDir, flags.OutputDir)
			}
			if flags.Pattern != tt.expected.Pattern {
				t.Errorf("Pattern: expected %v, got %v", tt.expected.Pattern, flags.Pattern)
			}
			if flags.Quiet != tt.expected.Quiet {
				t.Errorf("Quiet: expected %v, got %v", tt.expected.Quiet, flags.Quiet)
			}
			if flags.DebounceDelay != tt.expected.DebounceDelay {
				t.Errorf("DebounceDelay: expected %v, got %v", tt.expected.DebounceDelay, flags.DebounceDelay)
			}
			if flags.MaxConcurrent != tt.expected.MaxConcurrent {
				t.Errorf("MaxConcurrent: expected %v, got %v", tt.expected.MaxConcurrent, flags.MaxConcurrent)
			}
		})
	}
}

func TestParseWatchFlags_InvalidFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "watch-dir without argument",
			args: []string{"--watch-dir"},
		},
		{
			name: "output-dir without argument",
			args: []string{"--output-dir"},
		},
		{
			name: "pattern without argument",
			args: []string{"--pattern"},
		},
		{
			name: "debounce without argument",
			args: []string{"--debounce"},
		},
		{
			name: "invalid debounce duration",
			args: []string{"--debounce", "invalid"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original args
			originalArgs := os.Args
			defer func() { os.Args = originalArgs }()

			// Set test args
			os.Args = append([]string{"test"}, tt.args...)

			_, err := parseWatchFlags()
			if err == nil {
				t.Errorf("parseWatchFlags() should have returned error for invalid args: %v", tt.args)
			}
		})
	}
}

func TestValidateWatchFlags_ValidFlags(t *testing.T) {
	tests := []struct {
		name  string
		flags WatchFlags
	}{
		{
			name: "valid watch flags",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "valid watch-dir flags",
			flags: WatchFlags{
				WatchDir:      "./data",
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchFlags(tt.flags)
			if err != nil {
				t.Errorf("validateWatchFlags() returned error for valid flags: %v", err)
			}
		})
	}
}

func TestValidateWatchFlags_InvalidFlags(t *testing.T) {
	tests := []struct {
		name  string
		flags WatchFlags
	}{
		{
			name: "both watch and watch-dir specified",
			flags: WatchFlags{
				Watch:    true,
				WatchDir: "./data",
			},
		},
		{
			name: "watch without paths",
			flags: WatchFlags{
				Watch: true,
			},
		},
		{
			name: "negative debounce delay",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				DebounceDelay: -1 * time.Second,
			},
		},
		{
			name: "negative max concurrent",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"test.json"},
				MaxConcurrent: -1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchFlags(tt.flags)
			if err == nil {
				t.Errorf("validateWatchFlags() should have returned error for invalid flags: %+v", tt.flags)
			}
		})
	}
}

func TestValidateWatchFlags_SecurityValidation(t *testing.T) {
	tests := []struct {
		name  string
		flags WatchFlags
	}{
		{
			name: "directory traversal in watch path",
			flags: WatchFlags{
				Watch:      true,
				WatchPaths: []string{"../../../etc/passwd"},
			},
		},
		{
			name: "directory traversal in watch dir",
			flags: WatchFlags{
				WatchDir: "../../../etc",
			},
		},
		{
			name: "directory traversal in output dir",
			flags: WatchFlags{
				Watch:     true,
				WatchPaths: []string{"test.json"},
				OutputDir: "../../../tmp",
			},
		},
		{
			name: "pattern too long",
			flags: WatchFlags{
				Watch:      true,
				WatchPaths: []string{"test.json"},
				Pattern:    string(make([]byte, 5000)), // Very long pattern
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchFlags(tt.flags)
			if err == nil {
				t.Errorf("validateWatchFlags() should have returned error for security violation: %+v", tt.flags)
			}
		})
	}
}

func TestCreateWatchConfig_ValidFlags(t *testing.T) {
	tests := []struct {
		name     string
		flags    WatchFlags
		expected watch.WatchConfig
	}{
		{
			name: "watch with files",
			flags: WatchFlags{
				Watch:         true,
				WatchPaths:    []string{"file1.json", "file2.json"},
				OutputDir:     "./output",
				Pattern:       "*.json",
				Quiet:         true,
				DebounceDelay: 1 * time.Second,
				MaxConcurrent: 8,
			},
			expected: watch.WatchConfig{
				Paths:         []string{"file1.json", "file2.json"},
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
		},
		{
			name: "watch directory",
			flags: WatchFlags{
				WatchDir:      "./data",
				Recursive:     true,
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
			expected: watch.WatchConfig{
				Paths:         []string{"./data"},
				Recursive:     true,
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
				IgnorePatterns: []string{
					"*.tmp", "*.swp", "*.swo", "*~", ".#*", "#*#",
					".DS_Store", "Thumbs.db", "*.log", "*.lock", "*.pid",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := createWatchConfig(tt.flags)
			if err != nil {
				t.Errorf("createWatchConfig() returned error: %v", err)
				return
			}

			// Compare configuration
			if len(config.Paths) != len(tt.expected.Paths) {
				t.Errorf("Paths length: expected %d, got %d", len(tt.expected.Paths), len(config.Paths))
			} else {
				for i, path := range tt.expected.Paths {
					if config.Paths[i] != path {
						t.Errorf("Paths[%d]: expected %v, got %v", i, path, config.Paths[i])
					}
				}
			}

			if config.Recursive != tt.expected.Recursive {
				t.Errorf("Recursive: expected %v, got %v", tt.expected.Recursive, config.Recursive)
			}
			if config.OutputDir != tt.expected.OutputDir {
				t.Errorf("OutputDir: expected %v, got %v", tt.expected.OutputDir, config.OutputDir)
			}
			if config.Pattern != tt.expected.Pattern {
				t.Errorf("Pattern: expected %v, got %v", tt.expected.Pattern, config.Pattern)
			}
			if config.Quiet != tt.expected.Quiet {
				t.Errorf("Quiet: expected %v, got %v", tt.expected.Quiet, config.Quiet)
			}
			if config.DebounceDelay != tt.expected.DebounceDelay {
				t.Errorf("DebounceDelay: expected %v, got %v", tt.expected.DebounceDelay, config.DebounceDelay)
			}
			if config.MaxConcurrent != tt.expected.MaxConcurrent {
				t.Errorf("MaxConcurrent: expected %v, got %v", tt.expected.MaxConcurrent, config.MaxConcurrent)
			}

			// Check ignore patterns
			if len(config.IgnorePatterns) != len(tt.expected.IgnorePatterns) {
				t.Errorf("IgnorePatterns length: expected %d, got %d", len(tt.expected.IgnorePatterns), len(config.IgnorePatterns))
			}
		})
	}
}

func TestCreateWatchConfig_InvalidFlags(t *testing.T) {
	tests := []struct {
		name  string
		flags WatchFlags
	}{
		{
			name: "no watch mode specified",
			flags: WatchFlags{
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "watch without paths",
			flags: WatchFlags{
				Watch: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := createWatchConfig(tt.flags)
			if err == nil {
				t.Errorf("createWatchConfig() should have returned error for invalid flags: %+v", tt.flags)
			}
		})
	}
}

func TestValidateWatchConfig_ValidConfig(t *testing.T) {
	// Create temporary test file in current directory
	tmpFile, err := os.CreateTemp(".", "test*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	config := watch.WatchConfig{
		Paths:         []string{tmpFile.Name()},
		DebounceDelay: 500 * time.Millisecond,
		MaxConcurrent: 4,
	}

	err = validateWatchConfig(config)
	if err != nil {
		t.Errorf("validateWatchConfig() returned error for valid config: %v", err)
	}
}

func TestValidateWatchConfig_InvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config watch.WatchConfig
	}{
		{
			name: "no paths",
			config: watch.WatchConfig{
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "empty path",
			config: watch.WatchConfig{
				Paths:         []string{""},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "non-existent path",
			config: watch.WatchConfig{
				Paths:         []string{"/non/existent/path.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "negative debounce delay",
			config: watch.WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: -1 * time.Second,
				MaxConcurrent: 4,
			},
		},
		{
			name: "zero max concurrent",
			config: watch.WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 0,
			},
		},
		{
			name: "negative max concurrent",
			config: watch.WatchConfig{
				Paths:         []string{"test.json"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: -1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchConfig(tt.config)
			if err == nil {
				t.Errorf("validateWatchConfig() should have returned error for invalid config: %+v", tt.config)
			}
		})
	}
}

func TestValidateWatchConfig_SecurityValidation(t *testing.T) {
	tests := []struct {
		name   string
		config watch.WatchConfig
	}{
		{
			name: "directory traversal in path",
			config: watch.WatchConfig{
				Paths:         []string{"../../../etc/passwd"},
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "directory traversal in output dir",
			config: watch.WatchConfig{
				Paths:         []string{"test.json"},
				OutputDir:     "../../../tmp",
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
		{
			name: "directory traversal in pattern",
			config: watch.WatchConfig{
				Paths:         []string{"test.json"},
				Pattern:       "../../../*",
				DebounceDelay: 500 * time.Millisecond,
				MaxConcurrent: 4,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWatchConfig(tt.config)
			if err == nil {
				t.Errorf("validateWatchConfig() should have returned error for security violation: %+v", tt.config)
			}
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		item     string
		expected bool
	}{
		{
			name:     "item exists",
			slice:    []string{"a", "b", "c"},
			item:     "b",
			expected: true,
		},
		{
			name:     "item does not exist",
			slice:    []string{"a", "b", "c"},
			item:     "d",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			item:     "a",
			expected: false,
		},
		{
			name:     "empty item",
			slice:    []string{"a", "", "c"},
			item:     "",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.slice, tt.item)
			if result != tt.expected {
				t.Errorf("contains(%v, %q) = %v, expected %v", tt.slice, tt.item, result, tt.expected)
			}
		})
	}
}

func TestIsWatchFlag(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		expected bool
	}{
		{
			name:     "watch flag",
			arg:      "--watch",
			expected: true,
		},
		{
			name:     "watch-dir flag",
			arg:      "--watch-dir",
			expected: true,
		},
		{
			name:     "recursive flag",
			arg:      "--recursive",
			expected: true,
		},
		{
			name:     "output-dir flag",
			arg:      "--output-dir",
			expected: true,
		},
		{
			name:     "pattern flag",
			arg:      "--pattern",
			expected: true,
		},
		{
			name:     "quiet flag",
			arg:      "--quiet",
			expected: true,
		},
		{
			name:     "debounce flag",
			arg:      "--debounce",
			expected: true,
		},
		{
			name:     "help flag",
			arg:      "--help",
			expected: true,
		},
		{
			name:     "help flag short",
			arg:      "-h",
			expected: true,
		},
		{
			name:     "non-watch flag",
			arg:      "--output",
			expected: false,
		},
		{
			name:     "regular argument",
			arg:      "file.json",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isWatchFlag(tt.arg)
			if result != tt.expected {
				t.Errorf("isWatchFlag(%q) = %v, expected %v", tt.arg, result, tt.expected)
			}
		})
	}
}