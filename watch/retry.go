package watch

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// RetryConfig defines the configuration for retry operations
type RetryConfig struct {
	MaxRetries      int           // Maximum number of retry attempts
	InitialDelay    time.Duration // Initial delay before first retry
	MaxDelay        time.Duration // Maximum delay between retries
	BackoffFactor   float64       // Exponential backoff multiplier
	JitterEnabled   bool          // Whether to add random jitter to delays
	RetryableErrors []ErrorCategory // Which error categories should be retried
}

// DefaultRetryConfig returns a sensible default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:    3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      30 * time.Second,
		BackoffFactor: 2.0,
		JitterEnabled: true,
		RetryableErrors: []ErrorCategory{
			FileSystemError,
			ResourceError,
			WatchSystemError,
		},
	}
}

// RetryableOperation represents an operation that can be retried
type RetryableOperation func() error

// RetryContext holds information about the current retry attempt
type RetryContext struct {
	Attempt     int
	TotalDelay  time.Duration
	LastError   error
	StartTime   time.Time
}

// RetryManager handles retry logic with exponential backoff
type RetryManager struct {
	config RetryConfig
}

// NewRetryManager creates a new RetryManager with the specified configuration
func NewRetryManager(config RetryConfig) *RetryManager {
	return &RetryManager{
		config: config,
	}
}

// NewDefaultRetryManager creates a new RetryManager with default configuration
func NewDefaultRetryManager() *RetryManager {
	return NewRetryManager(DefaultRetryConfig())
}

// Execute performs the operation with retry logic
func (rm *RetryManager) Execute(ctx context.Context, operation RetryableOperation) error {
	return rm.ExecuteWithCallback(ctx, operation, nil)
}

// ExecuteWithCallback performs the operation with retry logic and calls the callback on each attempt
func (rm *RetryManager) ExecuteWithCallback(ctx context.Context, operation RetryableOperation, callback func(RetryContext)) error {
	startTime := time.Now()
	var lastError error
	var totalDelay time.Duration
	
	for attempt := 0; attempt <= rm.config.MaxRetries; attempt++ {
		// Create retry context
		retryCtx := RetryContext{
			Attempt:    attempt,
			TotalDelay: totalDelay,
			LastError:  lastError,
			StartTime:  startTime,
		}
		
		// Call callback if provided
		if callback != nil {
			callback(retryCtx)
		}
		
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return fmt.Errorf("operation cancelled: %w", ctx.Err())
		default:
		}
		
		// Execute the operation
		err := operation()
		if err == nil {
			return nil // Success
		}
		
		lastError = err
		
		// Check if this is the last attempt
		if attempt == rm.config.MaxRetries {
			break
		}
		
		// Check if the error is retryable
		if !rm.isRetryable(err) {
			return err // Non-retryable error
		}
		
		// Calculate delay for next attempt
		delay := rm.calculateDelay(attempt)
		totalDelay += delay
		
		// Wait before next attempt
		select {
		case <-ctx.Done():
			return fmt.Errorf("operation cancelled during retry delay: %w", ctx.Err())
		case <-time.After(delay):
			// Continue to next attempt
		}
	}
	
	// All retries exhausted
	return fmt.Errorf("operation failed after %d attempts: %w", rm.config.MaxRetries+1, lastError)
}

// isRetryable determines if an error should be retried
func (rm *RetryManager) isRetryable(err error) bool {
	// Check if it's a WatchError
	if watchErr, ok := err.(*WatchError); ok {
		// Check if the error is marked as retryable
		if !watchErr.IsRetryable() {
			return false
		}
		
		// Check if the error category is in the retryable list
		for _, category := range rm.config.RetryableErrors {
			if watchErr.Category == category {
				return true
			}
		}
		return false
	}
	
	// For non-WatchError types, apply basic heuristics
	return rm.isBasicRetryable(err)
}

// isBasicRetryable applies basic retry heuristics for non-WatchError types
func (rm *RetryManager) isBasicRetryable(err error) bool {
	if err == nil {
		return false
	}
	
	errStr := err.Error()
	
	// Common retryable patterns
	retryablePatterns := []string{
		"connection refused",
		"timeout",
		"temporary failure",
		"resource temporarily unavailable",
		"too many open files",
		"no space left",
	}
	
	for _, pattern := range retryablePatterns {
		if containsString(errStr, pattern) {
			return true
		}
	}
	
	return false
}

// calculateDelay calculates the delay for the next retry attempt
func (rm *RetryManager) calculateDelay(attempt int) time.Duration {
	// Calculate exponential backoff
	delay := float64(rm.config.InitialDelay) * math.Pow(rm.config.BackoffFactor, float64(attempt))
	
	// Apply maximum delay limit
	if delay > float64(rm.config.MaxDelay) {
		delay = float64(rm.config.MaxDelay)
	}
	
	// Add jitter if enabled
	if rm.config.JitterEnabled {
		// Add up to 25% jitter
		jitter := delay * 0.25 * rand.Float64()
		delay += jitter
	}
	
	return time.Duration(delay)
}

// containsString checks if a string contains a substring (case-insensitive)
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
		    (len(s) > len(substr) && 
		     (s[:len(substr)] == substr || 
		      s[len(s)-len(substr):] == substr || 
		      containsSubstring(s, substr))))
}

// containsSubstring performs case-insensitive substring search
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// RetryableTask represents a task that can be retried with context
type RetryableTask struct {
	Name        string
	Operation   RetryableOperation
	Config      RetryConfig
	OnRetry     func(RetryContext)
	OnSuccess   func(time.Duration)
	OnFailure   func(error, int)
}

// Execute executes the retryable task
func (rt *RetryableTask) Execute(ctx context.Context) error {
	manager := NewRetryManager(rt.Config)
	
	startTime := time.Now()
	
	err := manager.ExecuteWithCallback(ctx, rt.Operation, func(retryCtx RetryContext) {
		if rt.OnRetry != nil && retryCtx.Attempt > 0 {
			rt.OnRetry(retryCtx)
		}
	})
	
	duration := time.Since(startTime)
	
	if err != nil {
		if rt.OnFailure != nil {
			attempts := rt.Config.MaxRetries + 1
			rt.OnFailure(err, attempts)
		}
		return err
	}
	
	if rt.OnSuccess != nil {
		rt.OnSuccess(duration)
	}
	
	return nil
}

// NewRetryableTask creates a new RetryableTask with the specified parameters
func NewRetryableTask(name string, operation RetryableOperation) *RetryableTask {
	return &RetryableTask{
		Name:      name,
		Operation: operation,
		Config:    DefaultRetryConfig(),
	}
}

// WithConfig sets the retry configuration for the task
func (rt *RetryableTask) WithConfig(config RetryConfig) *RetryableTask {
	rt.Config = config
	return rt
}

// WithRetryCallback sets the callback function called on each retry attempt
func (rt *RetryableTask) WithRetryCallback(callback func(RetryContext)) *RetryableTask {
	rt.OnRetry = callback
	return rt
}

// WithSuccessCallback sets the callback function called on successful completion
func (rt *RetryableTask) WithSuccessCallback(callback func(time.Duration)) *RetryableTask {
	rt.OnSuccess = callback
	return rt
}

// WithFailureCallback sets the callback function called on final failure
func (rt *RetryableTask) WithFailureCallback(callback func(error, int)) *RetryableTask {
	rt.OnFailure = callback
	return rt
}