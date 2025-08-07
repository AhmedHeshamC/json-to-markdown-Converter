package watch

import (
	"errors"
	"time"
)

// WatchManagerImpl implements the WatchManager interface
type WatchManagerImpl struct {
	status        WatchStatus
	config        WatchConfig
	signalHandler *SignalHandler
}

// NewWatchManager creates a new WatchManager instance
func NewWatchManager() WatchManager {
	return &WatchManagerImpl{
		status: WatchStatus{
			IsRunning:      false,
			WatchedPaths:   []string{},
			ProcessedFiles: 0,
			ErrorCount:     0,
		},
	}
}

// StartWatching begins monitoring files according to the provided configuration
func (w *WatchManagerImpl) StartWatching(config WatchConfig) error {
	if err := ValidateConfig(config); err != nil {
		return err
	}
	
	w.config = ApplyDefaults(config)
	w.status.IsRunning = true
	w.status.StartTime = time.Now()
	w.status.WatchedPaths = make([]string, len(config.Paths))
	copy(w.status.WatchedPaths, config.Paths)
	
	return nil
}

// StopWatching stops all monitoring activities
func (w *WatchManagerImpl) StopWatching() error {
	if !w.status.IsRunning {
		return errors.New("watch manager is not running")
	}
	
	w.status.IsRunning = false
	return nil
}

// AddPath adds a new path to the watch list
func (w *WatchManagerImpl) AddPath(path string) error {
	if !w.status.IsRunning {
		return errors.New("watch manager is not running")
	}
	
	// Validate and sanitize the path for security
	sanitizedPath, err := SanitizePath(path)
	if err != nil {
		return err
	}
	
	// Check for duplicates
	for _, existingPath := range w.status.WatchedPaths {
		if existingPath == sanitizedPath {
			return errors.New("path already being watched")
		}
	}
	
	// Add the path to the watched paths list
	w.status.WatchedPaths = append(w.status.WatchedPaths, sanitizedPath)
	
	return nil
}

// RemovePath removes a path from the watch list
func (w *WatchManagerImpl) RemovePath(path string) error {
	if !w.status.IsRunning {
		return errors.New("watch manager is not running")
	}
	
	// Validate the path for security (even for removal)
	sanitizedPath, err := SanitizePath(path)
	if err != nil {
		return err
	}
	
	// Don't allow removing the last path
	if len(w.status.WatchedPaths) <= 1 {
		return errors.New("cannot remove last watched path")
	}
	
	// Find and remove the path
	for i, existingPath := range w.status.WatchedPaths {
		if existingPath == sanitizedPath {
			// Remove the path by slicing
			w.status.WatchedPaths = append(w.status.WatchedPaths[:i], w.status.WatchedPaths[i+1:]...)
			return nil
		}
	}
	
	return errors.New("path not found in watched paths")
}

// GetStatus returns the current status of the watch manager
func (w *WatchManagerImpl) GetStatus() WatchStatus {
	return w.status
}

// SetupGracefulShutdown initializes signal handling for graceful shutdown
func (w *WatchManagerImpl) SetupGracefulShutdown() *SignalHandler {
	w.signalHandler = NewSignalHandler()
	
	// Register shutdown callback to stop watching
	w.signalHandler.RegisterShutdownCallback(func() error {
		return w.StopWatching()
	})
	
	// Set initial statistics
	stats := ShutdownStatistics{
		StartTime:    w.status.StartTime,
		WatchedPaths: make([]string, len(w.status.WatchedPaths)),
	}
	copy(stats.WatchedPaths, w.status.WatchedPaths)
	w.signalHandler.SetStatistics(stats)
	
	return w.signalHandler
}

// WaitForShutdown blocks until graceful shutdown is complete
func (w *WatchManagerImpl) WaitForShutdown() {
	if w.signalHandler != nil {
		w.signalHandler.WaitForShutdown()
		w.signalHandler.DisplayShutdownSummary()
	}
}

// GetShutdownStatistics returns current statistics for shutdown summary
func (w *WatchManagerImpl) GetShutdownStatistics() ShutdownStatistics {
	stats := ShutdownStatistics{
		ProcessedFiles: w.status.ProcessedFiles,
		ErrorCount:     w.status.ErrorCount,
		StartTime:      w.status.StartTime,
		WatchedPaths:   make([]string, len(w.status.WatchedPaths)),
	}
	copy(stats.WatchedPaths, w.status.WatchedPaths)
	
	if w.signalHandler != nil {
		// Get the latest statistics from signal handler (includes shutdown time)
		handlerStats := w.signalHandler.GetStatistics()
		
		// Merge current stats with handler stats
		stats.ShutdownTime = handlerStats.ShutdownTime
		stats.TotalRuntime = handlerStats.TotalRuntime
		
		// Update the signal handler with merged statistics
		w.signalHandler.SetStatistics(stats)
		return stats
	}
	
	return stats
}