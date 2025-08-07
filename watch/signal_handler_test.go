package watch

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func TestSignalHandler_NewSignalHandler(t *testing.T) {
	handler := NewSignalHandler()
	
	if handler == nil {
		t.Fatal("NewSignalHandler() returned nil")
	}
	
	// Verify initial state
	if handler.IsShuttingDown() {
		t.Error("New signal handler should not be in shutdown state")
	}
}

func TestSignalHandler_RegisterShutdownCallback(t *testing.T) {
	handler := NewSignalHandler()
	
	callbackCalled := false
	callback := func() error {
		callbackCalled = true
		return nil
	}
	
	handler.RegisterShutdownCallback(callback)
	
	// Trigger shutdown manually for testing
	handler.triggerShutdown()
	
	// Give some time for callback to execute
	time.Sleep(10 * time.Millisecond)
	
	if !callbackCalled {
		t.Error("Shutdown callback was not called")
	}
	
	if !handler.IsShuttingDown() {
		t.Error("Handler should be in shutdown state after triggering shutdown")
	}
}

func TestSignalHandler_MultipleCallbacks(t *testing.T) {
	handler := NewSignalHandler()
	
	callback1Called := false
	callback2Called := false
	
	callback1 := func() error {
		callback1Called = true
		return nil
	}
	
	callback2 := func() error {
		callback2Called = true
		return nil
	}
	
	handler.RegisterShutdownCallback(callback1)
	handler.RegisterShutdownCallback(callback2)
	
	// Trigger shutdown manually for testing
	handler.triggerShutdown()
	
	// Give some time for callbacks to execute
	time.Sleep(10 * time.Millisecond)
	
	if !callback1Called {
		t.Error("First shutdown callback was not called")
	}
	
	if !callback2Called {
		t.Error("Second shutdown callback was not called")
	}
}

func TestSignalHandler_WaitForShutdown(t *testing.T) {
	handler := NewSignalHandler()
	
	// Start waiting in a goroutine
	done := make(chan bool)
	go func() {
		handler.WaitForShutdown()
		done <- true
	}()
	
	// Trigger shutdown after a short delay
	go func() {
		time.Sleep(10 * time.Millisecond)
		handler.triggerShutdown()
	}()
	
	// Wait for shutdown to complete with timeout
	select {
	case <-done:
		// Success - shutdown completed
	case <-time.After(100 * time.Millisecond):
		t.Error("WaitForShutdown() did not return after triggering shutdown")
	}
}

func TestSignalHandler_ContextCancellation(t *testing.T) {
	handler := NewSignalHandler()
	
	ctx := handler.Context()
	
	// Context should not be cancelled initially
	select {
	case <-ctx.Done():
		t.Error("Context should not be cancelled initially")
	default:
		// Expected
	}
	
	// Trigger shutdown
	handler.triggerShutdown()
	
	// Context should be cancelled after shutdown
	select {
	case <-ctx.Done():
		// Expected
	case <-time.After(10 * time.Millisecond):
		t.Error("Context should be cancelled after shutdown")
	}
}

func TestSignalHandler_GracefulShutdownTimeout(t *testing.T) {
	handler := NewSignalHandler()
	
	// Register a callback that takes longer than the timeout
	slowCallback := func() error {
		time.Sleep(200 * time.Millisecond)
		return nil
	}
	
	handler.RegisterShutdownCallback(slowCallback)
	
	start := time.Now()
	
	// Trigger shutdown with short timeout
	handler.triggerShutdownWithTimeout(50 * time.Millisecond)
	
	elapsed := time.Since(start)
	
	// Should complete within timeout + small buffer
	if elapsed > 100*time.Millisecond {
		t.Errorf("Shutdown took too long: %v", elapsed)
	}
}

func TestSignalHandler_Statistics(t *testing.T) {
	handler := NewSignalHandler()
	
	// Set some test statistics
	stats := ShutdownStatistics{
		ProcessedFiles:   10,
		ErrorCount:      2,
		StartTime:       time.Now().Add(-5 * time.Minute),
		ShutdownTime:    time.Now(),
		WatchedPaths:    []string{"/path1", "/path2"},
		InProgressTasks: 3,
	}
	
	handler.SetStatistics(stats)
	
	retrievedStats := handler.GetStatistics()
	
	if retrievedStats.ProcessedFiles != stats.ProcessedFiles {
		t.Errorf("Expected ProcessedFiles %d, got %d", stats.ProcessedFiles, retrievedStats.ProcessedFiles)
	}
	
	if retrievedStats.ErrorCount != stats.ErrorCount {
		t.Errorf("Expected ErrorCount %d, got %d", stats.ErrorCount, retrievedStats.ErrorCount)
	}
	
	if len(retrievedStats.WatchedPaths) != len(stats.WatchedPaths) {
		t.Errorf("Expected %d watched paths, got %d", len(stats.WatchedPaths), len(retrievedStats.WatchedPaths))
	}
	
	if retrievedStats.InProgressTasks != stats.InProgressTasks {
		t.Errorf("Expected InProgressTasks %d, got %d", stats.InProgressTasks, retrievedStats.InProgressTasks)
	}
}

// Integration test for actual signal handling (requires manual testing)
func TestSignalHandler_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	handler := NewSignalHandler()
	
	callbackCalled := false
	callback := func() error {
		callbackCalled = true
		return nil
	}
	
	handler.RegisterShutdownCallback(callback)
	
	// Start signal handling
	go handler.Start()
	
	// Send SIGINT signal to self
	go func() {
		time.Sleep(10 * time.Millisecond)
		process, _ := os.FindProcess(os.Getpid())
		process.Signal(syscall.SIGINT)
	}()
	
	// Wait for shutdown
	handler.WaitForShutdown()
	
	if !callbackCalled {
		t.Error("Shutdown callback was not called after SIGINT")
	}
}