package watch

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestEndToEndWatchAndConversion tests the complete watch and conversion flow
func TestEndToEndWatchAndConversion(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create temporary directory for test
	tmpDir := t.TempDir()
	
	// Create test JSON file
	testFile := filepath.Join(tmpDir, "test.json")
	testData := map[string]interface{}{
		"name":    "Test Document",
		"version": "1.0",
		"items":   []string{"item1", "item2"},
	}
	
	jsonData, err := json.MarshalIndent(testData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test data: %v", err)
	}
	
	err = os.WriteFile(testFile, jsonData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")
	err = os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Setup watch configuration
	config := WatchConfig{
		Paths:         []string{testFile},
		OutputDir:     outputDir,
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 2,
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Wait for initial processing
	time.Sleep(200 * time.Millisecond)

	// Modify the file to trigger conversion
	updatedData := map[string]interface{}{
		"name":    "Updated Test Document",
		"version": "2.0",
		"items":   []string{"item1", "item2", "item3"},
	}
	
	updatedJsonData, err := json.MarshalIndent(updatedData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal updated data: %v", err)
	}
	
	err = os.WriteFile(testFile, updatedJsonData, 0644)
	if err != nil {
		t.Fatalf("Failed to update test file: %v", err)
	}

	// Wait for debouncing and processing
	time.Sleep(300 * time.Millisecond)

	// Verify output file exists
	expectedOutputFile := filepath.Join(outputDir, "test.md")
	if _, err := os.Stat(expectedOutputFile); os.IsNotExist(err) {
		t.Errorf("Expected output file %s does not exist", expectedOutputFile)
		return
	}

	// Verify output content
	outputContent, err := os.ReadFile(expectedOutputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	outputStr := string(outputContent)
	if !strings.Contains(outputStr, "Updated Test Document") {
		t.Error("Output file does not contain expected updated content")
	}
	if !strings.Contains(outputStr, "item3") {
		t.Error("Output file does not contain new item")
	}
}

// TestMultiFileWatchingScenario tests watching multiple files simultaneously
func TestMultiFileWatchingScenario(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create multiple test files
	testFiles := []string{"file1.json", "file2.json", "file3.json"}
	for i, filename := range testFiles {
		testFile := filepath.Join(tmpDir, filename)
		testData := map[string]interface{}{
			"id":   i + 1,
			"name": fmt.Sprintf("Test File %d", i+1),
		}
		
		jsonData, err := json.MarshalIndent(testData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal test data for %s: %v", filename, err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write test file %s: %v", filename, err)
		}
	}

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Setup watch configuration for all files
	var watchPaths []string
	for _, filename := range testFiles {
		watchPaths = append(watchPaths, filepath.Join(tmpDir, filename))
	}

	config := WatchConfig{
		Paths:         watchPaths,
		OutputDir:     outputDir,
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 3,
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Wait for initial processing
	time.Sleep(200 * time.Millisecond)

	// Modify all files simultaneously
	for i, filename := range testFiles {
		testFile := filepath.Join(tmpDir, filename)
		updatedData := map[string]interface{}{
			"id":      i + 1,
			"name":    fmt.Sprintf("Updated Test File %d", i+1),
			"updated": true,
		}
		
		jsonData, err := json.MarshalIndent(updatedData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal updated data for %s: %v", filename, err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to update test file %s: %v", filename, err)
		}
	}

	// Wait for debouncing and processing
	time.Sleep(500 * time.Millisecond)

	// Verify all output files exist
	for _, filename := range testFiles {
		expectedOutputFile := filepath.Join(outputDir, strings.Replace(filename, ".json", ".md", 1))
		if _, err := os.Stat(expectedOutputFile); os.IsNotExist(err) {
			t.Errorf("Expected output file %s does not exist", expectedOutputFile)
		}
	}
}

// TestBasicWatchManagerFunctionality tests basic watch manager operations
func TestBasicWatchManagerFunctionality(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "test.json")
	testData := map[string]interface{}{
		"name": "Basic Test",
	}
	
	jsonData, err := json.MarshalIndent(testData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test data: %v", err)
	}
	
	err = os.WriteFile(testFile, jsonData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Setup watch configuration
	config := WatchConfig{
		Paths:         []string{testFile},
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 1,
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Test initial status
	status := manager.GetStatus()
	if status.IsRunning {
		t.Error("Manager should not be running initially")
	}

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}

	// Test running status
	status = manager.GetStatus()
	if !status.IsRunning {
		t.Error("Manager should be running after StartWatching")
	}

	if len(status.WatchedPaths) != 1 {
		t.Errorf("Expected 1 watched path, got %d", len(status.WatchedPaths))
	}

	if status.WatchedPaths[0] != testFile {
		t.Errorf("Expected watched path %s, got %s", testFile, status.WatchedPaths[0])
	}

	// Stop watching
	err = manager.StopWatching()
	if err != nil {
		t.Fatalf("Failed to stop watching: %v", err)
	}

	// Test stopped status
	status = manager.GetStatus()
	if status.IsRunning {
		t.Error("Manager should not be running after StopWatching")
	}
}

// TestWatchConfigValidation tests watch configuration validation
func TestWatchConfigValidation(t *testing.T) {
	manager := NewWatchManager()

	// Test invalid configurations
	invalidConfigs := []WatchConfig{
		{
			// Empty paths
			Paths: []string{},
		},
		{
			// Negative debounce delay
			Paths:         []string{"test.json"},
			DebounceDelay: -1 * time.Second,
		},
		{
			// Negative max concurrent
			Paths:         []string{"test.json"},
			MaxConcurrent: -1,
		},
	}

	for i, config := range invalidConfigs {
		err := manager.StartWatching(config)
		if err == nil {
			t.Errorf("Invalid config %d should have returned error", i)
		}
	}
}

// TestSignalHandlerIntegration tests signal handler integration
func TestSignalHandlerIntegration(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "test.json")
	testData := map[string]interface{}{
		"name": "Signal Test",
	}
	
	jsonData, err := json.MarshalIndent(testData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test data: %v", err)
	}
	
	err = os.WriteFile(testFile, jsonData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Setup watch configuration
	config := WatchConfig{
		Paths:         []string{testFile},
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 1,
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}

	// Setup graceful shutdown
	signalHandler := manager.SetupGracefulShutdown()
	
	if signalHandler == nil {
		t.Error("SetupGracefulShutdown should return a SignalHandler")
	}

	// Test shutdown statistics
	stats := manager.GetShutdownStatistics()
	if stats.StartTime.IsZero() {
		t.Error("Shutdown statistics should have a start time")
	}

	// Stop watching
	err = manager.StopWatching()
	if err != nil {
		t.Fatalf("Failed to stop watching: %v", err)
	}
}