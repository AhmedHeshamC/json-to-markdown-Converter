package watch

import (
	"time"
)

// WatchManager orchestrates the watching process and manages multiple watchers
type WatchManager interface {
	StartWatching(config WatchConfig) error
	StopWatching() error
	AddPath(path string) error
	RemovePath(path string) error
	GetStatus() WatchStatus
	SetupGracefulShutdown() *SignalHandler
	WaitForShutdown()
	GetShutdownStatistics() ShutdownStatistics
}

// EventProcessor handles file system events, debouncing, and filtering
type EventProcessor interface {
	ProcessEvent(event FileEvent) error
	SetDebounceDelay(delay time.Duration)
	AddIgnorePattern(pattern string)
	GetIgnorePatterns() []string
	ClearIgnorePatterns()
	SetEventCallback(callback func(FileEvent) error)
	Stop()
	
	// Pattern filtering methods
	SetPatterns(patterns []string) error
	GetPatterns() []string
	AddPattern(pattern string) error
	RemovePattern(pattern string)
	ClearPatterns()
}

// FileWatcher provides low-level file system monitoring
type FileWatcher interface {
	Watch(path string) error
	WatchRecursive(path string) error
	Unwatch(path string) error
	Events() <-chan FileEvent
	Errors() <-chan error
	Close() error
}