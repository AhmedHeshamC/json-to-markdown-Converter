package watch

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestSignalHandling_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create a temporary JSON file for testing
	tmpFile, err := os.CreateTemp("", "test_signal_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write test JSON content
	testJSON := `{"test": "signal handling", "timestamp": "2024-01-01T00:00:00Z"}`
	if _, err := tmpFile.WriteString(testJSON); err != nil {
		t.Fatalf("Failed to write test JSON: %v", err)
	}
	tmpFile.Close()

	// Build the main application
	buildCmd := exec.Command("go", "build", "-o", "test_json2md", "../main.go")
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build application: %v", err)
	}
	defer os.Remove("test_json2md")

	// Start the application in watch mode
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "./test_json2md", "--watch", tmpFile.Name(), "--quiet")
	
	// Start the command
	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start application: %v", err)
	}

	// Give the application time to start up
	time.Sleep(100 * time.Millisecond)

	// Send SIGINT signal to trigger graceful shutdown
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("Failed to send SIGINT: %v", err)
	}

	// Wait for the process to exit
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		// Process should exit cleanly (exit code 0 or signal termination)
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				// Check if it was terminated by signal (which is expected)
				if exitError.ProcessState.Success() || exitError.String() == "signal: interrupt" {
					// This is expected - the process was interrupted by our signal
					t.Logf("Process terminated by signal as expected: %v", err)
				} else {
					t.Errorf("Process exited with unexpected error: %v", err)
				}
			} else {
				t.Errorf("Unexpected error type: %v", err)
			}
		}
	case <-time.After(5 * time.Second):
		// If the process doesn't exit within 5 seconds, kill it
		cmd.Process.Kill()
		t.Error("Process did not exit within timeout after SIGINT")
	}
}

func TestSignalHandling_SIGTERM(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create a temporary JSON file for testing
	tmpFile, err := os.CreateTemp("", "test_sigterm_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write test JSON content
	testJSON := `{"test": "SIGTERM handling", "timestamp": "2024-01-01T00:00:00Z"}`
	if _, err := tmpFile.WriteString(testJSON); err != nil {
		t.Fatalf("Failed to write test JSON: %v", err)
	}
	tmpFile.Close()

	// Build the main application
	buildCmd := exec.Command("go", "build", "-o", "test_json2md_sigterm", "../main.go")
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build application: %v", err)
	}
	defer os.Remove("test_json2md_sigterm")

	// Start the application in watch mode
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "./test_json2md_sigterm", "--watch", tmpFile.Name(), "--quiet")
	
	// Start the command
	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start application: %v", err)
	}

	// Give the application time to start up
	time.Sleep(100 * time.Millisecond)

	// Send SIGTERM signal to trigger graceful shutdown
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("Failed to send SIGTERM: %v", err)
	}

	// Wait for the process to exit
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case err := <-done:
		// Process should exit cleanly (exit code 0 or signal termination)
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				// Check if it was terminated by signal (which is expected)
				if exitError.ProcessState.Success() || exitError.String() == "signal: terminated" {
					// This is expected - the process was terminated by our signal
					t.Logf("Process terminated by SIGTERM as expected: %v", err)
				} else {
					t.Errorf("Process exited with unexpected error: %v", err)
				}
			} else {
				t.Errorf("Unexpected error type: %v", err)
			}
		}
	case <-time.After(5 * time.Second):
		// If the process doesn't exit within 5 seconds, kill it
		cmd.Process.Kill()
		t.Error("Process did not exit within timeout after SIGTERM")
	}
}

func TestWatchManager_GracefulShutdown(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.json")
	if err := os.WriteFile(testFile, []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	// Test the watch manager's graceful shutdown functionality
	manager := NewWatchManager()
	
	config := WatchConfig{
		Paths:         []string{testFile},
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 2,
	}
	
	// Setup graceful shutdown
	signalHandler := manager.SetupGracefulShutdown()
	
	// Start watching
	err := manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	
	// Verify initial state
	if signalHandler.IsShuttingDown() {
		t.Error("Signal handler should not be shutting down initially")
	}
	
	// Trigger shutdown
	go func() {
		time.Sleep(10 * time.Millisecond)
		signalHandler.triggerShutdown()
	}()
	
	// Wait for shutdown
	manager.WaitForShutdown()
	
	// Verify shutdown state
	if !signalHandler.IsShuttingDown() {
		t.Error("Signal handler should be in shutdown state")
	}
	
	// Verify statistics are available
	stats := manager.GetShutdownStatistics()
	if stats.StartTime.IsZero() {
		t.Error("Start time should be set in statistics")
	}
	
	if len(stats.WatchedPaths) == 0 {
		t.Error("Watched paths should be recorded in statistics")
	}
}

func TestWatchManager_ShutdownStatistics(t *testing.T) {
	tmpDir := t.TempDir()
	testFile1 := filepath.Join(tmpDir, "test1.json")
	testFile2 := filepath.Join(tmpDir, "test2.json")
	if err := os.WriteFile(testFile1, []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if err := os.WriteFile(testFile2, []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	manager := NewWatchManager()
	
	config := WatchConfig{
		Paths:         []string{testFile1, testFile2},
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 2,
	}
	
	// Setup graceful shutdown
	signalHandler := manager.SetupGracefulShutdown()
	
	// Start watching
	err := manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	
	// Get statistics
	stats := manager.GetShutdownStatistics()
	
	// Verify statistics content
	if len(stats.WatchedPaths) != 2 {
		t.Errorf("Expected 2 watched paths, got %d", len(stats.WatchedPaths))
	}
	
	expectedPaths := []string{testFile1, testFile2}
	for i, path := range stats.WatchedPaths {
		if path != expectedPaths[i] {
			t.Errorf("Expected path %s, got %s", expectedPaths[i], path)
		}
	}
	
	if stats.StartTime.IsZero() {
		t.Error("Start time should be set")
	}
	
	// Trigger shutdown to test final statistics
	signalHandler.triggerShutdown()
	manager.WaitForShutdown()
	
	finalStats := manager.GetShutdownStatistics()
	if finalStats.TotalRuntime < 0 {
		t.Error("Total runtime should not be negative")
	}
	
	// Verify that shutdown time is set
	if finalStats.ShutdownTime.IsZero() {
		t.Error("Shutdown time should be set after shutdown")
	}
}