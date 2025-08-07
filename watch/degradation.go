package watch

import (
	"context"
	"sync"
	"time"
)

// DegradationLevel represents the level of service degradation
type DegradationLevel int

const (
	// DegradationNone represents normal operation
	DegradationNone DegradationLevel = iota
	// DegradationMinor represents minor service degradation
	DegradationMinor
	// DegradationMajor represents major service degradation
	DegradationMajor
	// DegradationCritical represents critical service degradation
	DegradationCritical
	// DegradationShutdown represents complete service shutdown
	DegradationShutdown
)

// String returns a human-readable string representation of the degradation level
func (dl DegradationLevel) String() string {
	switch dl {
	case DegradationNone:
		return "None"
	case DegradationMinor:
		return "Minor"
	case DegradationMajor:
		return "Major"
	case DegradationCritical:
		return "Critical"
	case DegradationShutdown:
		return "Shutdown"
	default:
		return "Unknown"
	}
}

// DegradationStrategy defines how the system should respond to different error conditions
type DegradationStrategy struct {
	// Error thresholds for triggering degradation levels
	MinorErrorThreshold    int           // Number of errors to trigger minor degradation
	MajorErrorThreshold    int           // Number of errors to trigger major degradation
	CriticalErrorThreshold int           // Number of errors to trigger critical degradation
	
	// Time windows for error counting
	ErrorWindow            time.Duration // Time window for counting errors
	
	// Recovery settings
	RecoveryCheckInterval  time.Duration // How often to check for recovery
	RecoverySuccessCount   int           // Number of successful operations needed for recovery
	
	// Degradation actions
	ReduceConcurrency      bool          // Whether to reduce concurrent operations
	DisableRecursive       bool          // Whether to disable recursive watching
	DisableDebouncing      bool          // Whether to disable debouncing
	EnableEmergencyMode    bool          // Whether to enable emergency mode
}

// DefaultDegradationStrategy returns a sensible default degradation strategy
func DefaultDegradationStrategy() DegradationStrategy {
	return DegradationStrategy{
		MinorErrorThreshold:    5,
		MajorErrorThreshold:    15,
		CriticalErrorThreshold: 30,
		ErrorWindow:            5 * time.Minute,
		RecoveryCheckInterval:  30 * time.Second,
		RecoverySuccessCount:   10,
		ReduceConcurrency:      true,
		DisableRecursive:       true,
		DisableDebouncing:      false,
		EnableEmergencyMode:    true,
	}
}

// ErrorRecord represents a recorded error for degradation analysis
type ErrorRecord struct {
	Error     *WatchError
	Timestamp time.Time
	Resolved  bool
}

// DegradationManager manages graceful degradation of watch services
type DegradationManager struct {
	strategy        DegradationStrategy
	currentLevel    DegradationLevel
	errorHistory    []ErrorRecord
	successCount    int
	lastRecoveryCheck time.Time
	
	// Callbacks for degradation events
	onDegradation   func(DegradationLevel, DegradationLevel)
	onRecovery      func(DegradationLevel, DegradationLevel)
	
	mu              sync.RWMutex
	ctx             context.Context
	cancel          context.CancelFunc
}

// NewDegradationManager creates a new DegradationManager
func NewDegradationManager(strategy DegradationStrategy) *DegradationManager {
	ctx, cancel := context.WithCancel(context.Background())
	
	dm := &DegradationManager{
		strategy:          strategy,
		currentLevel:      DegradationNone,
		errorHistory:      make([]ErrorRecord, 0),
		successCount:      0,
		lastRecoveryCheck: time.Now(),
		ctx:               ctx,
		cancel:            cancel,
	}
	
	// Start recovery monitoring
	go dm.monitorRecovery()
	
	return dm
}

// NewDefaultDegradationManager creates a new DegradationManager with default strategy
func NewDefaultDegradationManager() *DegradationManager {
	return NewDegradationManager(DefaultDegradationStrategy())
}

// RecordError records an error for degradation analysis
func (dm *DegradationManager) RecordError(err *WatchError) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	// Add error to history
	dm.errorHistory = append(dm.errorHistory, ErrorRecord{
		Error:     err,
		Timestamp: time.Now(),
		Resolved:  false,
	})
	
	// Clean old errors outside the window
	dm.cleanOldErrors()
	
	// Reset success count on new error
	dm.successCount = 0
	
	// Evaluate degradation level
	dm.evaluateDegradation()
}

// RecordSuccess records a successful operation for recovery analysis
func (dm *DegradationManager) RecordSuccess() {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	dm.successCount++
	
	// Check for recovery if we have enough successes
	if dm.successCount >= dm.strategy.RecoverySuccessCount {
		dm.evaluateRecovery()
	}
}

// GetCurrentLevel returns the current degradation level
func (dm *DegradationManager) GetCurrentLevel() DegradationLevel {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.currentLevel
}

// IsOperationAllowed checks if a specific operation is allowed at the current degradation level
func (dm *DegradationManager) IsOperationAllowed(operation string) bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	switch dm.currentLevel {
	case DegradationNone:
		return true
		
	case DegradationMinor:
		// Allow most operations but with reduced performance
		return operation != "bulk_operations"
		
	case DegradationMajor:
		// Restrict to essential operations only
		allowedOps := []string{"watch", "convert", "stop"}
		for _, allowed := range allowedOps {
			if operation == allowed {
				return true
			}
		}
		return false
		
	case DegradationCritical:
		// Only allow critical operations
		return operation == "stop" || operation == "emergency_convert"
		
	case DegradationShutdown:
		// Only allow shutdown operations
		return operation == "stop" || operation == "cleanup"
		
	default:
		return false
	}
}

// GetMaxConcurrency returns the maximum allowed concurrency at the current degradation level
func (dm *DegradationManager) GetMaxConcurrency(defaultMax int) int {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	if !dm.strategy.ReduceConcurrency {
		return defaultMax
	}
	
	switch dm.currentLevel {
	case DegradationNone:
		return defaultMax
	case DegradationMinor:
		return max(1, defaultMax/2)
	case DegradationMajor:
		return max(1, defaultMax/4)
	case DegradationCritical:
		return 1
	case DegradationShutdown:
		return 0
	default:
		return defaultMax
	}
}

// ShouldUseRecursive returns whether recursive watching should be used
func (dm *DegradationManager) ShouldUseRecursive(defaultRecursive bool) bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	if !dm.strategy.DisableRecursive {
		return defaultRecursive
	}
	
	switch dm.currentLevel {
	case DegradationNone, DegradationMinor:
		return defaultRecursive
	case DegradationMajor, DegradationCritical, DegradationShutdown:
		return false
	default:
		return defaultRecursive
	}
}

// ShouldUseDebouncing returns whether debouncing should be used
func (dm *DegradationManager) ShouldUseDebouncing(defaultDebouncing bool) bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	
	if !dm.strategy.DisableDebouncing {
		return defaultDebouncing
	}
	
	switch dm.currentLevel {
	case DegradationNone, DegradationMinor, DegradationMajor:
		return defaultDebouncing
	case DegradationCritical, DegradationShutdown:
		return false
	default:
		return defaultDebouncing
	}
}

// SetDegradationCallback sets the callback function called when degradation level changes
func (dm *DegradationManager) SetDegradationCallback(callback func(DegradationLevel, DegradationLevel)) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.onDegradation = callback
}

// SetRecoveryCallback sets the callback function called when recovery occurs
func (dm *DegradationManager) SetRecoveryCallback(callback func(DegradationLevel, DegradationLevel)) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.onRecovery = callback
}

// Close shuts down the degradation manager
func (dm *DegradationManager) Close() {
	dm.cancel()
}

// cleanOldErrors removes errors outside the error window
func (dm *DegradationManager) cleanOldErrors() {
	cutoff := time.Now().Add(-dm.strategy.ErrorWindow)
	
	// Filter out old errors
	filtered := make([]ErrorRecord, 0, len(dm.errorHistory))
	for _, record := range dm.errorHistory {
		if record.Timestamp.After(cutoff) {
			filtered = append(filtered, record)
		}
	}
	
	dm.errorHistory = filtered
}

// evaluateDegradation evaluates and updates the degradation level based on error history
func (dm *DegradationManager) evaluateDegradation() {
	errorCount := len(dm.errorHistory)
	oldLevel := dm.currentLevel
	newLevel := dm.currentLevel
	
	// Determine new degradation level
	if errorCount >= dm.strategy.CriticalErrorThreshold {
		newLevel = DegradationCritical
	} else if errorCount >= dm.strategy.MajorErrorThreshold {
		newLevel = DegradationMajor
	} else if errorCount >= dm.strategy.MinorErrorThreshold {
		newLevel = DegradationMinor
	}
	
	// Check for critical errors that should trigger immediate degradation
	for _, record := range dm.errorHistory {
		if record.Error.Severity == SeverityCritical {
			if newLevel < DegradationCritical {
				newLevel = DegradationCritical
			}
			break
		}
	}
	
	// Update level if changed
	if newLevel != oldLevel {
		dm.currentLevel = newLevel
		if dm.onDegradation != nil {
			go dm.onDegradation(oldLevel, newLevel)
		}
	}
}

// evaluateRecovery evaluates and updates the degradation level for recovery
func (dm *DegradationManager) evaluateRecovery() {
	if dm.currentLevel == DegradationNone {
		return // Already at normal level
	}
	
	oldLevel := dm.currentLevel
	newLevel := dm.currentLevel
	
	// Check if we can recover one level
	errorCount := len(dm.errorHistory)
	
	switch dm.currentLevel {
	case DegradationCritical:
		if errorCount < dm.strategy.MajorErrorThreshold {
			newLevel = DegradationMajor
		}
	case DegradationMajor:
		if errorCount < dm.strategy.MinorErrorThreshold {
			newLevel = DegradationMinor
		}
	case DegradationMinor:
		if errorCount == 0 {
			newLevel = DegradationNone
		}
	}
	
	// Update level if recovered
	if newLevel < oldLevel {
		dm.currentLevel = newLevel
		dm.successCount = 0 // Reset success count
		if dm.onRecovery != nil {
			go dm.onRecovery(oldLevel, newLevel)
		}
	}
}

// monitorRecovery periodically checks for recovery opportunities
func (dm *DegradationManager) monitorRecovery() {
	ticker := time.NewTicker(dm.strategy.RecoveryCheckInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-dm.ctx.Done():
			return
		case <-ticker.C:
			dm.mu.Lock()
			dm.cleanOldErrors()
			if dm.currentLevel != DegradationNone {
				dm.evaluateRecovery()
			}
			dm.mu.Unlock()
		}
	}
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}