package watch

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNewStatisticsTracker(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	
	tracker := NewStatisticsTracker(logger)
	if tracker == nil {
		t.Fatal("NewStatisticsTracker() returned nil")
	}
	
	// Test that tracker implements StatisticsTracker interface
	var _ StatisticsTracker = tracker
}

func TestStatisticsTracker_IncrementProcessedFiles(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Initial count should be 0
	stats := tracker.GetStatistics()
	if stats.ProcessedFiles != 0 {
		t.Errorf("Expected initial processed files to be 0, got %d", stats.ProcessedFiles)
	}
	
	// Increment and verify
	tracker.IncrementProcessedFiles()
	stats = tracker.GetStatistics()
	if stats.ProcessedFiles != 1 {
		t.Errorf("Expected processed files to be 1, got %d", stats.ProcessedFiles)
	}
	
	// Increment again
	tracker.IncrementProcessedFiles()
	stats = tracker.GetStatistics()
	if stats.ProcessedFiles != 2 {
		t.Errorf("Expected processed files to be 2, got %d", stats.ProcessedFiles)
	}
}

func TestStatisticsTracker_IncrementErrors(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Initial count should be 0
	stats := tracker.GetStatistics()
	if stats.ErrorCount != 0 {
		t.Errorf("Expected initial error count to be 0, got %d", stats.ErrorCount)
	}
	
	// Increment and verify
	tracker.IncrementErrors()
	stats = tracker.GetStatistics()
	if stats.ErrorCount != 1 {
		t.Errorf("Expected error count to be 1, got %d", stats.ErrorCount)
	}
}

func TestStatisticsTracker_UpdateLastActivity(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Initial last activity should be zero
	stats := tracker.GetStatistics()
	if !stats.LastActivity.IsZero() {
		t.Error("Expected initial last activity to be zero")
	}
	
	// Update last activity
	before := time.Now()
	tracker.UpdateLastActivity()
	after := time.Now()
	
	stats = tracker.GetStatistics()
	if stats.LastActivity.Before(before) || stats.LastActivity.After(after) {
		t.Errorf("Last activity %v not within expected range [%v, %v]", stats.LastActivity, before, after)
	}
}

func TestStatisticsTracker_SetInProgressTasks(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Initial count should be 0
	stats := tracker.GetStatistics()
	if stats.InProgressTasks != 0 {
		t.Errorf("Expected initial in-progress tasks to be 0, got %d", stats.InProgressTasks)
	}
	
	// Set in-progress tasks
	tracker.SetInProgressTasks(3)
	stats = tracker.GetStatistics()
	if stats.InProgressTasks != 3 {
		t.Errorf("Expected in-progress tasks to be 3, got %d", stats.InProgressTasks)
	}
}

func TestStatisticsTracker_ReportProgress(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Set some statistics
	tracker.IncrementProcessedFiles()
	tracker.IncrementProcessedFiles()
	tracker.IncrementErrors()
	tracker.SetInProgressTasks(2)
	
	// Report progress
	tracker.ReportProgress()
	
	output := buf.String()
	
	// Should contain progress information
	if !strings.Contains(output, "Progress update") {
		t.Errorf("Expected progress update message, got: %s", output)
	}
	
	// Should contain statistics
	if !strings.Contains(output, "2 files processed") {
		t.Errorf("Expected processed files count, got: %s", output)
	}
	if !strings.Contains(output, "1 errors") {
		t.Errorf("Expected error count, got: %s", output)
	}
	if !strings.Contains(output, "2 tasks in progress") {
		t.Errorf("Expected in-progress tasks count, got: %s", output)
	}
}

func TestStatisticsTracker_ReportProgressQuietMode(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Quiet mode
	tracker := NewStatisticsTracker(logger)
	
	tracker.IncrementProcessedFiles()
	tracker.ReportProgress()
	
	output := buf.String()
	
	// Should not produce output in quiet mode
	if len(output) > 0 {
		t.Errorf("Expected no output in quiet mode, got: %s", output)
	}
}

func TestStatisticsTracker_GetShutdownSummary(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Set up some statistics
	tracker.IncrementProcessedFiles()
	tracker.IncrementProcessedFiles()
	tracker.IncrementProcessedFiles()
	tracker.IncrementErrors()
	
	// Simulate some runtime
	time.Sleep(10 * time.Millisecond)
	
	summary := tracker.GetShutdownSummary()
	
	// Verify summary content
	if summary.ProcessedFiles != 3 {
		t.Errorf("Expected 3 processed files in summary, got %d", summary.ProcessedFiles)
	}
	if summary.ErrorCount != 1 {
		t.Errorf("Expected 1 error in summary, got %d", summary.ErrorCount)
	}
	if summary.TotalRuntime <= 0 {
		t.Errorf("Expected positive runtime, got %v", summary.TotalRuntime)
	}
	if summary.StartTime.IsZero() {
		t.Error("Expected start time to be set")
	}
}

func TestStatisticsTracker_DisplayShutdownSummary(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Set up some statistics
	tracker.IncrementProcessedFiles()
	tracker.IncrementProcessedFiles()
	tracker.IncrementErrors()
	
	// Display shutdown summary
	tracker.DisplayShutdownSummary()
	
	output := buf.String()
	
	// Should contain shutdown summary
	if !strings.Contains(output, "Watch session summary") {
		t.Errorf("Expected shutdown summary message, got: %s", output)
	}
	
	// Should contain statistics
	if !strings.Contains(output, "2 files processed") {
		t.Errorf("Expected processed files count, got: %s", output)
	}
	if !strings.Contains(output, "1 errors") {
		t.Errorf("Expected error count, got: %s", output)
	}
	if !strings.Contains(output, "Total runtime") {
		t.Errorf("Expected runtime information, got: %s", output)
	}
}

func TestStatisticsTracker_DisplayShutdownSummaryQuietMode(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, true) // Quiet mode
	tracker := NewStatisticsTracker(logger)
	
	tracker.IncrementProcessedFiles()
	tracker.DisplayShutdownSummary()
	
	output := buf.String()
	
	// Should still display summary even in quiet mode (important information)
	if !strings.Contains(output, "Watch session summary") {
		t.Errorf("Expected shutdown summary even in quiet mode, got: %s", output)
	}
}

func TestStatisticsTracker_PeriodicReporting(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Start periodic reporting with short interval for testing
	interval := 50 * time.Millisecond
	tracker.StartPeriodicReporting(interval)
	
	// Add some activity
	tracker.IncrementProcessedFiles()
	
	// Wait for at least one report
	time.Sleep(100 * time.Millisecond)
	
	// Stop periodic reporting
	tracker.StopPeriodicReporting()
	
	output := buf.String()
	
	// Should contain at least one progress report
	if !strings.Contains(output, "Progress update") {
		t.Errorf("Expected periodic progress update, got: %s", output)
	}
}

func TestStatisticsTracker_PeriodicReportingStop(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Start and immediately stop periodic reporting
	tracker.StartPeriodicReporting(10 * time.Millisecond)
	tracker.StopPeriodicReporting()
	
	// Clear buffer
	buf.Reset()
	
	// Wait a bit to ensure no more reports are generated
	time.Sleep(50 * time.Millisecond)
	
	output := buf.String()
	
	// Should not contain any progress reports after stopping
	if strings.Contains(output, "Progress update") {
		t.Errorf("Expected no progress updates after stopping, got: %s", output)
	}
}

func TestStatisticsTracker_ConcurrentAccess(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, INFO, false)
	tracker := NewStatisticsTracker(logger)
	
	// Test concurrent access to statistics
	done := make(chan bool, 2)
	
	// Goroutine 1: Increment processed files
	go func() {
		for i := 0; i < 100; i++ {
			tracker.IncrementProcessedFiles()
		}
		done <- true
	}()
	
	// Goroutine 2: Increment errors
	go func() {
		for i := 0; i < 50; i++ {
			tracker.IncrementErrors()
		}
		done <- true
	}()
	
	// Wait for both goroutines to complete
	<-done
	<-done
	
	// Verify final counts
	stats := tracker.GetStatistics()
	if stats.ProcessedFiles != 100 {
		t.Errorf("Expected 100 processed files, got %d", stats.ProcessedFiles)
	}
	if stats.ErrorCount != 50 {
		t.Errorf("Expected 50 errors, got %d", stats.ErrorCount)
	}
}