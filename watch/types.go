package watch

import (
	"time"

	"github.com/fsnotify/fsnotify"
)

// WatchConfig contains all configuration options for watch mode
type WatchConfig struct {
	Paths         []string      // Files or directories to watch
	OutputDir     string        // Output directory for converted files
	Recursive     bool          // Watch subdirectories recursively
	Pattern       string        // Glob pattern for file filtering
	DebounceDelay time.Duration // Delay before processing changes
	IgnorePatterns []string     // Patterns to ignore (temp files, etc.)
	Quiet         bool          // Suppress non-error output
	MaxConcurrent int           // Maximum concurrent conversions
}

// WatchStatus represents the current state of the watch system
type WatchStatus struct {
	IsRunning       bool
	WatchedPaths    []string
	ProcessedFiles  int
	ErrorCount      int
	StartTime       time.Time
	LastActivity    time.Time
	InProgressTasks int
}

// FileEvent represents a file system event
type FileEvent struct {
	Path      string
	Operation fsnotify.Op
	Timestamp time.Time
}

// ConversionTask represents a pending conversion operation
type ConversionTask struct {
	InputPath  string
	OutputPath string
	Priority   int
	CreatedAt  time.Time
	Retries    int
}