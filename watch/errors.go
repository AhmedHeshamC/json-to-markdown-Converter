package watch

import (
	"fmt"
	"strings"
	"time"
)

// ErrorCategory represents different types of errors that can occur in watch mode
type ErrorCategory int

const (
	// FileSystemError represents errors related to file system operations
	FileSystemError ErrorCategory = iota
	// ConversionError represents errors during JSON to Markdown conversion
	ConversionError
	// WatchSystemError represents errors in the watch system itself
	WatchSystemError
	// ConfigurationError represents configuration validation errors
	ConfigurationError
	// PermissionError represents permission-related errors
	PermissionError
	// ResourceError represents resource exhaustion errors
	ResourceError
)

// String returns a human-readable string representation of the error category
func (ec ErrorCategory) String() string {
	switch ec {
	case FileSystemError:
		return "FileSystem"
	case ConversionError:
		return "Conversion"
	case WatchSystemError:
		return "WatchSystem"
	case ConfigurationError:
		return "Configuration"
	case PermissionError:
		return "Permission"
	case ResourceError:
		return "Resource"
	default:
		return "Unknown"
	}
}

// ErrorSeverity represents the severity level of an error
type ErrorSeverity int

const (
	// SeverityLow represents recoverable errors that don't affect overall operation
	SeverityLow ErrorSeverity = iota
	// SeverityMedium represents errors that affect specific operations but allow continuation
	SeverityMedium
	// SeverityHigh represents errors that significantly impact functionality
	SeverityHigh
	// SeverityCritical represents errors that require immediate attention or shutdown
	SeverityCritical
)

// String returns a human-readable string representation of the error severity
func (es ErrorSeverity) String() string {
	switch es {
	case SeverityLow:
		return "Low"
	case SeverityMedium:
		return "Medium"
	case SeverityHigh:
		return "High"
	case SeverityCritical:
		return "Critical"
	default:
		return "Unknown"
	}
}

// WatchError represents a categorized error with context and recovery information
type WatchError struct {
	Category    ErrorCategory
	Severity    ErrorSeverity
	Operation   string
	FilePath    string
	Message     string
	Cause       error
	Timestamp   time.Time
	Retryable   bool
	Suggestions []string
	Context     map[string]interface{}
}

// Error implements the error interface
func (we *WatchError) Error() string {
	var parts []string
	
	// Add category and severity
	parts = append(parts, fmt.Sprintf("[%s:%s]", we.Category, we.Severity))
	
	// Add operation if specified
	if we.Operation != "" {
		parts = append(parts, fmt.Sprintf("Operation: %s", we.Operation))
	}
	
	// Add file path if specified
	if we.FilePath != "" {
		parts = append(parts, fmt.Sprintf("File: %s", we.FilePath))
	}
	
	// Add main message
	parts = append(parts, we.Message)
	
	// Add underlying cause if present
	if we.Cause != nil {
		parts = append(parts, fmt.Sprintf("Cause: %v", we.Cause))
	}
	
	return strings.Join(parts, " | ")
}

// Unwrap returns the underlying error for error unwrapping
func (we *WatchError) Unwrap() error {
	return we.Cause
}

// IsRetryable returns whether this error can be retried
func (we *WatchError) IsRetryable() bool {
	return we.Retryable
}

// GetSuggestions returns suggestions for resolving the error
func (we *WatchError) GetSuggestions() []string {
	return we.Suggestions
}

// WithContext adds context information to the error
func (we *WatchError) WithContext(key string, value interface{}) *WatchError {
	if we.Context == nil {
		we.Context = make(map[string]interface{})
	}
	we.Context[key] = value
	return we
}

// NewWatchError creates a new WatchError with the specified parameters
func NewWatchError(category ErrorCategory, severity ErrorSeverity, operation, filePath, message string, cause error) *WatchError {
	return &WatchError{
		Category:  category,
		Severity:  severity,
		Operation: operation,
		FilePath:  filePath,
		Message:   message,
		Cause:     cause,
		Timestamp: time.Now(),
		Retryable: determineRetryability(category, severity, cause),
		Suggestions: generateSuggestions(category, severity, operation, filePath, cause),
		Context:   make(map[string]interface{}),
	}
}

// determineRetryability determines if an error should be retryable based on its characteristics
func determineRetryability(category ErrorCategory, severity ErrorSeverity, cause error) bool {
	// Critical errors are generally not retryable
	if severity == SeverityCritical {
		return false
	}
	
	// Configuration errors are not retryable without user intervention
	if category == ConfigurationError {
		return false
	}
	
	// Permission errors are not retryable without external changes
	if category == PermissionError {
		return false
	}
	
	// Check specific error patterns
	if cause != nil {
		causeStr := strings.ToLower(cause.Error())
		
		// Non-retryable patterns
		nonRetryablePatterns := []string{
			"permission denied",
			"access denied",
			"invalid argument",
			"invalid syntax",
			"malformed",
			"not a directory",
			"is a directory",
		}
		
		for _, pattern := range nonRetryablePatterns {
			if strings.Contains(causeStr, pattern) {
				return false
			}
		}
		
		// Retryable patterns
		retryablePatterns := []string{
			"connection refused",
			"timeout",
			"temporary failure",
			"resource temporarily unavailable",
			"no space left",
			"too many open files",
		}
		
		for _, pattern := range retryablePatterns {
			if strings.Contains(causeStr, pattern) {
				return true
			}
		}
	}
	
	// Default retryability based on category
	switch category {
	case FileSystemError, ResourceError:
		return severity <= SeverityMedium
	case ConversionError:
		return severity == SeverityLow
	case WatchSystemError:
		return severity <= SeverityMedium
	default:
		return false
	}
}

// generateSuggestions creates helpful suggestions based on the error context
func generateSuggestions(category ErrorCategory, severity ErrorSeverity, operation, filePath string, cause error) []string {
	var suggestions []string
	
	// Add category-specific suggestions
	switch category {
	case FileSystemError:
		suggestions = append(suggestions, "Check if the file or directory exists")
		suggestions = append(suggestions, "Verify file system permissions")
		if filePath != "" {
			suggestions = append(suggestions, fmt.Sprintf("Ensure the path '%s' is accessible", filePath))
		}
		
	case ConversionError:
		suggestions = append(suggestions, "Validate the JSON syntax in the source file")
		suggestions = append(suggestions, "Check for unsupported JSON structures")
		if filePath != "" {
			suggestions = append(suggestions, fmt.Sprintf("Review the content of '%s' for formatting issues", filePath))
		}
		
	case WatchSystemError:
		suggestions = append(suggestions, "Check system resource limits (file descriptors, memory)")
		suggestions = append(suggestions, "Verify fsnotify is properly initialized")
		suggestions = append(suggestions, "Consider reducing the number of watched files")
		
	case ConfigurationError:
		suggestions = append(suggestions, "Review the watch configuration parameters")
		suggestions = append(suggestions, "Check command-line arguments for typos")
		suggestions = append(suggestions, "Ensure all required configuration values are provided")
		
	case PermissionError:
		suggestions = append(suggestions, "Check file and directory permissions")
		suggestions = append(suggestions, "Ensure the user has read/write access to the target locations")
		if filePath != "" {
			suggestions = append(suggestions, fmt.Sprintf("Run 'ls -la %s' to check permissions", filePath))
		}
		
	case ResourceError:
		suggestions = append(suggestions, "Check available disk space")
		suggestions = append(suggestions, "Monitor memory usage and consider reducing concurrent operations")
		suggestions = append(suggestions, "Check system limits with 'ulimit -a'")
	}
	
	// Add cause-specific suggestions
	if cause != nil {
		causeStr := strings.ToLower(cause.Error())
		
		if strings.Contains(causeStr, "permission denied") {
			suggestions = append(suggestions, "Try running with appropriate permissions or as a different user")
		}
		
		if strings.Contains(causeStr, "no space left") {
			suggestions = append(suggestions, "Free up disk space or choose a different output directory")
		}
		
		if strings.Contains(causeStr, "too many open files") {
			suggestions = append(suggestions, "Increase the file descriptor limit with 'ulimit -n'")
		}
		
		if strings.Contains(causeStr, "connection refused") || strings.Contains(causeStr, "timeout") {
			suggestions = append(suggestions, "Check network connectivity and retry the operation")
		}
	}
	
	// Add severity-specific suggestions
	if severity == SeverityCritical {
		suggestions = append(suggestions, "Consider restarting the watch process")
		suggestions = append(suggestions, "Check system logs for additional error details")
	}
	
	return suggestions
}

// Common error constructors for different scenarios

// NewFileSystemError creates a new file system related error
func NewFileSystemError(operation, filePath, message string, cause error) *WatchError {
	severity := SeverityMedium
	if cause != nil && strings.Contains(strings.ToLower(cause.Error()), "permission denied") {
		severity = SeverityHigh
	}
	
	return NewWatchError(FileSystemError, severity, operation, filePath, message, cause)
}

// NewConversionError creates a new conversion related error
func NewConversionError(filePath, message string, cause error) *WatchError {
	severity := SeverityMedium
	if cause != nil && strings.Contains(strings.ToLower(cause.Error()), "syntax") {
		severity = SeverityLow // JSON syntax errors are common and recoverable
	}
	
	return NewWatchError(ConversionError, severity, "convert", filePath, message, cause)
}

// NewWatchSystemError creates a new watch system related error
func NewWatchSystemError(operation, message string, cause error) *WatchError {
	severity := SeverityHigh
	if cause != nil {
		causeStr := strings.ToLower(cause.Error())
		if strings.Contains(causeStr, "too many") || strings.Contains(causeStr, "resource") {
			severity = SeverityCritical
		}
	}
	
	return NewWatchError(WatchSystemError, severity, operation, "", message, cause)
}

// NewConfigurationError creates a new configuration related error
func NewConfigurationError(message string, cause error) *WatchError {
	return NewWatchError(ConfigurationError, SeverityHigh, "configure", "", message, cause)
}

// NewPermissionError creates a new permission related error
func NewPermissionError(operation, filePath, message string, cause error) *WatchError {
	return NewWatchError(PermissionError, SeverityHigh, operation, filePath, message, cause)
}

// NewResourceError creates a new resource related error
func NewResourceError(operation, message string, cause error) *WatchError {
	severity := SeverityHigh
	if cause != nil && strings.Contains(strings.ToLower(cause.Error()), "no space") {
		severity = SeverityCritical
	}
	
	return NewWatchError(ResourceError, severity, operation, "", message, cause)
}