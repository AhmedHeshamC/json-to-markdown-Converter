package watch

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// EventProcessorImpl implements the EventProcessor interface
type EventProcessorImpl struct {
	debounceDelay     time.Duration
	ignorePatterns    []string
	allowedExtensions []string
	patternFilter     *PatternFilter
	
	// Debouncing state
	debounceTimers    map[string]*time.Timer
	pendingEvents     map[string]FileEvent
	mutex             sync.RWMutex
	
	// Event callback for actual processing
	eventCallback     func(FileEvent) error
}

// NewEventProcessor creates a new EventProcessor instance with secure defaults
func NewEventProcessor() EventProcessor {
	return &EventProcessorImpl{
		debounceDelay: 500 * time.Millisecond, // Default debounce delay
		ignorePatterns: getDefaultIgnorePatterns(),
		allowedExtensions: []string{
			".json", ".JSON", // JSON files (case insensitive)
		},
		patternFilter:  NewPatternFilter(nil), // No patterns = match all
		debounceTimers: make(map[string]*time.Timer),
		pendingEvents:  make(map[string]FileEvent),
		eventCallback:  nil, // Will be set by the caller
	}
}

// NewEventProcessorWithConfig creates a new EventProcessor with configuration-based ignore patterns
func NewEventProcessorWithConfig(config WatchConfig) EventProcessor {
	// Create pattern filter from config
	var patterns []string
	if config.Pattern != "" {
		patterns = []string{config.Pattern}
	}
	
	processor := &EventProcessorImpl{
		debounceDelay: config.DebounceDelay,
		ignorePatterns: getDefaultIgnorePatterns(),
		allowedExtensions: []string{
			".json", ".JSON", // JSON files (case insensitive)
		},
		patternFilter:  NewPatternFilter(patterns),
		debounceTimers: make(map[string]*time.Timer),
		pendingEvents:  make(map[string]FileEvent),
		eventCallback:  nil, // Will be set by the caller
	}
	
	// Add custom ignore patterns from configuration
	for _, pattern := range config.IgnorePatterns {
		processor.AddIgnorePattern(pattern)
	}
	
	return processor
}

// NewEventProcessorWithCallback creates a new EventProcessor with a callback for actual event processing
func NewEventProcessorWithCallback(callback func(FileEvent) error) EventProcessor {
	processor := NewEventProcessor().(*EventProcessorImpl)
	processor.eventCallback = callback
	return processor
}

// getDefaultIgnorePatterns returns secure default ignore patterns
func getDefaultIgnorePatterns() []string {
	return []string{
		// Common temporary files
		"*.tmp", "*.temp", "*.bak", "*.backup", "*.orig",
		// Editor temporary files
		"*.swp", "*.swo", "*~", ".#*", "#*#",
		// IDE and editor files
		"*.sublime-workspace", "*.sublime-project",
		".vscode/*", ".idea/*",
		// System files
		".DS_Store", "Thumbs.db", "desktop.ini", "ehthumbs.db",
		// Log files
		"*.log", "*.log.*",
		// Lock files
		"*.lock", "*.pid", "*.lck",
		// Version control
		".git*", ".svn*", ".hg*", ".bzr*",
		// Build and dependency directories
		"node_modules/*", "vendor/*", "target/*", "build/*", "dist/*",
		// Cache directories
		".cache/*", ".npm/*", ".yarn/*",
		// OS generated files
		"*.DS_Store", "*.Spotlight-V100", "*.Trashes",
		// Windows
		"*.lnk", "*.url", "*.ini",
		// Backup files
		"*~", "*.bak", "*.backup", "*.old", "*.orig",
		// Compiled files
		"*.o", "*.obj", "*.exe", "*.dll", "*.so", "*.dylib",
		// Archive files (usually not source)
		"*.zip", "*.tar", "*.tar.gz", "*.tgz", "*.rar", "*.7z",
	}
}

// ProcessEvent processes a file system event with security validation and debouncing
func (e *EventProcessorImpl) ProcessEvent(event FileEvent) error {
	// Security validation: Validate the event path
	if err := e.validateEvent(event); err != nil {
		return err
	}
	
	// Check if the file should be ignored
	if e.shouldIgnoreFile(event.Path) {
		// File is ignored, but this is not an error
		return nil
	}
	
	// Check if the file matches the configured patterns
	if !e.matchesPatterns(event.Path) {
		// File doesn't match patterns, but this is not an error
		return nil
	}
	
	// If patterns are configured, they take precedence over extension filtering
	// Otherwise, check if the file extension is allowed
	if e.hasPatterns() {
		// Patterns are configured, so we rely on pattern matching only
	} else {
		// No patterns configured, fall back to extension-based filtering
		if !e.isAllowedExtension(event.Path) {
			// File extension not allowed, but this is not an error
			return nil
		}
	}
	
	// Apply debouncing logic
	return e.debounceEvent(event)
}

// debounceEvent implements per-file debouncing using timers
func (e *EventProcessorImpl) debounceEvent(event FileEvent) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	// Security: Validate file path again to prevent race conditions
	if err := ValidatePath(event.Path); err != nil {
		return err
	}
	
	// Cancel existing timer for this file if it exists
	if timer, exists := e.debounceTimers[event.Path]; exists {
		timer.Stop()
		delete(e.debounceTimers, event.Path)
	}
	
	// Store the latest event for this file
	e.pendingEvents[event.Path] = event
	
	// Create a new timer for this file
	e.debounceTimers[event.Path] = time.AfterFunc(e.debounceDelay, func() {
		e.processDebounced(event.Path)
	})
	
	return nil
}

// processDebounced processes the debounced event after the timer expires
func (e *EventProcessorImpl) processDebounced(filePath string) {
	e.mutex.Lock()
	
	// Get the pending event
	event, exists := e.pendingEvents[filePath]
	if !exists {
		e.mutex.Unlock()
		return
	}
	
	// Clean up the timer and pending event
	delete(e.debounceTimers, filePath)
	delete(e.pendingEvents, filePath)
	
	// Get the callback (if set)
	callback := e.eventCallback
	e.mutex.Unlock()
	
	// Process the event
	if callback != nil {
		// Call the callback outside of the lock to prevent deadlocks
		if err := callback(event); err != nil {
			// Log error but don't propagate since this runs in a goroutine
			// In a real implementation, this would use proper logging
			_ = err
		}
	}
}

// SetEventCallback sets the callback function for processing debounced events
func (e *EventProcessorImpl) SetEventCallback(callback func(FileEvent) error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.eventCallback = callback
}

// Stop cancels all pending timers and cleans up resources
func (e *EventProcessorImpl) Stop() {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	// Cancel all pending timers
	for filePath, timer := range e.debounceTimers {
		timer.Stop()
		delete(e.debounceTimers, filePath)
	}
	
	// Clear pending events
	for filePath := range e.pendingEvents {
		delete(e.pendingEvents, filePath)
	}
}

// SetDebounceDelay sets the debounce delay for event processing
func (e *EventProcessorImpl) SetDebounceDelay(delay time.Duration) {
	// Validate delay for security (prevent resource exhaustion)
	if delay < 0 {
		// Ignore negative delays, keep current value
		return
	}
	
	if delay == 0 {
		// Use a minimal delay instead of zero to prevent resource exhaustion
		delay = 10 * time.Millisecond
	}
	
	// Prevent excessively long delays that could be used for DoS
	maxDelay := 1 * time.Hour
	if delay > maxDelay {
		delay = maxDelay
	}
	
	e.debounceDelay = delay
}

// GetDebounceDelay returns the current debounce delay (for testing)
func (e *EventProcessorImpl) GetDebounceDelay() time.Duration {
	return e.debounceDelay
}

// AddIgnorePattern adds a pattern to the ignore list with security validation
func (e *EventProcessorImpl) AddIgnorePattern(pattern string) {
	// Security validation: Validate the ignore pattern
	if err := e.validateIgnorePattern(pattern); err != nil {
		// Silently ignore invalid patterns for security
		return
	}
	
	// Check for duplicates to avoid pattern bloat
	for _, existing := range e.ignorePatterns {
		if existing == pattern {
			return // Pattern already exists
		}
	}
	
	// Add the pattern to the ignore list
	e.ignorePatterns = append(e.ignorePatterns, pattern)
}

// GetIgnorePatterns returns a copy of the current ignore patterns
func (e *EventProcessorImpl) GetIgnorePatterns() []string {
	// Return a copy to prevent external modification
	patterns := make([]string, len(e.ignorePatterns))
	copy(patterns, e.ignorePatterns)
	return patterns
}

// ClearIgnorePatterns removes all ignore patterns and resets to defaults
func (e *EventProcessorImpl) ClearIgnorePatterns() {
	e.ignorePatterns = getDefaultIgnorePatterns()
}

// validateEvent performs comprehensive security validation on a file event
func (e *EventProcessorImpl) validateEvent(event FileEvent) error {
	// Validate timestamp to prevent clock skew attacks
	now := time.Now()
	
	// Check for zero timestamp
	if event.Timestamp.IsZero() {
		return errors.New("event timestamp cannot be zero")
	}
	
	// Check for future timestamps (allow small clock skew)
	maxSkew := 5 * time.Minute
	if event.Timestamp.After(now.Add(maxSkew)) {
		return errors.New("event timestamp is too far in the future")
	}
	
	// Check for very old timestamps (potential replay attack)
	maxAge := 24 * time.Hour
	if event.Timestamp.Before(now.Add(-maxAge)) {
		return errors.New("event timestamp is too old")
	}
	
	// Validate the file path using our security validation
	if err := ValidatePath(event.Path); err != nil {
		return err
	}
	
	// Validate the operation type
	validOps := []fsnotify.Op{
		fsnotify.Write,
		fsnotify.Create,
		fsnotify.Remove,
		fsnotify.Rename,
		fsnotify.Chmod,
	}
	
	validOp := false
	for _, op := range validOps {
		if event.Operation&op != 0 {
			validOp = true
			break
		}
	}
	
	if !validOp {
		return errors.New("invalid file system operation")
	}
	
	return nil
}

// validateIgnorePattern validates an ignore pattern for security
func (e *EventProcessorImpl) validateIgnorePattern(pattern string) error {
	// Check for empty pattern
	if pattern == "" {
		return errors.New("ignore pattern cannot be empty")
	}
	
	// Check for null bytes
	if strings.Contains(pattern, "\x00") {
		return errors.New("ignore pattern contains invalid characters")
	}
	
	// Check for directory traversal in patterns
	if strings.Contains(pattern, "..") {
		return errors.New("directory traversal not allowed in ignore patterns")
	}
	
	// Check for absolute paths in patterns
	if filepath.IsAbs(pattern) {
		return errors.New("absolute paths not allowed in ignore patterns")
	}
	
	// Check pattern length to prevent resource exhaustion
	if len(pattern) > 256 {
		return errors.New("ignore pattern too long")
	}
	
	return nil
}

// shouldIgnoreFile checks if a file should be ignored based on patterns
func (e *EventProcessorImpl) shouldIgnoreFile(path string) bool {
	filename := filepath.Base(path)
	
	for _, pattern := range e.ignorePatterns {
		if e.matchesIgnorePattern(pattern, filename, path) {
			return true
		}
	}
	
	return false
}

// matchesIgnorePattern checks if a file matches an ignore pattern using various matching strategies
func (e *EventProcessorImpl) matchesIgnorePattern(pattern, filename, fullPath string) bool {
	// Strategy 1: Direct filename matching (most common case)
	if matched, err := filepath.Match(pattern, filename); err == nil && matched {
		return true
	}
	
	// Strategy 2: Full path matching for patterns with path separators
	if strings.Contains(pattern, "/") || strings.Contains(pattern, "\\") {
		// Clean the pattern and path for consistent matching
		cleanPattern := filepath.Clean(pattern)
		cleanPath := filepath.Clean(fullPath)
		
		if matched, err := filepath.Match(cleanPattern, cleanPath); err == nil && matched {
			return true
		}
		
		// Also try matching against relative path components
		pathParts := strings.Split(cleanPath, string(filepath.Separator))
		for i := range pathParts {
			partialPath := strings.Join(pathParts[i:], string(filepath.Separator))
			if matched, err := filepath.Match(cleanPattern, partialPath); err == nil && matched {
				return true
			}
		}
	}
	
	// Strategy 3: Directory-based matching (e.g., "node_modules/*")
	if strings.HasSuffix(pattern, "/*") {
		dirPattern := strings.TrimSuffix(pattern, "/*")
		pathDir := filepath.Dir(fullPath)
		
		// Check if any directory in the path matches the pattern
		pathParts := strings.Split(pathDir, string(filepath.Separator))
		for _, part := range pathParts {
			if matched, err := filepath.Match(dirPattern, part); err == nil && matched {
				return true
			}
		}
	}
	
	// Strategy 4: Extension-based matching (e.g., "*.tmp")
	if strings.HasPrefix(pattern, "*.") {
		ext := strings.TrimPrefix(pattern, "*")
		if strings.HasSuffix(strings.ToLower(filename), strings.ToLower(ext)) {
			return true
		}
	}
	
	return false
}

// isAllowedExtension checks if the file extension is allowed
func (e *EventProcessorImpl) isAllowedExtension(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	
	for _, allowedExt := range e.allowedExtensions {
		if strings.ToLower(allowedExt) == ext {
			return true
		}
	}
	
	return false
}

// matchesPatterns checks if the file matches the configured patterns
func (e *EventProcessorImpl) matchesPatterns(path string) bool {
	e.mutex.RLock()
	defer e.mutex.RUnlock()
	
	if e.patternFilter == nil {
		return true // No pattern filter means match all
	}
	
	return e.patternFilter.MatchesPattern(path)
}

// hasPatterns checks if any patterns are configured
func (e *EventProcessorImpl) hasPatterns() bool {
	e.mutex.RLock()
	defer e.mutex.RUnlock()
	
	if e.patternFilter == nil {
		return false
	}
	
	patterns := e.patternFilter.GetPatterns()
	return len(patterns) > 0
}

// SetPatterns sets the file patterns for filtering with validation
func (e *EventProcessorImpl) SetPatterns(patterns []string) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	patternFilter, err := NewPatternFilterWithValidation(patterns)
	if err != nil {
		return err
	}
	
	e.patternFilter = patternFilter
	return nil
}

// GetPatterns returns a copy of the current patterns
func (e *EventProcessorImpl) GetPatterns() []string {
	e.mutex.RLock()
	defer e.mutex.RUnlock()
	
	if e.patternFilter == nil {
		return nil
	}
	
	return e.patternFilter.GetPatterns()
}

// AddPattern adds a single pattern with validation
func (e *EventProcessorImpl) AddPattern(pattern string) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	if e.patternFilter == nil {
		e.patternFilter = NewPatternFilter(nil)
	}
	
	return e.patternFilter.AddPattern(pattern)
}

// RemovePattern removes a pattern from the list
func (e *EventProcessorImpl) RemovePattern(pattern string) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	if e.patternFilter != nil {
		e.patternFilter.RemovePattern(pattern)
	}
}

// ClearPatterns removes all patterns (matches all files)
func (e *EventProcessorImpl) ClearPatterns() {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	
	if e.patternFilter != nil {
		e.patternFilter.ClearPatterns()
	}
}