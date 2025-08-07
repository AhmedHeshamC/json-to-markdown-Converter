package watch

import (
	"errors"
	"testing"
	"time"

	"json-to-markdown-converter/converter"
)

func TestWatchModeConverter_NewWatchModeConverter(t *testing.T) {
	baseConverter := converter.NewJsonToMarkdownConverter()
	watchConverter := NewWatchModeConverter(baseConverter, 3)

	if watchConverter == nil {
		t.Error("expected non-nil converter")
	}

	if watchConverter.maxRetries != 3 {
		t.Errorf("expected maxRetries to be 3, got %d", watchConverter.maxRetries)
	}
}

func TestWatchModeConverter_ConvertWithContext(t *testing.T) {
	baseConverter := converter.NewJsonToMarkdownConverter()
	watchConverter := NewWatchModeConverter(baseConverter, 2)

	testData := map[string]interface{}{
		"name": "test",
		"age":  25,
	}

	context := ConversionContext{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Attempt:    1,
		StartTime:  time.Now(),
	}

	result, err := watchConverter.ConvertWithContext(testData, context)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.Success != true {
		t.Error("expected successful conversion")
	}

	if result.Context.InputPath != "test.json" {
		t.Errorf("expected input path 'test.json', got '%s'", result.Context.InputPath)
	}

	if result.Output == "" {
		t.Error("expected non-empty output")
	}
}

func TestWatchModeConverter_ConvertWithRetry(t *testing.T) {
	// Create a mock converter that fails on first attempt
	mockConverter := &mockConverter{
		failCount: 1,
	}
	
	watchConverter := NewWatchModeConverter(mockConverter, 3)

	testData := map[string]interface{}{
		"name": "test",
	}

	context := ConversionContext{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Attempt:    1,
		StartTime:  time.Now(),
	}

	result, err := watchConverter.ConvertWithContext(testData, context)
	if err != nil {
		t.Errorf("unexpected error after retry: %v", err)
	}

	if result.Success != true {
		t.Error("expected successful conversion after retry")
	}

	if result.Context.Attempt != 2 {
		t.Errorf("expected attempt count 2, got %d", result.Context.Attempt)
	}
}

func TestWatchModeConverter_ConvertWithMaxRetriesExceeded(t *testing.T) {
	// Create a mock converter that always fails
	mockConverter := &mockConverter{
		failCount: 10, // More than max retries
	}
	
	watchConverter := NewWatchModeConverter(mockConverter, 2)

	testData := map[string]interface{}{
		"name": "test",
	}

	context := ConversionContext{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Attempt:    1,
		StartTime:  time.Now(),
	}

	result, err := watchConverter.ConvertWithContext(testData, context)
	if err == nil {
		t.Error("expected error when max retries exceeded")
	}

	if result.Success != false {
		t.Error("expected failed conversion")
	}

	if result.Context.Attempt != 3 { // 1 initial + 2 retries
		t.Errorf("expected attempt count 3, got %d", result.Context.Attempt)
	}
}

func TestWatchModeConverter_ProgressTracking(t *testing.T) {
	baseConverter := converter.NewJsonToMarkdownConverter()
	watchConverter := NewWatchModeConverter(baseConverter, 2)

	testData := map[string]interface{}{
		"name": "test",
		"age":  25,
	}

	context := ConversionContext{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Attempt:    1,
		StartTime:  time.Now(),
	}

	result, err := watchConverter.ConvertWithContext(testData, context)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify progress tracking
	if result.Context.EndTime.IsZero() {
		t.Error("expected end time to be set")
	}

	if result.Context.Duration <= 0 {
		t.Error("expected positive duration")
	}

	if result.Context.StartTime.After(result.Context.EndTime) {
		t.Error("start time should be before end time")
	}
}

func TestWatchModeConverter_ErrorContext(t *testing.T) {
	// Create a mock converter that fails
	mockConverter := &mockConverter{
		failCount: 10,
		errorMsg:  "mock conversion error",
	}
	
	watchConverter := NewWatchModeConverter(mockConverter, 1)

	testData := map[string]interface{}{
		"name": "test",
	}

	context := ConversionContext{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Attempt:    1,
		StartTime:  time.Now(),
	}

	result, err := watchConverter.ConvertWithContext(testData, context)
	if err == nil {
		t.Error("expected error")
	}

	if result.Error == nil {
		t.Error("expected error to be captured in result")
	}

	expectedMsg := "conversion failed for test.json after 2 attempts: mock conversion error"
	if err.Error() != expectedMsg {
		t.Errorf("expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}

// mockConverter is a test helper that simulates conversion failures
type mockConverter struct {
	failCount int
	attempts  int
	errorMsg  string
}

func (m *mockConverter) Convert(data interface{}) (string, error) {
	m.attempts++
	if m.attempts <= m.failCount {
		msg := m.errorMsg
		if msg == "" {
			msg = "mock error"
		}
		return "", errors.New(msg)
	}
	return "# Mock Output\n\nConverted successfully", nil
}

func (m *mockConverter) ConvertWithDepth(data interface{}, depth int) (string, error) {
	return m.Convert(data)
}