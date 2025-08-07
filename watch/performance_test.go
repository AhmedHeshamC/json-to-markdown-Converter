package watch

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// TestHighFrequencyFileChanges tests the system's ability to handle rapid file changes
func TestHighFrequencyFileChanges(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "high_freq.json")
	initialData := map[string]interface{}{
		"counter": 0,
		"data":    "initial",
	}
	
	jsonData, err := json.MarshalIndent(initialData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal initial data: %v", err)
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

	// Setup watch configuration with short debounce
	config := WatchConfig{
		Paths:         []string{testFile},
		OutputDir:     outputDir,
		DebounceDelay: 50 * time.Millisecond, // Short debounce for high frequency
		MaxConcurrent: 4,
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

	// Record start time
	startTime := time.Now()

	// Generate high-frequency changes
	numChanges := 100
	changeInterval := 10 * time.Millisecond

	for i := 0; i < numChanges; i++ {
		updateData := map[string]interface{}{
			"counter":   i,
			"data":      fmt.Sprintf("update_%d", i),
			"timestamp": time.Now().UnixNano(),
		}
		
		jsonData, err := json.MarshalIndent(updateData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal update data: %v", err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write update %d: %v", i, err)
		}
		
		time.Sleep(changeInterval)
	}

	// Wait for final processing
	time.Sleep(200 * time.Millisecond)
	
	duration := time.Since(startTime)
	
	// Verify output file exists
	expectedOutputFile := filepath.Join(outputDir, "high_freq.md")
	if _, err := os.Stat(expectedOutputFile); os.IsNotExist(err) {
		t.Errorf("Expected output file %s does not exist", expectedOutputFile)
	}

	// Performance metrics
	t.Logf("Processed %d changes in %v", numChanges, duration)
	t.Logf("Average time per change: %v", duration/time.Duration(numChanges))
	
	// Verify the system handled the load without crashing
	status := manager.GetStatus()
	if !status.IsRunning {
		t.Error("Manager should still be running after high-frequency changes")
	}
}

// TestLargeDirectoryMonitoring tests monitoring a directory with many files
func TestLargeDirectoryMonitoring(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	watchDir := filepath.Join(tmpDir, "large_dir")
	err := os.MkdirAll(watchDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create watch directory: %v", err)
	}

	// Create many files
	numFiles := 50 // Reasonable number for testing
	for i := 0; i < numFiles; i++ {
		filename := filepath.Join(watchDir, fmt.Sprintf("file_%03d.json", i))
		testData := map[string]interface{}{
			"id":   i,
			"name": fmt.Sprintf("File %d", i),
			"data": make([]int, 100), // Some data to make files non-trivial
		}
		
		jsonData, err := json.MarshalIndent(testData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal data for file %d: %v", i, err)
		}
		
		err = os.WriteFile(filename, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write file %d: %v", i, err)
		}
	}

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")
	err = os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Setup watch configuration
	config := WatchConfig{
		Paths:         []string{watchDir},
		OutputDir:     outputDir,
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 8, // Higher concurrency for large directory
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Record memory before starting
	var memBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memBefore)

	// Record start time
	startTime := time.Now()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Wait for initial processing
	time.Sleep(500 * time.Millisecond)

	// Modify several files simultaneously
	modifyCount := 10
	for i := 0; i < modifyCount; i++ {
		filename := filepath.Join(watchDir, fmt.Sprintf("file_%03d.json", i))
		updateData := map[string]interface{}{
			"id":      i,
			"name":    fmt.Sprintf("Updated File %d", i),
			"updated": true,
			"data":    make([]int, 150), // Slightly larger data
		}
		
		jsonData, err := json.MarshalIndent(updateData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal update data for file %d: %v", i, err)
		}
		
		err = os.WriteFile(filename, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to update file %d: %v", i, err)
		}
	}

	// Wait for processing
	time.Sleep(1 * time.Second)
	
	duration := time.Since(startTime)

	// Record memory after processing
	var memAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memAfter)

	// Performance metrics
	t.Logf("Monitored %d files and processed %d updates in %v", numFiles, modifyCount, duration)
	t.Logf("Memory usage: %d KB -> %d KB (diff: %d KB)", 
		memBefore.Alloc/1024, memAfter.Alloc/1024, (memAfter.Alloc-memBefore.Alloc)/1024)

	// Verify some output files exist
	for i := 0; i < modifyCount; i++ {
		expectedOutputFile := filepath.Join(outputDir, fmt.Sprintf("file_%03d.md", i))
		if _, err := os.Stat(expectedOutputFile); os.IsNotExist(err) {
			t.Errorf("Expected output file %s does not exist", expectedOutputFile)
		}
	}

	// Verify the system is still responsive
	status := manager.GetStatus()
	if !status.IsRunning {
		t.Error("Manager should still be running after large directory processing")
	}
}

// TestMemoryUsageOverTime tests memory usage stability over extended periods
func TestMemoryUsageOverTime(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "memory_test.json")
	initialData := map[string]interface{}{
		"iteration": 0,
		"data":      "memory test",
	}
	
	jsonData, err := json.MarshalIndent(initialData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal initial data: %v", err)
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

	// Track memory usage over time
	var memoryReadings []uint64
	iterations := 20
	
	for i := 0; i < iterations; i++ {
		// Update file
		updateData := map[string]interface{}{
			"iteration": i,
			"data":      fmt.Sprintf("memory test iteration %d", i),
			"timestamp": time.Now().UnixNano(),
		}
		
		jsonData, err := json.MarshalIndent(updateData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal update data: %v", err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write update %d: %v", i, err)
		}

		// Wait for processing
		time.Sleep(200 * time.Millisecond)

		// Record memory usage
		var mem runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&mem)
		memoryReadings = append(memoryReadings, mem.Alloc)
		
		t.Logf("Iteration %d: Memory usage: %d KB", i, mem.Alloc/1024)
	}

	// Analyze memory usage trend
	if len(memoryReadings) < 2 {
		t.Fatal("Not enough memory readings")
	}

	// Check for memory leaks (significant upward trend)
	firstReading := memoryReadings[0]
	lastReading := memoryReadings[len(memoryReadings)-1]
	
	// Allow for some growth, but not excessive
	maxAllowedGrowth := firstReading * 2 // 100% growth is the limit
	
	if lastReading > maxAllowedGrowth {
		t.Errorf("Potential memory leak detected: memory grew from %d KB to %d KB", 
			firstReading/1024, lastReading/1024)
	}

	growthPercent := float64(int64(lastReading)-int64(firstReading))/float64(firstReading)*100
	t.Logf("Memory usage: %d KB -> %d KB (growth: %.1f%%)", 
		firstReading/1024, lastReading/1024, growthPercent)
}

// TestMaximumConcurrentConversions tests the system under maximum concurrent load
func TestMaximumConcurrentConversions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create multiple test files
	numFiles := 20
	var testFiles []string
	
	for i := 0; i < numFiles; i++ {
		filename := filepath.Join(tmpDir, fmt.Sprintf("concurrent_%d.json", i))
		testData := map[string]interface{}{
			"id":   i,
			"name": fmt.Sprintf("Concurrent Test %d", i),
			"data": make([]string, 50), // Some data to make conversion non-trivial
		}
		
		// Fill data array
		for j := range testData["data"].([]string) {
			testData["data"].([]string)[j] = fmt.Sprintf("item_%d_%d", i, j)
		}
		
		jsonData, err := json.MarshalIndent(testData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal data for file %d: %v", i, err)
		}
		
		err = os.WriteFile(filename, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write file %d: %v", i, err)
		}
		
		testFiles = append(testFiles, filename)
	}

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Setup watch configuration with high concurrency
	config := WatchConfig{
		Paths:         testFiles,
		OutputDir:     outputDir,
		DebounceDelay: 50 * time.Millisecond, // Short debounce for stress test
		MaxConcurrent: 10,                    // High concurrency
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Record start time
	startTime := time.Now()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Wait for initial processing
	time.Sleep(200 * time.Millisecond)

	// Modify all files simultaneously to trigger maximum concurrent processing
	var wg sync.WaitGroup
	for i, filename := range testFiles {
		wg.Add(1)
		go func(i int, filename string) {
			defer wg.Done()
			
			updateData := map[string]interface{}{
				"id":      i,
				"name":    fmt.Sprintf("Updated Concurrent Test %d", i),
				"updated": true,
				"data":    make([]string, 75), // Larger data for more processing
			}
			
			// Fill data array
			for j := range updateData["data"].([]string) {
				updateData["data"].([]string)[j] = fmt.Sprintf("updated_item_%d_%d", i, j)
			}
			
			jsonData, err := json.MarshalIndent(updateData, "", "  ")
			if err != nil {
				t.Errorf("Failed to marshal update data for file %d: %v", i, err)
				return
			}
			
			err = os.WriteFile(filename, jsonData, 0644)
			if err != nil {
				t.Errorf("Failed to update file %d: %v", i, err)
			}
		}(i, filename)
	}

	// Wait for all updates to be written
	wg.Wait()

	// Wait for processing to complete
	time.Sleep(2 * time.Second)
	
	duration := time.Since(startTime)

	// Verify all output files exist
	successCount := 0
	for i := 0; i < numFiles; i++ {
		expectedOutputFile := filepath.Join(outputDir, fmt.Sprintf("concurrent_%d.md", i))
		if _, err := os.Stat(expectedOutputFile); err == nil {
			successCount++
		}
	}

	// Performance metrics
	t.Logf("Processed %d concurrent files in %v", numFiles, duration)
	t.Logf("Success rate: %d/%d (%.1f%%)", successCount, numFiles, 
		float64(successCount)/float64(numFiles)*100)
	t.Logf("Average time per file: %v", duration/time.Duration(numFiles))

	// Verify reasonable success rate (should handle most files)
	minSuccessRate := 0.8 // 80% success rate minimum
	actualSuccessRate := float64(successCount) / float64(numFiles)
	
	if actualSuccessRate < minSuccessRate {
		t.Errorf("Success rate too low: %.1f%% (minimum: %.1f%%)", 
			actualSuccessRate*100, minSuccessRate*100)
	}

	// Verify the system is still responsive
	status := manager.GetStatus()
	if !status.IsRunning {
		t.Error("Manager should still be running after concurrent processing")
	}
}

// TestResourceExhaustionScenarios tests system behavior under resource constraints
func TestResourceExhaustionScenarios(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create temporary directory
	tmpDir := t.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "resource_test.json")
	
	// Create a large JSON structure to stress the system
	largeData := map[string]interface{}{
		"metadata": map[string]interface{}{
			"version": "1.0",
			"created": time.Now().Format(time.RFC3339),
		},
		"items": make([]map[string]interface{}, 1000),
	}
	
	// Fill with data
	for i := range largeData["items"].([]map[string]interface{}) {
		largeData["items"].([]map[string]interface{})[i] = map[string]interface{}{
			"id":          i,
			"name":        fmt.Sprintf("Item %d", i),
			"description": fmt.Sprintf("This is a detailed description for item %d with lots of text to make the JSON larger", i),
			"tags":        []string{fmt.Sprintf("tag%d", i), fmt.Sprintf("category%d", i%10)},
			"metadata":    map[string]interface{}{
				"created": time.Now().Add(-time.Duration(i) * time.Hour).Format(time.RFC3339),
				"updated": time.Now().Format(time.RFC3339),
			},
		}
	}
	
	jsonData, err := json.MarshalIndent(largeData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal large data: %v", err)
	}
	
	err = os.WriteFile(testFile, jsonData, 0644)
	if err != nil {
		t.Fatalf("Failed to write large test file: %v", err)
	}

	// Create output directory
	outputDir := filepath.Join(tmpDir, "output")
	err = os.MkdirAll(outputDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}

	// Setup watch configuration with limited resources
	config := WatchConfig{
		Paths:         []string{testFile},
		OutputDir:     outputDir,
		DebounceDelay: 100 * time.Millisecond,
		MaxConcurrent: 1, // Limited concurrency to test resource constraints
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Record memory before starting
	var memBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memBefore)

	// Record start time
	startTime := time.Now()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		t.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Wait for initial processing
	time.Sleep(500 * time.Millisecond)

	// Modify the large file multiple times
	for i := 0; i < 5; i++ {
		// Update metadata to trigger reprocessing
		largeData["metadata"].(map[string]interface{})["version"] = fmt.Sprintf("1.%d", i+1)
		largeData["metadata"].(map[string]interface{})["updated"] = time.Now().Format(time.RFC3339)
		
		jsonData, err := json.MarshalIndent(largeData, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal updated large data: %v", err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			t.Fatalf("Failed to write updated large file: %v", err)
		}
		
		// Wait between updates
		time.Sleep(300 * time.Millisecond)
	}

	// Wait for final processing
	time.Sleep(1 * time.Second)
	
	duration := time.Since(startTime)

	// Record memory after processing
	var memAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memAfter)

	// Verify output file exists
	expectedOutputFile := filepath.Join(outputDir, "resource_test.md")
	if _, err := os.Stat(expectedOutputFile); os.IsNotExist(err) {
		t.Errorf("Expected output file %s does not exist", expectedOutputFile)
	}

	// Performance metrics
	t.Logf("Processed large file (%.1f KB) 5 times in %v", float64(len(jsonData))/1024, duration)
	t.Logf("Memory usage: %d KB -> %d KB (diff: %d KB)", 
		memBefore.Alloc/1024, memAfter.Alloc/1024, (memAfter.Alloc-memBefore.Alloc)/1024)

	// Verify the system handled the large files without crashing
	status := manager.GetStatus()
	if !status.IsRunning {
		t.Error("Manager should still be running after processing large files")
	}

	// Check that memory usage is reasonable (not excessive)
	memoryGrowth := int64(memAfter.Alloc) - int64(memBefore.Alloc)
	maxAllowedGrowth := int64(50 * 1024 * 1024) // 50MB growth limit
	
	if memoryGrowth > maxAllowedGrowth {
		t.Errorf("Excessive memory growth: %d KB (limit: %d KB)", 
			memoryGrowth/1024, maxAllowedGrowth/1024)
	}
}

// BenchmarkEventProcessing benchmarks event processing performance
func BenchmarkEventProcessing(b *testing.B) {
	// Create temporary directory
	tmpDir := b.TempDir()
	
	// Create test file
	testFile := filepath.Join(tmpDir, "benchmark.json")
	testData := map[string]interface{}{
		"name": "Benchmark Test",
		"data": make([]int, 100),
	}
	
	jsonData, err := json.MarshalIndent(testData, "", "  ")
	if err != nil {
		b.Fatalf("Failed to marshal test data: %v", err)
	}
	
	err = os.WriteFile(testFile, jsonData, 0644)
	if err != nil {
		b.Fatalf("Failed to write test file: %v", err)
	}

	// Setup watch configuration
	config := WatchConfig{
		Paths:         []string{testFile},
		DebounceDelay: 10 * time.Millisecond, // Short debounce for benchmarking
		MaxConcurrent: 4,
		Quiet:         true,
	}

	// Create watch manager
	manager := NewWatchManager()

	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		b.Fatalf("Failed to start watching: %v", err)
	}
	defer manager.StopWatching()

	// Reset timer and run benchmark
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		// Update test data
		testData["data"].([]int)[0] = i
		
		jsonData, err := json.MarshalIndent(testData, "", "  ")
		if err != nil {
			b.Fatalf("Failed to marshal test data: %v", err)
		}
		
		err = os.WriteFile(testFile, jsonData, 0644)
		if err != nil {
			b.Fatalf("Failed to write test file: %v", err)
		}
		
		// Small delay to allow processing
		time.Sleep(15 * time.Millisecond)
	}
}