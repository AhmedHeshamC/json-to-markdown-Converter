package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"json-to-markdown-converter/converter"
)

// WatchManagerImpl implements the WatchManager interface
type WatchManagerImpl struct {
	status        WatchStatus
	config        WatchConfig
	signalHandler *SignalHandler

	// Core components for file watching and processing
	fileWatcher    FileWatcher
	eventProcessor EventProcessor
	converter      *WatchModeConverter

	// Concurrency control
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Thread-safe status updates
	statusMutex sync.RWMutex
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
	// Security-first validation
	if err := ValidateConfig(config); err != nil {
		return NewConfigurationError("invalid watch configuration", err)
	}

	// Prevent multiple starts
	w.statusMutex.Lock()
	if w.status.IsRunning {
		w.statusMutex.Unlock()
		return NewWatchSystemError("start", "watch manager is already running", nil)
	}
	w.statusMutex.Unlock()

	// Apply defaults and store configuration
	w.config = ApplyDefaults(config)

	// Initialize context for graceful shutdown
	w.ctx, w.cancel = context.WithCancel(context.Background())

	// Initialize core components
	if err := w.initializeComponents(); err != nil {
		w.cancel()
		return fmt.Errorf("failed to initialize components: %w", err)
	}

	// Update status
	w.statusMutex.Lock()
	w.status.IsRunning = true
	w.status.StartTime = time.Now()
	w.status.WatchedPaths = make([]string, len(config.Paths))
	copy(w.status.WatchedPaths, config.Paths)
	w.statusMutex.Unlock()

	// Start watching files
	if err := w.startFileWatching(); err != nil {
		w.stopComponents()
		w.cancel()
		return fmt.Errorf("failed to start file watching: %w", err)
	}

	// Start event processing
	w.startEventProcessing()

	if !w.config.Quiet {
		fmt.Printf("Watch manager started successfully\n")
		fmt.Printf("Monitoring %d paths with %s debounce delay\n",
			len(w.config.Paths), w.config.DebounceDelay)
	}

	return nil
}

// StopWatching stops all monitoring activities
func (w *WatchManagerImpl) StopWatching() error {
	w.statusMutex.Lock()
	if !w.status.IsRunning {
		w.statusMutex.Unlock()
		return errors.New("watch manager is not running")
	}

	w.status.IsRunning = false
	w.statusMutex.Unlock()

	// Cancel context to signal shutdown
	if w.cancel != nil {
		w.cancel()
	}

	// Stop components
	w.stopComponents()

	// Wait for all goroutines to finish
	w.wg.Wait()

	if !w.config.Quiet {
		fmt.Printf("Watch manager stopped successfully\n")
	}

	return nil
}

// initializeComponents initializes all required components with security-first approach
func (w *WatchManagerImpl) initializeComponents() error {
	var err error

	// Initialize file watcher
	w.fileWatcher, err = NewFileWatcher()
	if err != nil {
		return NewWatchSystemError("initialize", "failed to create file watcher", err)
	}

	// Initialize event processor with configuration
	w.eventProcessor = NewEventProcessorWithConfig(w.config)
	w.eventProcessor.SetDebounceDelay(w.config.DebounceDelay)

	// Set up event callback for processing
	w.eventProcessor.SetEventCallback(w.handleFileEvent)

	// Initialize converter with retry logic
	baseConverter := converter.NewJsonToMarkdownConverter()
	w.converter = NewWatchModeConverter(baseConverter, 3) // 3 retries for production reliability

	return nil
}

// startFileWatching starts monitoring all configured paths
func (w *WatchManagerImpl) startFileWatching() error {
	for _, path := range w.config.Paths {
		// Security validation for each path
		if err := ValidatePath(path); err != nil {
			return NewPermissionError("watch", path, "invalid path", err)
		}

		// Check if path exists
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return NewFileSystemError("watch", path, "path does not exist", err)
		}

		// Determine if we should watch recursively
		if w.config.Recursive {
			if err := w.fileWatcher.WatchRecursive(path); err != nil {
				return NewWatchSystemError("watch", fmt.Sprintf("failed to watch path recursively: %s", path), err)
			}
		} else {
			if err := w.fileWatcher.Watch(path); err != nil {
				return NewWatchSystemError("watch", fmt.Sprintf("failed to watch path: %s", path), err)
			}
		}
	}

	return nil
}

// startEventProcessing starts the event processing goroutines
func (w *WatchManagerImpl) startEventProcessing() {
	// Start file watcher event processing
	w.wg.Add(1)
	go w.processFileWatcherEvents()

	// Start error handling
	w.wg.Add(1)
	go w.processFileWatcherErrors()
}

// processFileWatcherEvents processes events from the file watcher
func (w *WatchManagerImpl) processFileWatcherEvents() {
	defer w.wg.Done()

	for {
		select {
		case <-w.ctx.Done():
			return
		case event, ok := <-w.fileWatcher.Events():
			if !ok {
				return
			}

			// Process event through event processor (handles debouncing and filtering)
			if err := w.eventProcessor.ProcessEvent(event); err != nil {
				w.incrementErrorCount()
				if !w.config.Quiet {
					fmt.Printf("Error processing event for %s: %v\n", event.Path, err)
				}
			}
		}
	}
}

// processFileWatcherErrors processes errors from the file watcher
func (w *WatchManagerImpl) processFileWatcherErrors() {
	defer w.wg.Done()

	for {
		select {
		case <-w.ctx.Done():
			return
		case err, ok := <-w.fileWatcher.Errors():
			if !ok {
				return
			}

			w.incrementErrorCount()
			if !w.config.Quiet {
				fmt.Printf("File watcher error: %v\n", err)
			}
		}
	}
}

// handleFileEvent processes a debounced file event (callback from EventProcessor)
func (w *WatchManagerImpl) handleFileEvent(event FileEvent) error {
	// Security check: validate path
	if err := ValidatePath(event.Path); err != nil {
		return NewPermissionError("process", event.Path, "invalid event path", err)
	}

	// Debug output: print event info
	fmt.Printf("[DEBUG] handleFileEvent triggered for: %s (op: %v)\n", event.Path, event.Operation)

	// Check if file is JSON
	if !strings.HasSuffix(strings.ToLower(event.Path), ".json") {
		fmt.Printf("[DEBUG] Skipping non-JSON file: %s\n", event.Path)
		return nil // Skip non-JSON files
	}

	// Update last activity
	w.statusMutex.Lock()
	w.status.LastActivity = time.Now()
	w.status.InProgressTasks++
	w.statusMutex.Unlock()

	// Process the file conversion
	err := w.processFileConversion(event.Path)

	// Update status
	w.statusMutex.Lock()
	w.status.InProgressTasks--
	if err != nil {
		w.status.ErrorCount++
	} else {
		w.status.ProcessedFiles++
	}
	w.statusMutex.Unlock()

	// Debug output: print result
	if err != nil {
		fmt.Printf("[DEBUG] Conversion error for %s: %v\n", event.Path, err)
	} else {
		fmt.Printf("[DEBUG] Conversion succeeded for %s\n", event.Path)
	}

	return err
}

// processFileConversion converts a JSON file to Markdown
func (w *WatchManagerImpl) processFileConversion(inputPath string) error {
	// Read and validate JSON file
	jsonData, err := os.ReadFile(inputPath)
	if err != nil {
		return NewFileSystemError("read", inputPath, "failed to read JSON file", err)
	}

	// Parse JSON
	var data interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return NewConversionError(inputPath, "failed to parse JSON", err)
	}

	// Determine output path
	outputPath, err := w.determineOutputPath(inputPath)
	if err != nil {
		return NewFileSystemError("output", inputPath, "failed to determine output path", err)
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return NewFileSystemError("mkdir", outputDir, "failed to create output directory", err)
	}

	// Convert to Markdown
	result, err := w.converter.Convert(data, inputPath, outputPath)
	if err != nil {
		return NewConversionError(inputPath, "conversion failed", err)
	}

	if !result.Success {
		return NewConversionError(inputPath, "conversion unsuccessful", result.Error)
	}

	// Write output file
	if err := os.WriteFile(outputPath, []byte(result.Output), 0644); err != nil {
		return NewFileSystemError("write", outputPath, "failed to write output file", err)
	}

	if !w.config.Quiet {
		fmt.Printf("Converted: %s -> %s\n", inputPath, outputPath)
	}

	return nil
}

// determineOutputPath calculates the output path for a given input path
func (w *WatchManagerImpl) determineOutputPath(inputPath string) (string, error) {
	// Security validation
	if err := ValidatePath(inputPath); err != nil {
		return "", err
	}

	// Get base name without extension
	baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	outputFileName := baseName + ".md"

	// If output directory is specified, use it
	if w.config.OutputDir != "" {
		// Security validation for output directory
		if err := ValidatePath(w.config.OutputDir); err != nil {
			return "", err
		}
		return filepath.Join(w.config.OutputDir, outputFileName), nil
	}

	// Otherwise, use the same directory as input
	inputDir := filepath.Dir(inputPath)
	return filepath.Join(inputDir, outputFileName), nil
}

// stopComponents stops all components gracefully
func (w *WatchManagerImpl) stopComponents() {
	if w.eventProcessor != nil {
		w.eventProcessor.Stop()
	}

	if w.fileWatcher != nil {
		w.fileWatcher.Close()
	}
}

// incrementErrorCount safely increments the error count
func (w *WatchManagerImpl) incrementErrorCount() {
	w.statusMutex.Lock()
	w.status.ErrorCount++
	w.statusMutex.Unlock()
}

// AddPath adds a new path to the watch list
func (w *WatchManagerImpl) AddPath(path string) error {
	w.statusMutex.Lock()
	defer w.statusMutex.Unlock()

	if !w.status.IsRunning {
		return errors.New("watch manager is not running")
	}

	// Security validation
	if err := ValidatePath(path); err != nil {
		return NewPermissionError("add", path, "invalid path", err)
	}

	// Check if path exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return NewFileSystemError("add", path, "path does not exist", err)
	}

	// Check for duplicates
	for _, existingPath := range w.status.WatchedPaths {
		if existingPath == path {
			return errors.New("path already being watched")
		}
	}

	// Add to file watcher
	var err error
	if w.config.Recursive {
		err = w.fileWatcher.WatchRecursive(path)
	} else {
		err = w.fileWatcher.Watch(path)
	}

	if err != nil {
		return NewWatchSystemError("add", fmt.Sprintf("failed to add path to file watcher: %s", path), err)
	}

	// Add the path to the watched paths list
	w.status.WatchedPaths = append(w.status.WatchedPaths, path)

	if !w.config.Quiet {
		fmt.Printf("Added path to watch list: %s\n", path)
	}

	return nil
}

// RemovePath removes a path from the watch list
func (w *WatchManagerImpl) RemovePath(path string) error {
	w.statusMutex.Lock()
	defer w.statusMutex.Unlock()

	if !w.status.IsRunning {
		return errors.New("watch manager is not running")
	}

	// Security validation
	if err := ValidatePath(path); err != nil {
		return NewPermissionError("remove", path, "invalid path", err)
	}

	// Don't allow removing the last path
	if len(w.status.WatchedPaths) <= 1 {
		return errors.New("cannot remove last watched path")
	}

	// Find and remove the path
	for i, existingPath := range w.status.WatchedPaths {
		if existingPath == path {
			// Remove from file watcher
			if err := w.fileWatcher.Unwatch(path); err != nil {
				return NewWatchSystemError("remove", fmt.Sprintf("failed to remove path from file watcher: %s", path), err)
			}

			// Remove the path by slicing
			w.status.WatchedPaths = append(w.status.WatchedPaths[:i], w.status.WatchedPaths[i+1:]...)

			if !w.config.Quiet {
				fmt.Printf("Removed path from watch list: %s\n", path)
			}

			return nil
		}
	}

	return errors.New("path not found in watched paths")
}

// GetStatus returns the current status of the watch manager
func (w *WatchManagerImpl) GetStatus() WatchStatus {
	w.statusMutex.RLock()
	defer w.statusMutex.RUnlock()

	// Return a copy to prevent race conditions
	status := w.status
	status.WatchedPaths = make([]string, len(w.status.WatchedPaths))
	copy(status.WatchedPaths, w.status.WatchedPaths)

	return status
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
