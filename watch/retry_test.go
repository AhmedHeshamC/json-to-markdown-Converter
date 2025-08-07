package watch

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()
	
	if config.MaxRetries != 3 {
		t.Errorf("Expected MaxRetries to be 3, got %d", config.MaxRetries)
	}
	
	if config.InitialDelay != 100*time.Millisecond {
		t.Errorf("Expected InitialDelay to be 100ms, got %v", config.InitialDelay)
	}
	
	if config.MaxDelay != 30*time.Second {
		t.Errorf("Expected MaxDelay to be 30s, got %v", config.MaxDelay)
	}
	
	if config.BackoffFactor != 2.0 {
		t.Errorf("Expected BackoffFactor to be 2.0, got %f", config.BackoffFactor)
	}
	
	if !config.JitterEnabled {
		t.Error("Expected JitterEnabled to be true")
	}
	
	expectedCategories := []ErrorCategory{FileSystemError, ResourceError, WatchSystemError}
	if len(config.RetryableErrors) != len(expectedCategories) {
		t.Errorf("Expected %d retryable error categories, got %d", len(expectedCategories), len(config.RetryableErrors))
	}
}

func TestRetryManager_Execute_Success(t *testing.T) {
	manager := NewDefaultRetryManager()
	ctx := context.Background()
	
	callCount := 0
	operation := func() error {
		callCount++
		return nil // Success on first try
	}
	
	err := manager.Execute(ctx, operation)
	
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if callCount != 1 {
		t.Errorf("Expected operation to be called once, got %d", callCount)
	}
}

func TestRetryManager_Execute_SuccessAfterRetries(t *testing.T) {
	manager := NewDefaultRetryManager()
	ctx := context.Background()
	
	callCount := 0
	operation := func() error {
		callCount++
		if callCount < 3 {
			return NewFileSystemError("test", "/test/file.json", "temporary failure", errors.New("temp error"))
		}
		return nil // Success on third try
	}
	
	err := manager.Execute(ctx, operation)
	
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if callCount != 3 {
		t.Errorf("Expected operation to be called 3 times, got %d", callCount)
	}
}

func TestRetryManager_Execute_NonRetryableError(t *testing.T) {
	manager := NewDefaultRetryManager()
	ctx := context.Background()
	
	callCount := 0
	operation := func() error {
		callCount++
		return NewConfigurationError("invalid config", errors.New("config error"))
	}
	
	err := manager.Execute(ctx, operation)
	
	if err == nil {
		t.Error("Expected error, got nil")
	}
	
	if callCount != 1 {
		t.Errorf("Expected operation to be called once, got %d", callCount)
	}
}

func TestRetryManager_Execute_MaxRetriesExceeded(t *testing.T) {
	config := DefaultRetryConfig()
	config.MaxRetries = 2
	config.InitialDelay = 1 * time.Millisecond // Speed up test
	manager := NewRetryManager(config)
	ctx := context.Background()
	
	callCount := 0
	operation := func() error {
		callCount++
		return NewFileSystemError("test", "/test/file.json", "persistent failure", errors.New("persistent error"))
	}
	
	err := manager.Execute(ctx, operation)
	
	if err == nil {
		t.Error("Expected error, got nil")
	}
	
	expectedCalls := config.MaxRetries + 1 // Initial attempt + retries
	if callCount != expectedCalls {
		t.Errorf("Expected operation to be called %d times, got %d", expectedCalls, callCount)
	}
}

func TestRetryManager_Execute_ContextCancellation(t *testing.T) {
	manager := NewDefaultRetryManager()
	ctx, cancel := context.WithCancel(context.Background())
	
	callCount := 0
	operation := func() error {
		callCount++
		if callCount == 1 {
			cancel() // Cancel context after first call
		}
		return NewFileSystemError("test", "/test/file.json", "failure", errors.New("error"))
	}
	
	err := manager.Execute(ctx, operation)
	
	if err == nil {
		t.Error("Expected error, got nil")
	}
	
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Expected context cancellation error, got %v", err)
	}
}

func TestRetryManager_ExecuteWithCallback(t *testing.T) {
	manager := NewDefaultRetryManager()
	ctx := context.Background()
	
	var retryContexts []RetryContext
	callback := func(retryCtx RetryContext) {
		retryContexts = append(retryContexts, retryCtx)
	}
	
	callCount := 0
	operation := func() error {
		callCount++
		if callCount < 3 {
			return NewFileSystemError("test", "/test/file.json", "temporary failure", errors.New("temp error"))
		}
		return nil
	}
	
	err := manager.ExecuteWithCallback(ctx, operation, callback)
	
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Should have callbacks for all attempts (0, 1, 2)
	if len(retryContexts) != 3 {
		t.Errorf("Expected 3 retry callbacks, got %d", len(retryContexts))
	}
	
	// Check retry context values
	for i, ctx := range retryContexts {
		expectedAttempt := i
		if ctx.Attempt != expectedAttempt {
			t.Errorf("Expected attempt %d, got %d", expectedAttempt, ctx.Attempt)
		}
		
		// Only attempts after the first should have LastError set
		if i > 0 && ctx.LastError == nil {
			t.Error("Expected LastError to be set in retry context for attempt > 0")
		}
	}
}

func TestRetryManager_isRetryable(t *testing.T) {
	manager := NewDefaultRetryManager()
	
	tests := []struct {
		name      string
		error     error
		retryable bool
	}{
		{
			name:      "retryable watch error",
			error:     NewFileSystemError("test", "/test/file.json", "temp failure", errors.New("temp error")),
			retryable: true,
		},
		{
			name:      "non-retryable watch error",
			error:     NewConfigurationError("invalid config", errors.New("config error")),
			retryable: false,
		},
		{
			name:      "retryable basic error",
			error:     errors.New("connection timeout"),
			retryable: true,
		},
		{
			name:      "non-retryable basic error",
			error:     errors.New("invalid argument"),
			retryable: false,
		},
		{
			name:      "nil error",
			error:     nil,
			retryable: false,
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := manager.isRetryable(test.error)
			if result != test.retryable {
				t.Errorf("Expected isRetryable to return %v, got %v", test.retryable, result)
			}
		})
	}
}

func TestRetryManager_calculateDelay(t *testing.T) {
	config := RetryConfig{
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      5 * time.Second,
		BackoffFactor: 2.0,
		JitterEnabled: false, // Disable jitter for predictable testing
	}
	manager := NewRetryManager(config)
	
	tests := []struct {
		attempt      int
		expectedMin  time.Duration
		expectedMax  time.Duration
	}{
		{0, 100 * time.Millisecond, 100 * time.Millisecond},
		{1, 200 * time.Millisecond, 200 * time.Millisecond},
		{2, 400 * time.Millisecond, 400 * time.Millisecond},
		{3, 800 * time.Millisecond, 800 * time.Millisecond},
		{10, 5 * time.Second, 5 * time.Second}, // Should be capped at MaxDelay
	}
	
	for _, test := range tests {
		t.Run(string(rune(test.attempt)), func(t *testing.T) {
			delay := manager.calculateDelay(test.attempt)
			
			if delay < test.expectedMin || delay > test.expectedMax {
				t.Errorf("Expected delay between %v and %v, got %v", test.expectedMin, test.expectedMax, delay)
			}
		})
	}
}

func TestRetryManager_calculateDelay_WithJitter(t *testing.T) {
	config := RetryConfig{
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      5 * time.Second,
		BackoffFactor: 2.0,
		JitterEnabled: true,
	}
	manager := NewRetryManager(config)
	
	// Test that jitter adds variability
	delays := make([]time.Duration, 10)
	for i := 0; i < 10; i++ {
		delays[i] = manager.calculateDelay(1) // Second attempt
	}
	
	// Check that not all delays are the same (jitter should add variability)
	allSame := true
	for i := 1; i < len(delays); i++ {
		if delays[i] != delays[0] {
			allSame = false
			break
		}
	}
	
	if allSame {
		t.Error("Expected jitter to add variability to delays, but all delays were the same")
	}
	
	// Check that all delays are within reasonable bounds (base delay + 25% jitter)
	baseDelay := 200 * time.Millisecond // 100ms * 2^1
	minExpected := baseDelay
	maxExpected := baseDelay + time.Duration(float64(baseDelay)*0.25)
	
	for i, delay := range delays {
		if delay < minExpected || delay > maxExpected {
			t.Errorf("Delay %d (%v) is outside expected range [%v, %v]", i, delay, minExpected, maxExpected)
		}
	}
}

func TestRetryableTask_Execute(t *testing.T) {
	callCount := 0
	operation := func() error {
		callCount++
		if callCount < 2 {
			return NewFileSystemError("test", "/test/file.json", "temp failure", errors.New("temp error"))
		}
		return nil
	}
	
	var retryCallbacks []RetryContext
	var successDuration time.Duration
	var failureError error
	
	task := NewRetryableTask("test-task", operation).
		WithRetryCallback(func(ctx RetryContext) {
			retryCallbacks = append(retryCallbacks, ctx)
		}).
		WithSuccessCallback(func(duration time.Duration) {
			successDuration = duration
		}).
		WithFailureCallback(func(err error, attempts int) {
			failureError = err
		})
	
	ctx := context.Background()
	err := task.Execute(ctx)
	
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if callCount != 2 {
		t.Errorf("Expected operation to be called 2 times, got %d", callCount)
	}
	
	if len(retryCallbacks) != 1 {
		t.Errorf("Expected 1 retry callback, got %d", len(retryCallbacks))
	}
	
	if successDuration == 0 {
		t.Error("Expected success callback to be called with duration")
	}
	
	if failureError != nil {
		t.Errorf("Expected no failure callback, but got error: %v", failureError)
	}
}

func TestRetryableTask_Execute_Failure(t *testing.T) {
	operation := func() error {
		return NewConfigurationError("invalid config", errors.New("config error"))
	}
	
	var failureError error
	var failureAttempts int
	
	task := NewRetryableTask("test-task", operation).
		WithFailureCallback(func(err error, attempts int) {
			failureError = err
			failureAttempts = attempts
		})
	
	ctx := context.Background()
	err := task.Execute(ctx)
	
	if err == nil {
		t.Error("Expected error, got nil")
	}
	
	if failureError == nil {
		t.Error("Expected failure callback to be called")
	}
	
	if failureAttempts != 4 { // MaxRetries (3) + 1 initial attempt
		t.Errorf("Expected 4 failure attempts, got %d", failureAttempts)
	}
}

func TestContainsString(t *testing.T) {
	tests := []struct {
		s        string
		substr   string
		expected bool
	}{
		{"hello world", "world", true},
		{"hello world", "hello", true},
		{"hello world", "lo wo", true},
		{"hello world", "xyz", false},
		{"", "test", false},
		{"test", "", true},
		{"", "", true},
	}
	
	for _, test := range tests {
		t.Run(test.s+"_"+test.substr, func(t *testing.T) {
			result := containsString(test.s, test.substr)
			if result != test.expected {
				t.Errorf("Expected containsString('%s', '%s') to return %v, got %v", test.s, test.substr, test.expected, result)
			}
		})
	}
}