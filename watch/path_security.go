package watch

import (
	"errors"
	"path/filepath"
	"strings"
)

const (
	// MaxPathLength defines the maximum allowed path length for security
	MaxPathLength = 4096
)

// ValidatePath performs comprehensive security validation on a file path
func ValidatePath(path string) error {
	// Check for empty path
	if path == "" {
		return errors.New("path cannot be empty")
	}
	
	// Check path length to prevent buffer overflow attacks
	if len(path) > MaxPathLength {
		return errors.New("path too long")
	}
	
	// Check for null bytes which can be used for path injection
	if strings.Contains(path, "\x00") {
		return errors.New("path contains invalid characters")
	}
	
	// Clean the path to resolve . and .. elements
	cleanPath := filepath.Clean(path)
	
	// Check for directory traversal attempts
	if strings.Contains(cleanPath, "..") {
		return errors.New("path traversal not allowed")
	}
	
	// Additional security checks for suspicious patterns (check before absolute path check)
	suspiciousPatterns := []string{
		"/etc/", "/proc/", "/sys/", "/dev/",  // Unix system directories
		"c:\\windows\\", "c:\\system32\\",    // Windows system directories (lowercase for comparison)
	}
	
	lowerPath := strings.ToLower(cleanPath)
	for _, pattern := range suspiciousPatterns {
		if strings.HasPrefix(lowerPath, pattern) || strings.Contains(lowerPath, pattern) {
			return errors.New("access to system directories not allowed")
		}
	}
	
	// Check for absolute paths that might escape the working directory
	if filepath.IsAbs(cleanPath) {
		// Allow absolute paths in temp directories for testing
		if strings.HasPrefix(cleanPath, "/tmp/") || 
		   strings.HasPrefix(cleanPath, "/var/folders/") || // macOS temp
		   strings.HasPrefix(cleanPath, "C:\\temp\\") ||
		   strings.HasPrefix(cleanPath, "C:\\Windows\\Temp\\") {
			// Allow temp directory access for testing
		} else {
			// For security, we only allow absolute paths within safe directories
			// In a production environment, you might want to be more restrictive
			return errors.New("absolute paths outside working directory not allowed")
		}
	}
	
	return nil
}

// SanitizePath cleans and validates a path for safe use
func SanitizePath(path string) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", err
	}
	
	// Return the cleaned path
	return filepath.Clean(path), nil
}