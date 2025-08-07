package watch

import (
	"errors"
	"testing"
	"time"
)

func TestDegradationLevel_String(t *testing.T) {
	tests := []struct {
		level    DegradationLevel
		expected string
	}{
		{DegradationNone, "None"},
		{DegradationMinor, "Minor"},
		{DegradationMajor, "Major"},
		{DegradationCritical, "Critical"},
		{DegradationShutdown, "Shutdown"},
		{DegradationLevel(999), "Unknown"},
	}
	
	for _, test := range tests {
		t.Run(test.expected, func(t *testing.T) {
			result := test.level.String()
			if result != test.expected {
				t.Errorf("Expected %s, got %s", test.expected, result)
			}
		})
	}
}

func TestDefaultDegradationStrategy(t *testing.T) {
	strategy := DefaultDegradationStrategy()
	
	if strategy.MinorErrorThreshold != 5 {
		t.Errorf("Expected MinorErrorThreshold to be 5, got %d", strategy.MinorErrorThreshold)
	}
	
	if strategy.MajorErrorThreshold != 15 {
		t.Errorf("Expected MajorErrorThreshold to be 15, got %d", strategy.MajorErrorThreshold)
	}
	
	if strategy.CriticalErrorThreshold != 30 {
		t.Errorf("Expected CriticalErrorThreshold to be 30, got %d", strategy.CriticalErrorThreshold)
	}
	
	if strategy.ErrorWindow != 5*time.Minute {
		t.Errorf("Expected ErrorWindow to be 5 minutes, got %v", strategy.ErrorWindow)
	}
	
	if !strategy.ReduceConcurrency {
		t.Error("Expected ReduceConcurrency to be true")
	}
}

func TestDegradationManager_RecordError(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	// Initially should be at no degradation
	if dm.GetCurrentLevel() != DegradationNone {
		t.Errorf("Expected initial level to be DegradationNone, got %v", dm.GetCurrentLevel())
	}
	
	// Record some errors to trigger minor degradation
	for i := 0; i < 6; i++ {
		err := NewFileSystemError("test", "/test/file.json", "test error", errors.New("test"))
		dm.RecordError(err)
	}
	
	// Should now be at minor degradation
	if dm.GetCurrentLevel() != DegradationMinor {
		t.Errorf("Expected level to be DegradationMinor, got %v", dm.GetCurrentLevel())
	}
}

func TestDegradationManager_RecordError_Critical(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	// Record a critical error
	criticalErr := NewWatchError(WatchSystemError, SeverityCritical, "test", "", "critical error", errors.New("critical"))
	dm.RecordError(criticalErr)
	
	// Should immediately jump to critical degradation
	if dm.GetCurrentLevel() != DegradationCritical {
		t.Errorf("Expected level to be DegradationCritical, got %v", dm.GetCurrentLevel())
	}
}

func TestDegradationManager_RecordSuccess(t *testing.T) {
	// Use a custom strategy with shorter error window for testing
	strategy := DefaultDegradationStrategy()
	strategy.ErrorWindow = 50 * time.Millisecond
	dm := NewDegradationManager(strategy)
	defer dm.Close()
	
	// First trigger minor degradation
	for i := 0; i < 6; i++ {
		err := NewFileSystemError("test", "/test/file.json", "test error", errors.New("test"))
		dm.RecordError(err)
	}
	
	if dm.GetCurrentLevel() != DegradationMinor {
		t.Errorf("Expected level to be DegradationMinor, got %v", dm.GetCurrentLevel())
	}
	
	// Wait for errors to age out
	time.Sleep(100 * time.Millisecond)
	
	// Manually clear error history to simulate aged-out errors
	dm.mu.Lock()
	dm.errorHistory = []ErrorRecord{}
	dm.mu.Unlock()
	
	// Record enough successes to trigger recovery
	for i := 0; i < 10; i++ {
		dm.RecordSuccess()
	}
	
	// Should recover to normal level
	if dm.GetCurrentLevel() != DegradationNone {
		t.Errorf("Expected level to recover to DegradationNone, got %v", dm.GetCurrentLevel())
	}
}

func TestDegradationManager_IsOperationAllowed(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	tests := []struct {
		level     DegradationLevel
		operation string
		allowed   bool
	}{
		{DegradationNone, "watch", true},
		{DegradationNone, "convert", true},
		{DegradationNone, "bulk_operations", true},
		
		{DegradationMinor, "watch", true},
		{DegradationMinor, "convert", true},
		{DegradationMinor, "bulk_operations", false},
		
		{DegradationMajor, "watch", true},
		{DegradationMajor, "convert", true},
		{DegradationMajor, "stop", true},
		{DegradationMajor, "bulk_operations", false},
		{DegradationMajor, "unknown_operation", false},
		
		{DegradationCritical, "stop", true},
		{DegradationCritical, "emergency_convert", true},
		{DegradationCritical, "watch", false},
		{DegradationCritical, "convert", false},
		
		{DegradationShutdown, "stop", true},
		{DegradationShutdown, "cleanup", true},
		{DegradationShutdown, "watch", false},
		{DegradationShutdown, "convert", false},
	}
	
	for _, test := range tests {
		t.Run(test.level.String()+"_"+test.operation, func(t *testing.T) {
			// Set the degradation level
			dm.mu.Lock()
			dm.currentLevel = test.level
			dm.mu.Unlock()
			
			result := dm.IsOperationAllowed(test.operation)
			if result != test.allowed {
				t.Errorf("Expected IsOperationAllowed('%s') at level %v to return %v, got %v", 
					test.operation, test.level, test.allowed, result)
			}
		})
	}
}

func TestDegradationManager_GetMaxConcurrency(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	defaultMax := 8
	
	tests := []struct {
		level    DegradationLevel
		expected int
	}{
		{DegradationNone, 8},
		{DegradationMinor, 4},
		{DegradationMajor, 2},
		{DegradationCritical, 1},
		{DegradationShutdown, 0},
	}
	
	for _, test := range tests {
		t.Run(test.level.String(), func(t *testing.T) {
			// Set the degradation level
			dm.mu.Lock()
			dm.currentLevel = test.level
			dm.mu.Unlock()
			
			result := dm.GetMaxConcurrency(defaultMax)
			if result != test.expected {
				t.Errorf("Expected GetMaxConcurrency(%d) at level %v to return %d, got %d", 
					defaultMax, test.level, test.expected, result)
			}
		})
	}
}

func TestDegradationManager_ShouldUseRecursive(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	tests := []struct {
		level    DegradationLevel
		defaultVal  bool
		expected bool
	}{
		{DegradationNone, true, true},
		{DegradationNone, false, false},
		{DegradationMinor, true, true},
		{DegradationMinor, false, false},
		{DegradationMajor, true, false},
		{DegradationMajor, false, false},
		{DegradationCritical, true, false},
		{DegradationShutdown, true, false},
	}
	
	for _, test := range tests {
		t.Run(test.level.String(), func(t *testing.T) {
			// Set the degradation level
			dm.mu.Lock()
			dm.currentLevel = test.level
			dm.mu.Unlock()
			
			result := dm.ShouldUseRecursive(test.defaultVal)
			if result != test.expected {
				t.Errorf("Expected ShouldUseRecursive(%v) at level %v to return %v, got %v", 
					test.defaultVal, test.level, test.expected, result)
			}
		})
	}
}

func TestDegradationManager_ShouldUseDebouncing(t *testing.T) {
	// Create a manager with debouncing disabled strategy for testing
	strategy := DefaultDegradationStrategy()
	strategy.DisableDebouncing = true
	dm := NewDegradationManager(strategy)
	defer dm.Close()
	
	tests := []struct {
		level    DegradationLevel
		defaultVal  bool
		expected bool
	}{
		{DegradationNone, true, true},
		{DegradationNone, false, false},
		{DegradationMinor, true, true},
		{DegradationMajor, true, true},
		{DegradationCritical, true, false},
		{DegradationShutdown, true, false},
	}
	
	for _, test := range tests {
		t.Run(test.level.String(), func(t *testing.T) {
			// Set the degradation level
			dm.mu.Lock()
			dm.currentLevel = test.level
			dm.mu.Unlock()
			
			result := dm.ShouldUseDebouncing(test.defaultVal)
			if result != test.expected {
				t.Errorf("Expected ShouldUseDebouncing(%v) at level %v to return %v, got %v", 
					test.defaultVal, test.level, test.expected, result)
			}
		})
	}
}

func TestDegradationManager_Callbacks(t *testing.T) {
	dm := NewDefaultDegradationManager()
	defer dm.Close()
	
	var degradationCalls []struct {
		from, to DegradationLevel
	}
	var recoveryCalls []struct {
		from, to DegradationLevel
	}
	
	dm.SetDegradationCallback(func(from, to DegradationLevel) {
		degradationCalls = append(degradationCalls, struct{ from, to DegradationLevel }{from, to})
	})
	
	dm.SetRecoveryCallback(func(from, to DegradationLevel) {
		recoveryCalls = append(recoveryCalls, struct{ from, to DegradationLevel }{from, to})
	})
	
	// Trigger degradation
	for i := 0; i < 6; i++ {
		err := NewFileSystemError("test", "/test/file.json", "test error", errors.New("test"))
		dm.RecordError(err)
	}
	
	// Wait a bit for callback goroutine
	time.Sleep(10 * time.Millisecond)
	
	if len(degradationCalls) != 1 {
		t.Errorf("Expected 1 degradation callback, got %d", len(degradationCalls))
	} else {
		if degradationCalls[0].from != DegradationNone || degradationCalls[0].to != DegradationMinor {
			t.Errorf("Expected degradation from None to Minor, got from %v to %v", 
				degradationCalls[0].from, degradationCalls[0].to)
		}
	}
	
	// Clear error history to allow recovery
	dm.mu.Lock()
	dm.errorHistory = []ErrorRecord{}
	dm.mu.Unlock()
	
	// Trigger recovery
	for i := 0; i < 10; i++ {
		dm.RecordSuccess()
	}
	
	// Wait a bit for callback goroutine
	time.Sleep(10 * time.Millisecond)
	
	if len(recoveryCalls) != 1 {
		t.Errorf("Expected 1 recovery callback, got %d", len(recoveryCalls))
	} else {
		if recoveryCalls[0].from != DegradationMinor || recoveryCalls[0].to != DegradationNone {
			t.Errorf("Expected recovery from Minor to None, got from %v to %v", 
				recoveryCalls[0].from, recoveryCalls[0].to)
		}
	}
}

func TestDegradationManager_CleanOldErrors(t *testing.T) {
	strategy := DefaultDegradationStrategy()
	strategy.ErrorWindow = 100 * time.Millisecond // Short window for testing
	dm := NewDegradationManager(strategy)
	defer dm.Close()
	
	// Add some errors
	for i := 0; i < 3; i++ {
		err := NewFileSystemError("test", "/test/file.json", "test error", errors.New("test"))
		dm.RecordError(err)
	}
	
	dm.mu.RLock()
	initialCount := len(dm.errorHistory)
	dm.mu.RUnlock()
	
	if initialCount != 3 {
		t.Errorf("Expected 3 errors initially, got %d", initialCount)
	}
	
	// Wait for errors to age out
	time.Sleep(150 * time.Millisecond)
	
	// Add another error to trigger cleanup
	err := NewFileSystemError("test", "/test/file.json", "new error", errors.New("new"))
	dm.RecordError(err)
	
	dm.mu.RLock()
	finalCount := len(dm.errorHistory)
	dm.mu.RUnlock()
	
	// Should only have the new error
	if finalCount != 1 {
		t.Errorf("Expected 1 error after cleanup, got %d", finalCount)
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		a, b     int
		expected int
	}{
		{1, 2, 2},
		{2, 1, 2},
		{5, 5, 5},
		{-1, 0, 0},
		{-5, -3, -3},
	}
	
	for _, test := range tests {
		t.Run("", func(t *testing.T) {
			result := max(test.a, test.b)
			if result != test.expected {
				t.Errorf("Expected max(%d, %d) to return %d, got %d", test.a, test.b, test.expected, result)
			}
		})
	}
}