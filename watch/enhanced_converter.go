package watch

import (
	"fmt"
	"time"

	"json-to-markdown-converter/converter"
)

// ConversionContext provides context for watch mode conversion operations
type ConversionContext struct {
	InputPath  string
	OutputPath string
	Attempt    int
	StartTime  time.Time
	EndTime    time.Time
	Duration   time.Duration
}

// ConversionResult represents the result of a watch mode conversion
type ConversionResult struct {
	Success bool
	Output  string
	Context ConversionContext
	Error   error
}

// WatchModeConverter enhances the base converter with watch mode specific features
type WatchModeConverter struct {
	baseConverter converter.JsonToMarkdownConverter
	maxRetries    int
}

// NewWatchModeConverter creates a new watch mode converter with retry logic
func NewWatchModeConverter(baseConverter converter.JsonToMarkdownConverter, maxRetries int) *WatchModeConverter {
	if maxRetries < 0 {
		maxRetries = 0
	}

	return &WatchModeConverter{
		baseConverter: baseConverter,
		maxRetries:    maxRetries,
	}
}

// ConvertWithContext performs conversion with enhanced error handling and progress tracking
func (wmc *WatchModeConverter) ConvertWithContext(data interface{}, context ConversionContext) (ConversionResult, error) {
	// Initialize context if needed
	if context.StartTime.IsZero() {
		context.StartTime = time.Now()
	}
	if context.Attempt == 0 {
		context.Attempt = 1
	}

	var lastError error
	maxAttempts := 1 + wmc.maxRetries // Initial attempt + retries
	
	// Attempt conversion with retry logic
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		context.Attempt = attempt
		
		// Attempt conversion
		output, err := wmc.baseConverter.Convert(data)
		
		if err == nil {
			// Success - record timing and return result
			context.EndTime = time.Now()
			context.Duration = context.EndTime.Sub(context.StartTime)
			
			return ConversionResult{
				Success: true,
				Output:  output,
				Context: context,
				Error:   nil,
			}, nil
		}
		
		// Store the error for potential retry
		lastError = err
		
		// If this isn't the last attempt, add a small delay before retry
		if attempt < maxAttempts {
			time.Sleep(10 * time.Millisecond)
		}
	}
	
	// All attempts failed - record timing and return failure
	context.EndTime = time.Now()
	context.Duration = context.EndTime.Sub(context.StartTime)
	
	// Create enhanced error with context
	enhancedError := fmt.Errorf("conversion failed for %s after %d attempts: %w", 
		context.InputPath, context.Attempt, lastError)
	
	return ConversionResult{
		Success: false,
		Output:  "",
		Context: context,
		Error:   enhancedError,
	}, enhancedError
}

// Convert provides a simple interface that wraps ConvertWithContext
func (wmc *WatchModeConverter) Convert(data interface{}, inputPath, outputPath string) (ConversionResult, error) {
	context := ConversionContext{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Attempt:    1,
		StartTime:  time.Now(),
	}
	
	return wmc.ConvertWithContext(data, context)
}

// GetMaxRetries returns the maximum number of retries configured
func (wmc *WatchModeConverter) GetMaxRetries() int {
	return wmc.maxRetries
}

// SetMaxRetries updates the maximum number of retries
func (wmc *WatchModeConverter) SetMaxRetries(maxRetries int) {
	if maxRetries < 0 {
		maxRetries = 0
	}
	wmc.maxRetries = maxRetries
}