package watch

import (
	"fmt"
	"strings"
	"time"
)

// ErrorReporter provides detailed error reporting with context and suggestions
type ErrorReporter struct {
	includeStackTrace bool
	includeTimestamp  bool
	includeSuggestions bool
	maxSuggestions    int
}

// NewErrorReporter creates a new ErrorReporter with default settings
func NewErrorReporter() *ErrorReporter {
	return &ErrorReporter{
		includeStackTrace:  false,
		includeTimestamp:   true,
		includeSuggestions: true,
		maxSuggestions:     5,
	}
}

// WithStackTrace enables or disables stack trace inclusion
func (er *ErrorReporter) WithStackTrace(include bool) *ErrorReporter {
	er.includeStackTrace = include
	return er
}

// WithTimestamp enables or disables timestamp inclusion
func (er *ErrorReporter) WithTimestamp(include bool) *ErrorReporter {
	er.includeTimestamp = include
	return er
}

// WithSuggestions enables or disables suggestion inclusion
func (er *ErrorReporter) WithSuggestions(include bool) *ErrorReporter {
	er.includeSuggestions = include
	return er
}

// WithMaxSuggestions sets the maximum number of suggestions to include
func (er *ErrorReporter) WithMaxSuggestions(max int) *ErrorReporter {
	er.maxSuggestions = max
	return er
}

// FormatError formats a WatchError with detailed context and suggestions
func (er *ErrorReporter) FormatError(err *WatchError) string {
	var parts []string
	
	// Header with category and severity
	header := fmt.Sprintf("ERROR [%s:%s]", err.Category, err.Severity)
	if er.includeTimestamp {
		header += fmt.Sprintf(" at %s", err.Timestamp.Format("2006-01-02 15:04:05"))
	}
	parts = append(parts, header)
	
	// Main error message
	parts = append(parts, fmt.Sprintf("Message: %s", err.Message))
	
	// Operation context
	if err.Operation != "" {
		parts = append(parts, fmt.Sprintf("Operation: %s", err.Operation))
	}
	
	// File path context
	if err.FilePath != "" {
		parts = append(parts, fmt.Sprintf("File: %s", err.FilePath))
	}
	
	// Additional context
	if len(err.Context) > 0 {
		contextParts := make([]string, 0, len(err.Context))
		for key, value := range err.Context {
			contextParts = append(contextParts, fmt.Sprintf("%s=%v", key, value))
		}
		parts = append(parts, fmt.Sprintf("Context: %s", strings.Join(contextParts, ", ")))
	}
	
	// Underlying cause
	if err.Cause != nil {
		parts = append(parts, fmt.Sprintf("Cause: %v", err.Cause))
	}
	
	// Retryability information
	if err.Retryable {
		parts = append(parts, "Status: Retryable")
	} else {
		parts = append(parts, "Status: Not retryable")
	}
	
	// Suggestions
	if er.includeSuggestions && len(err.Suggestions) > 0 {
		maxSuggestions := er.maxSuggestions
		if maxSuggestions <= 0 || maxSuggestions > len(err.Suggestions) {
			maxSuggestions = len(err.Suggestions)
		}
		
		parts = append(parts, "Suggestions:")
		for i := 0; i < maxSuggestions; i++ {
			parts = append(parts, fmt.Sprintf("  • %s", err.Suggestions[i]))
		}
		
		if maxSuggestions < len(err.Suggestions) {
			parts = append(parts, fmt.Sprintf("  ... and %d more suggestions", len(err.Suggestions)-maxSuggestions))
		}
	}
	
	return strings.Join(parts, "\n")
}

// FormatErrorBrief formats a WatchError in a brief, single-line format
func (er *ErrorReporter) FormatErrorBrief(err *WatchError) string {
	parts := []string{
		fmt.Sprintf("[%s:%s]", err.Category, err.Severity),
	}
	
	if err.Operation != "" {
		parts = append(parts, err.Operation)
	}
	
	if err.FilePath != "" {
		parts = append(parts, fmt.Sprintf("(%s)", err.FilePath))
	}
	
	parts = append(parts, err.Message)
	
	return strings.Join(parts, " ")
}

// FormatErrorJSON formats a WatchError as JSON for structured logging
func (er *ErrorReporter) FormatErrorJSON(err *WatchError) string {
	// Simple JSON formatting without external dependencies
	jsonParts := []string{
		fmt.Sprintf(`"category":"%s"`, err.Category),
		fmt.Sprintf(`"severity":"%s"`, err.Severity),
		fmt.Sprintf(`"message":"%s"`, escapeJSON(err.Message)),
		fmt.Sprintf(`"timestamp":"%s"`, err.Timestamp.Format(time.RFC3339)),
		fmt.Sprintf(`"retryable":%t`, err.Retryable),
	}
	
	if err.Operation != "" {
		jsonParts = append(jsonParts, fmt.Sprintf(`"operation":"%s"`, escapeJSON(err.Operation)))
	}
	
	if err.FilePath != "" {
		jsonParts = append(jsonParts, fmt.Sprintf(`"file_path":"%s"`, escapeJSON(err.FilePath)))
	}
	
	if err.Cause != nil {
		jsonParts = append(jsonParts, fmt.Sprintf(`"cause":"%s"`, escapeJSON(err.Cause.Error())))
	}
	
	if len(err.Context) > 0 {
		contextParts := make([]string, 0, len(err.Context))
		for key, value := range err.Context {
			contextParts = append(contextParts, fmt.Sprintf(`"%s":"%v"`, escapeJSON(key), value))
		}
		jsonParts = append(jsonParts, fmt.Sprintf(`"context":{%s}`, strings.Join(contextParts, ",")))
	}
	
	if len(err.Suggestions) > 0 {
		suggestionParts := make([]string, len(err.Suggestions))
		for i, suggestion := range err.Suggestions {
			suggestionParts[i] = fmt.Sprintf(`"%s"`, escapeJSON(suggestion))
		}
		jsonParts = append(jsonParts, fmt.Sprintf(`"suggestions":[%s]`, strings.Join(suggestionParts, ",")))
	}
	
	return fmt.Sprintf("{%s}", strings.Join(jsonParts, ","))
}

// escapeJSON escapes special characters for JSON formatting
func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}

// ErrorSummary provides a summary of multiple errors
type ErrorSummary struct {
	TotalErrors    int
	ErrorsByCategory map[ErrorCategory]int
	ErrorsBySeverity map[ErrorSeverity]int
	MostCommonError  string
	FirstError       time.Time
	LastError        time.Time
}

// GenerateErrorSummary creates a summary from a slice of WatchErrors
func GenerateErrorSummary(errors []*WatchError) ErrorSummary {
	if len(errors) == 0 {
		return ErrorSummary{
			ErrorsByCategory: make(map[ErrorCategory]int),
			ErrorsBySeverity: make(map[ErrorSeverity]int),
		}
	}
	
	summary := ErrorSummary{
		TotalErrors:      len(errors),
		ErrorsByCategory: make(map[ErrorCategory]int),
		ErrorsBySeverity: make(map[ErrorSeverity]int),
		FirstError:       errors[0].Timestamp,
		LastError:        errors[0].Timestamp,
	}
	
	// Count errors by category and severity
	messageCounts := make(map[string]int)
	for _, err := range errors {
		summary.ErrorsByCategory[err.Category]++
		summary.ErrorsBySeverity[err.Severity]++
		
		// Track message frequency
		messageCounts[err.Message]++
		
		// Update time range
		if err.Timestamp.Before(summary.FirstError) {
			summary.FirstError = err.Timestamp
		}
		if err.Timestamp.After(summary.LastError) {
			summary.LastError = err.Timestamp
		}
	}
	
	// Find most common error message
	maxCount := 0
	for message, count := range messageCounts {
		if count > maxCount {
			maxCount = count
			summary.MostCommonError = message
		}
	}
	
	return summary
}

// FormatErrorSummary formats an ErrorSummary for display
func (er *ErrorReporter) FormatErrorSummary(summary ErrorSummary) string {
	if summary.TotalErrors == 0 {
		return "No errors recorded"
	}
	
	var parts []string
	
	// Header
	parts = append(parts, fmt.Sprintf("Error Summary: %d total errors", summary.TotalErrors))
	
	// Time range
	if !summary.FirstError.IsZero() && !summary.LastError.IsZero() {
		duration := summary.LastError.Sub(summary.FirstError)
		parts = append(parts, fmt.Sprintf("Time range: %s to %s (duration: %v)",
			summary.FirstError.Format("15:04:05"),
			summary.LastError.Format("15:04:05"),
			duration.Round(time.Second)))
	}
	
	// Errors by category
	if len(summary.ErrorsByCategory) > 0 {
		parts = append(parts, "Errors by category:")
		for category, count := range summary.ErrorsByCategory {
			percentage := float64(count) / float64(summary.TotalErrors) * 100
			parts = append(parts, fmt.Sprintf("  • %s: %d (%.1f%%)", category, count, percentage))
		}
	}
	
	// Errors by severity
	if len(summary.ErrorsBySeverity) > 0 {
		parts = append(parts, "Errors by severity:")
		for severity, count := range summary.ErrorsBySeverity {
			percentage := float64(count) / float64(summary.TotalErrors) * 100
			parts = append(parts, fmt.Sprintf("  • %s: %d (%.1f%%)", severity, count, percentage))
		}
	}
	
	// Most common error
	if summary.MostCommonError != "" {
		parts = append(parts, fmt.Sprintf("Most common error: %s", summary.MostCommonError))
	}
	
	return strings.Join(parts, "\n")
}

// ErrorContext provides additional context for error reporting
type ErrorContext struct {
	UserID      string
	SessionID   string
	RequestID   string
	Version     string
	Environment string
	Hostname    string
	ProcessID   int
}

// EnrichError adds context information to a WatchError
func (er *ErrorReporter) EnrichError(err *WatchError, context ErrorContext) *WatchError {
	if context.UserID != "" {
		err.WithContext("user_id", context.UserID)
	}
	if context.SessionID != "" {
		err.WithContext("session_id", context.SessionID)
	}
	if context.RequestID != "" {
		err.WithContext("request_id", context.RequestID)
	}
	if context.Version != "" {
		err.WithContext("version", context.Version)
	}
	if context.Environment != "" {
		err.WithContext("environment", context.Environment)
	}
	if context.Hostname != "" {
		err.WithContext("hostname", context.Hostname)
	}
	if context.ProcessID != 0 {
		err.WithContext("process_id", context.ProcessID)
	}
	
	return err
}

// GetErrorResolutionSteps provides step-by-step resolution guidance
func GetErrorResolutionSteps(err *WatchError) []string {
	var steps []string
	
	switch err.Category {
	case FileSystemError:
		steps = append(steps, "1. Verify the file or directory exists")
		steps = append(steps, "2. Check file permissions (read/write access)")
		steps = append(steps, "3. Ensure the parent directory is writable")
		steps = append(steps, "4. Check available disk space")
		if err.FilePath != "" {
			steps = append(steps, fmt.Sprintf("5. Test access with: ls -la '%s'", err.FilePath))
		}
		
	case ConversionError:
		steps = append(steps, "1. Validate JSON syntax using a JSON validator")
		steps = append(steps, "2. Check for unsupported JSON structures")
		steps = append(steps, "3. Verify file encoding (should be UTF-8)")
		steps = append(steps, "4. Test with a minimal JSON example")
		if err.FilePath != "" {
			steps = append(steps, fmt.Sprintf("5. Manually inspect: cat '%s'", err.FilePath))
		}
		
	case WatchSystemError:
		steps = append(steps, "1. Check system resource limits (ulimit -a)")
		steps = append(steps, "2. Verify fsnotify is working (test with inotifywait)")
		steps = append(steps, "3. Reduce the number of watched files/directories")
		steps = append(steps, "4. Check for conflicting file watchers")
		steps = append(steps, "5. Restart the watch process")
		
	case ConfigurationError:
		steps = append(steps, "1. Review all configuration parameters")
		steps = append(steps, "2. Check command-line argument syntax")
		steps = append(steps, "3. Verify file paths are absolute or relative to working directory")
		steps = append(steps, "4. Test with minimal configuration")
		steps = append(steps, "5. Check configuration file format (if applicable)")
		
	case PermissionError:
		steps = append(steps, "1. Check current user permissions")
		steps = append(steps, "2. Verify file/directory ownership")
		steps = append(steps, "3. Check parent directory permissions")
		steps = append(steps, "4. Consider running with appropriate privileges")
		if err.FilePath != "" {
			steps = append(steps, fmt.Sprintf("5. Fix permissions: chmod 644 '%s'", err.FilePath))
		}
		
	case ResourceError:
		steps = append(steps, "1. Check available disk space (df -h)")
		steps = append(steps, "2. Monitor memory usage (free -h)")
		steps = append(steps, "3. Check file descriptor limits (lsof | wc -l)")
		steps = append(steps, "4. Reduce concurrent operations")
		steps = append(steps, "5. Clean up temporary files")
		
	default:
		steps = append(steps, "1. Review the error message and context")
		steps = append(steps, "2. Check system logs for additional information")
		steps = append(steps, "3. Verify system requirements are met")
		steps = append(steps, "4. Try reproducing the error with minimal input")
		steps = append(steps, "5. Contact support with error details")
	}
	
	return steps
}

// FormatResolutionSteps formats resolution steps for display
func (er *ErrorReporter) FormatResolutionSteps(err *WatchError) string {
	steps := GetErrorResolutionSteps(err)
	
	var parts []string
	parts = append(parts, fmt.Sprintf("Resolution steps for %s error:", err.Category))
	
	for _, step := range steps {
		parts = append(parts, fmt.Sprintf("  %s", step))
	}
	
	return strings.Join(parts, "\n")
}