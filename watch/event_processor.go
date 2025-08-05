package watch

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// EventProcessorImpl implements the EventProcessor interface
type EventProcessorImpl struct {
	debounceDelay   time.Duration
	ignorePatterns  []string
	allowedExtensions []string
}

// NewEventProcessor creates a new EventProcessor instance with secure defaults
func NewEventProcessor() EventProcessor {
	return &EventProcessorImpl{
		debounceDelay: 500 * time.Millisecond, // Default debounce delay
		ignorePatterns: getDefaultIgnorePatterns(),
		allowedExtensions: []string{
			".json", ".JSON", // JSON files (case insensitive)
		},
	}
}

// getDefaultIgnorePatterns returns secure default ignore patterns
func getDefaultIgnorePatterns() []string {
	return []string{
		// Common temporary files
		"*.tmp", "*.temp", "*.bak", "*.backup",
		// Editor temporary files
		"*.swp", "*.swo", "*~", ".#*",
		// System files
		".DS_Store", "Thumbs.db", "desktop.ini",
		// Log files
		"*.log",
		// Lock files
		"*.lock", "*.pid",
		// Version control
		".git*", ".svn*",
	}
}

// ProcessEvent processes a file system event with security validation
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
	
	// Check if the file extension is allowed
	if !e.isAllowedExtension(event.Path) {
		// File extension not allowed, but this is not an error
		return nil
	}
	
	// TODO: Implement actual event processing (debouncing, conversion triggering)
	// For now, we just validate and filter
	
	return nil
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
	
	// Add the pattern to the ignore list
	e.ignorePatterns = append(e.ignorePatterns, pattern)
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
		// Use filepath.Match for secure pattern matching
		matched, err := filepath.Match(pattern, filename)
		if err != nil {
			// If pattern matching fails, don't ignore the file
			continue
		}
		if matched {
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