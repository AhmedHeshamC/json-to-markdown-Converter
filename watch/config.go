package watch

import (
	"errors"
	"time"
)

// DefaultConfig returns a WatchConfig with sensible defaults
func DefaultConfig() WatchConfig {
	return WatchConfig{
		DebounceDelay: 500 * time.Millisecond,
		MaxConcurrent: 4,
		Quiet:         false,
		Recursive:     false,
	}
}

// ValidateConfig validates a watch configuration
func ValidateConfig(config WatchConfig) error {
	if len(config.Paths) == 0 {
		return errors.New("no paths specified for watching")
	}
	
	if config.DebounceDelay < 0 {
		return errors.New("debounce delay cannot be negative")
	}
	
	if config.MaxConcurrent < 0 {
		return errors.New("max concurrent cannot be negative")
	}
	
	return nil
}

// ApplyDefaults applies default values to a configuration
func ApplyDefaults(config WatchConfig) WatchConfig {
	defaults := DefaultConfig()
	
	if config.DebounceDelay == 0 {
		config.DebounceDelay = defaults.DebounceDelay
	}
	if config.MaxConcurrent == 0 {
		config.MaxConcurrent = defaults.MaxConcurrent
	}
	
	return config
}