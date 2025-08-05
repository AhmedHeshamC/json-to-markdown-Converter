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
}

// EventProcessor handles file system events, debouncing, and filtering
type EventProcessor interface {
	ProcessEvent(event FileEvent) error
	SetDebounceDelay(delay time.Duration)
	AddIgnorePattern(pattern string)
}

// FileWatcher provides low-level file system monitoring
type FileWatcher interface {
	Watch(path string) error
	Unwatch(path string) error
	Events() <-chan FileEvent
	Errors() <-chan error
	Close() error
}