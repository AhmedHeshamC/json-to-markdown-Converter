package watch

import (
	"errors"
	"path/filepath"
	"strings"
)

// PatternFilter handles file pattern matching for watch mode
type PatternFilter struct {
	patterns []string
}

// NewPatternFilter creates a new PatternFilter with the given patterns
func NewPatternFilter(patterns []string) *PatternFilter {
	return &PatternFilter{
		patterns: patterns,
	}
}

// NewPatternFilterWithValidation creates a new PatternFilter with pattern validation
func NewPatternFilterWithValidation(patterns []string) (*PatternFilter, error) {
	if err := validatePatterns(patterns); err != nil {
		return nil, err
	}
	
	return &PatternFilter{
		patterns: patterns,
	}, nil
}

// MatchesPattern checks if a file path matches any of the configured patterns
// Returns true if patterns is empty/nil (matches all) or if any pattern matches
func (pf *PatternFilter) MatchesPattern(filePath string) bool {
	// If no patterns are specified, match all files
	if len(pf.patterns) == 0 {
		return true
	}
	
	// Clean the file path for consistent matching
	cleanPath := filepath.Clean(filePath)
	filename := filepath.Base(cleanPath)
	
	// Check each pattern (OR logic)
	for _, pattern := range pf.patterns {
		if pf.matchesSinglePattern(pattern, filename, cleanPath) {
			return true
		}
	}
	
	return false
}

// matchesSinglePattern checks if a file matches a single pattern using various strategies
func (pf *PatternFilter) matchesSinglePattern(pattern, filename, fullPath string) bool {
	// Clean the pattern for consistent matching
	cleanPattern := filepath.Clean(pattern)
	
	// Strategy 1: Direct filename matching (most common case)
	if matched, err := filepath.Match(cleanPattern, filename); err == nil && matched {
		return true
	}
	
	// Strategy 2: Case-insensitive filename matching
	if matched, err := filepath.Match(strings.ToLower(cleanPattern), strings.ToLower(filename)); err == nil && matched {
		return true
	}
	
	// Strategy 3: Full path matching for patterns with path separators
	if strings.Contains(cleanPattern, "/") || strings.Contains(cleanPattern, "\\") {
		// Normalize path separators for cross-platform compatibility
		normalizedPattern := normalizePathSeparators(cleanPattern)
		normalizedPath := normalizePathSeparators(fullPath)
		
		if matched, err := filepath.Match(normalizedPattern, normalizedPath); err == nil && matched {
			return true
		}
		
		// Also try matching against path suffix (for patterns like "src/*.json")
		if pf.matchesPathSuffix(normalizedPattern, normalizedPath) {
			return true
		}
	}
	
	// Strategy 4: Double-star (**) pattern matching for recursive paths
	if strings.Contains(cleanPattern, "**") {
		if pf.matchesDoubleStarPattern(cleanPattern, fullPath) {
			return true
		}
	}
	
	return false
}

// normalizePathSeparators converts all path separators to forward slashes for consistent matching
func normalizePathSeparators(path string) string {
	// Replace backslashes with forward slashes
	normalized := strings.ReplaceAll(path, "\\", "/")
	return normalized
}

// matchesPathSuffix checks if a path suffix matches the pattern
func (pf *PatternFilter) matchesPathSuffix(pattern, path string) bool {
	// Split pattern and path into components using filepath.Split for cross-platform compatibility
	patternParts := splitPath(pattern)
	pathParts := splitPath(path)
	
	// If pattern has more parts than path, it can't match
	if len(patternParts) > len(pathParts) {
		return false
	}
	
	// Check if the last N parts of the path match the pattern
	pathSuffix := pathParts[len(pathParts)-len(patternParts):]
	
	for i, patternPart := range patternParts {
		if matched, err := filepath.Match(patternPart, pathSuffix[i]); err != nil || !matched {
			return false
		}
	}
	
	return true
}

// splitPath splits a path into components, handling both Unix and Windows separators
func splitPath(path string) []string {
	// Normalize to forward slashes first
	normalized := normalizePathSeparators(path)
	// Split on forward slashes
	parts := strings.Split(normalized, "/")
	
	// Filter out empty parts
	var result []string
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	
	return result
}

// matchesDoubleStarPattern handles ** wildcard patterns for recursive matching
func (pf *PatternFilter) matchesDoubleStarPattern(pattern, path string) bool {
	// Normalize path separators
	normalizedPattern := normalizePathSeparators(pattern)
	normalizedPath := normalizePathSeparators(path)
	
	// Split on ** to get prefix and suffix
	parts := strings.Split(normalizedPattern, "**")
	if len(parts) != 2 {
		// Invalid ** pattern, fall back to regular matching
		if matched, err := filepath.Match(normalizedPattern, normalizedPath); err == nil {
			return matched
		}
		return false
	}
	
	prefix := strings.TrimSuffix(parts[0], "/")
	suffix := strings.TrimPrefix(parts[1], "/")
	
	// Check prefix match
	if prefix != "" {
		if !strings.HasPrefix(normalizedPath, prefix) {
			return false
		}
		// Remove prefix from path for suffix checking
		normalizedPath = strings.TrimPrefix(normalizedPath, prefix)
		normalizedPath = strings.TrimPrefix(normalizedPath, "/")
	}
	
	// Check suffix match
	if suffix != "" {
		// Find all possible positions where suffix could match
		pathParts := splitPath(normalizedPath)
		suffixParts := splitPath(suffix)
		
		// Try matching suffix at different positions
		for i := 0; i <= len(pathParts)-len(suffixParts); i++ {
			match := true
			for j, suffixPart := range suffixParts {
				if matched, err := filepath.Match(suffixPart, pathParts[i+j]); err != nil || !matched {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
		return false
	}
	
	// If no suffix, ** matches everything after prefix
	return true
}

// GetPatterns returns a copy of the current patterns
func (pf *PatternFilter) GetPatterns() []string {
	patterns := make([]string, len(pf.patterns))
	copy(patterns, pf.patterns)
	return patterns
}

// SetPatterns updates the patterns with validation
func (pf *PatternFilter) SetPatterns(patterns []string) error {
	if err := validatePatterns(patterns); err != nil {
		return err
	}
	
	pf.patterns = patterns
	return nil
}

// AddPattern adds a single pattern with validation
func (pf *PatternFilter) AddPattern(pattern string) error {
	if err := validateSinglePattern(pattern); err != nil {
		return err
	}
	
	// Check for duplicates
	for _, existing := range pf.patterns {
		if existing == pattern {
			return nil // Pattern already exists
		}
	}
	
	pf.patterns = append(pf.patterns, pattern)
	return nil
}

// RemovePattern removes a pattern from the list
func (pf *PatternFilter) RemovePattern(pattern string) {
	for i, existing := range pf.patterns {
		if existing == pattern {
			// Remove pattern by slicing
			pf.patterns = append(pf.patterns[:i], pf.patterns[i+1:]...)
			return
		}
	}
}

// ClearPatterns removes all patterns
func (pf *PatternFilter) ClearPatterns() {
	pf.patterns = nil
}

// validatePatterns validates a list of patterns for security and correctness
func validatePatterns(patterns []string) error {
	if patterns == nil {
		return nil // nil patterns are allowed (matches all)
	}
	
	for _, pattern := range patterns {
		if err := validateSinglePattern(pattern); err != nil {
			return err
		}
	}
	
	return nil
}

// validateSinglePattern validates a single pattern for security and correctness
func validateSinglePattern(pattern string) error {
	// Check for empty pattern
	if pattern == "" {
		return errors.New("pattern cannot be empty")
	}
	
	// Check for null bytes
	if strings.Contains(pattern, "\x00") {
		return errors.New("pattern contains invalid characters")
	}
	
	// Check for directory traversal in patterns
	if strings.Contains(pattern, "..") {
		return errors.New("directory traversal not allowed in patterns")
	}
	
	// Check for absolute paths in patterns (security risk)
	if filepath.IsAbs(pattern) {
		return errors.New("absolute paths not allowed in patterns")
	}
	
	// Check pattern length to prevent resource exhaustion
	if len(pattern) > 256 {
		return errors.New("pattern too long")
	}
	
	// Validate that the pattern is a valid glob pattern
	_, err := filepath.Match(pattern, "test")
	if err != nil {
		return errors.New("invalid glob pattern syntax")
	}
	
	return nil
}