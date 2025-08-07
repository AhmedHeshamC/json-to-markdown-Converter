package watch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// FileWatcherImpl implements the FileWatcher interface using fsnotify
type FileWatcherImpl struct {
	watcher      *fsnotify.Watcher
	events       chan FileEvent
	errors       chan error
	watchedPaths map[string]bool
	recursivePaths map[string]bool // Tracks which paths should be watched recursively
	mu           sync.RWMutex
	closed       bool
	done         chan struct{}
}

// NewFileWatcher creates a new FileWatcher instance
func NewFileWatcher() (FileWatcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}

	fw := &FileWatcherImpl{
		watcher:        fsWatcher,
		events:         make(chan FileEvent, 100), // Buffered channel to prevent blocking
		errors:         make(chan error, 10),
		watchedPaths:   make(map[string]bool),
		recursivePaths: make(map[string]bool),
		done:           make(chan struct{}),
	}

	// Start event processing goroutine
	go fw.processEvents()

	return fw, nil
}

// Watch adds a file or directory to the watch list
func (fw *FileWatcherImpl) Watch(path string) error {
	return fw.watchPath(path, false)
}

// WatchRecursive adds a directory to the watch list with recursive monitoring
func (fw *FileWatcherImpl) WatchRecursive(path string) error {
	return fw.watchPath(path, true)
}

// watchPath is the internal implementation for both Watch and WatchRecursive
func (fw *FileWatcherImpl) watchPath(path string, recursive bool) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.closed {
		return fmt.Errorf("watcher is closed")
	}

	// Security: Clean and validate the path
	cleanPath, err := fw.validatePath(path)
	if err != nil {
		return fmt.Errorf("invalid path %s: %w", path, err)
	}

	// Check if already watching
	if fw.watchedPaths[cleanPath] {
		// Update recursive flag if needed
		if recursive {
			fw.recursivePaths[cleanPath] = true
		}
		return nil // Already watching
	}

	// Check if path exists and get its info
	info, err := os.Stat(cleanPath)
	if err != nil {
		return fmt.Errorf("failed to stat path %s: %w", cleanPath, err)
	}

	// Add to fsnotify watcher
	err = fw.watcher.Add(cleanPath)
	if err != nil {
		return fmt.Errorf("failed to watch path %s: %w", cleanPath, err)
	}

	fw.watchedPaths[cleanPath] = true
	
	// If recursive and it's a directory, watch all subdirectories
	if recursive && info.IsDir() {
		fw.recursivePaths[cleanPath] = true
		err = fw.addRecursiveWatchers(cleanPath)
		if err != nil {
			// Clean up on failure
			fw.watcher.Remove(cleanPath)
			delete(fw.watchedPaths, cleanPath)
			delete(fw.recursivePaths, cleanPath)
			return fmt.Errorf("failed to add recursive watchers for %s: %w", cleanPath, err)
		}
	}

	return nil
}

// Unwatch removes a file or directory from the watch list
func (fw *FileWatcherImpl) Unwatch(path string) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.closed {
		return fmt.Errorf("watcher is closed")
	}

	cleanPath, err := fw.validatePath(path)
	if err != nil {
		return fmt.Errorf("invalid path %s: %w", path, err)
	}

	// Check if we're watching this path
	if !fw.watchedPaths[cleanPath] {
		return nil // Not watching
	}

	// If this was a recursive path, remove all subdirectories too
	if fw.recursivePaths[cleanPath] {
		err = fw.removeRecursiveWatchers(cleanPath)
		if err != nil {
			return fmt.Errorf("failed to remove recursive watchers for %s: %w", cleanPath, err)
		}
	}

	// Remove from fsnotify watcher
	err = fw.watcher.Remove(cleanPath)
	if err != nil {
		return fmt.Errorf("failed to unwatch path %s: %w", cleanPath, err)
	}

	delete(fw.watchedPaths, cleanPath)
	delete(fw.recursivePaths, cleanPath)
	return nil
}

// Events returns the channel for receiving file events
func (fw *FileWatcherImpl) Events() <-chan FileEvent {
	return fw.events
}

// Errors returns the channel for receiving errors
func (fw *FileWatcherImpl) Errors() <-chan error {
	return fw.errors
}

// Close stops the file watcher and releases resources
func (fw *FileWatcherImpl) Close() error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.closed {
		return nil
	}

	fw.closed = true
	close(fw.done)

	// Close the fsnotify watcher
	err := fw.watcher.Close()

	// Close channels
	close(fw.events)
	close(fw.errors)

	return err
}

// processEvents handles events from fsnotify and converts them to FileEvent
func (fw *FileWatcherImpl) processEvents() {
	for {
		select {
		case event, ok := <-fw.watcher.Events:
			if !ok {
				return
			}
			fw.handleFsnotifyEvent(event)

		case err, ok := <-fw.watcher.Errors:
			if !ok {
				return
			}
			fw.handleError(err)

		case <-fw.done:
			return
		}
	}
}

// handleFsnotifyEvent converts fsnotify events to FileEvent and sends them
func (fw *FileWatcherImpl) handleFsnotifyEvent(event fsnotify.Event) {
	fw.mu.RLock()
	closed := fw.closed
	fw.mu.RUnlock()

	if closed {
		return
	}

	// Handle directory creation for recursive watching
	if event.Op&fsnotify.Create != 0 {
		fw.handleDirectoryCreation(event.Name)
	}

	// Handle directory removal for recursive watching
	if event.Op&fsnotify.Remove != 0 {
		fw.handleDirectoryRemoval(event.Name)
	}

	fileEvent := FileEvent{
		Path:      event.Name,
		Operation: event.Op,
		Timestamp: time.Now(),
	}

	select {
	case fw.events <- fileEvent:
		// Event sent successfully
	case <-fw.done:
		// Watcher is closing
		return
	default:
		// Channel is full, log error but don't block
		fw.handleError(fmt.Errorf("event channel full, dropping event for %s", event.Name))
	}
}

// handleError sends errors to the error channel
func (fw *FileWatcherImpl) handleError(err error) {
	fw.mu.RLock()
	closed := fw.closed
	fw.mu.RUnlock()

	if closed {
		return
	}

	select {
	case fw.errors <- err:
		// Error sent successfully
	case <-fw.done:
		// Watcher is closing
		return
	default:
		// Error channel is full, can't do much here
	}
}

// validatePath performs security validation on file paths
func (fw *FileWatcherImpl) validatePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	// Clean the path to resolve . and .. elements
	cleanPath := filepath.Clean(path)

	// Security check: prevent path traversal attacks
	if strings.Contains(cleanPath, "..") {
		return "", fmt.Errorf("path traversal not allowed")
	}

	// Convert to absolute path for consistency
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Additional security checks for sensitive system paths
	absPathLower := strings.ToLower(absPath)
	restrictedPaths := []string{
		"/etc/passwd", "/etc/shadow", "/etc/hosts",
		"/windows/system32", "/system32",
		"c:\\windows\\system32", "c:\\system32",
	}

	for _, restricted := range restrictedPaths {
		if strings.Contains(absPathLower, restricted) {
			return "", fmt.Errorf("access to system path not allowed: %s", absPath)
		}
	}

	return absPath, nil
}

// addRecursiveWatchers adds watchers for all subdirectories of the given path
func (fw *FileWatcherImpl) addRecursiveWatchers(rootPath string) error {
	return filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Log the error but continue walking
			fw.handleError(fmt.Errorf("error walking path %s: %w", path, err))
			return nil
		}

		// Skip the root path as it's already being watched
		if path == rootPath {
			return nil
		}

		// Only watch directories
		if !info.IsDir() {
			return nil
		}

		// Security: Validate the path before watching
		cleanPath, err := fw.validatePath(path)
		if err != nil {
			fw.handleError(fmt.Errorf("invalid subdirectory path %s: %w", path, err))
			return nil
		}

		// Check if already watching this path
		if fw.watchedPaths[cleanPath] {
			return nil
		}

		// Add to fsnotify watcher
		err = fw.watcher.Add(cleanPath)
		if err != nil {
			fw.handleError(fmt.Errorf("failed to watch subdirectory %s: %w", cleanPath, err))
			return nil
		}

		fw.watchedPaths[cleanPath] = true
		return nil
	})
}

// handleDirectoryCreation handles new directory creation for recursive watching
func (fw *FileWatcherImpl) handleDirectoryCreation(path string) {
	// Check if this is a directory
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return // Not a directory or doesn't exist
	}

	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.closed {
		return
	}

	// Check if any parent directory is being watched recursively
	parentPath := fw.findRecursiveParent(path)
	if parentPath == "" {
		return // No recursive parent found
	}

	// Security: Validate the new directory path
	cleanPath, err := fw.validatePath(path)
	if err != nil {
		fw.handleError(fmt.Errorf("invalid new directory path %s: %w", path, err))
		return
	}

	// Check if already watching
	if fw.watchedPaths[cleanPath] {
		return
	}

	// Add to fsnotify watcher
	err = fw.watcher.Add(cleanPath)
	if err != nil {
		fw.handleError(fmt.Errorf("failed to watch new directory %s: %w", cleanPath, err))
		return
	}

	fw.watchedPaths[cleanPath] = true
}

// handleDirectoryRemoval handles directory removal for recursive watching
func (fw *FileWatcherImpl) handleDirectoryRemoval(path string) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.closed {
		return
	}

	// Clean the path for consistent lookup
	cleanPath, err := fw.validatePath(path)
	if err != nil {
		return // Invalid path, nothing to clean up
	}

	// Remove from watched paths if it exists
	if fw.watchedPaths[cleanPath] {
		delete(fw.watchedPaths, cleanPath)
		delete(fw.recursivePaths, cleanPath)
	}

	// Also remove any subdirectories that were being watched
	for watchedPath := range fw.watchedPaths {
		if strings.HasPrefix(watchedPath, cleanPath+string(filepath.Separator)) {
			delete(fw.watchedPaths, watchedPath)
			delete(fw.recursivePaths, watchedPath)
		}
	}
}

// findRecursiveParent finds if any parent directory of the given path is being watched recursively
func (fw *FileWatcherImpl) findRecursiveParent(path string) string {
	cleanPath, err := fw.validatePath(path)
	if err != nil {
		return ""
	}

	// Check each parent directory
	currentPath := cleanPath
	for {
		parentPath := filepath.Dir(currentPath)
		if parentPath == currentPath {
			break // Reached root
		}

		if fw.recursivePaths[parentPath] {
			return parentPath
		}

		currentPath = parentPath
	}

	return ""
}

// removeRecursiveWatchers removes all subdirectory watchers for the given root path
func (fw *FileWatcherImpl) removeRecursiveWatchers(rootPath string) error {
	var errors []string

	// Find all watched paths that are subdirectories of rootPath
	for watchedPath := range fw.watchedPaths {
		if strings.HasPrefix(watchedPath, rootPath+string(filepath.Separator)) {
			err := fw.watcher.Remove(watchedPath)
			if err != nil {
				errors = append(errors, fmt.Sprintf("failed to remove watcher for %s: %v", watchedPath, err))
			}
			delete(fw.watchedPaths, watchedPath)
			delete(fw.recursivePaths, watchedPath)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors removing recursive watchers: %s", strings.Join(errors, "; "))
	}

	return nil
}