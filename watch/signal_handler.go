package watch

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ShutdownCallback is a function that gets called during graceful shutdown
type ShutdownCallback func() error

// ShutdownStatistics contains information about the watch session
type ShutdownStatistics struct {
	ProcessedFiles   int
	ErrorCount       int
	StartTime        time.Time
	ShutdownTime     time.Time
	WatchedPaths     []string
	InProgressTasks  int
	TotalRuntime     time.Duration
}

// SignalHandler manages graceful shutdown on system signals
type SignalHandler struct {
	mu                sync.RWMutex
	shutdownCallbacks []ShutdownCallback
	isShuttingDown    bool
	shutdownChan      chan struct{}
	ctx               context.Context
	cancel            context.CancelFunc
	statistics        ShutdownStatistics
	signalChan        chan os.Signal
}

// NewSignalHandler creates a new signal handler instance
func NewSignalHandler() *SignalHandler {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &SignalHandler{
		shutdownCallbacks: make([]ShutdownCallback, 0),
		isShuttingDown:    false,
		shutdownChan:      make(chan struct{}),
		ctx:               ctx,
		cancel:            cancel,
		signalChan:        make(chan os.Signal, 1),
	}
}

// RegisterShutdownCallback registers a callback to be called during shutdown
func (sh *SignalHandler) RegisterShutdownCallback(callback ShutdownCallback) {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	
	sh.shutdownCallbacks = append(sh.shutdownCallbacks, callback)
}

// Start begins listening for system signals
func (sh *SignalHandler) Start() {
	// Register for SIGINT (Ctrl+C) and SIGTERM signals
	signal.Notify(sh.signalChan, syscall.SIGINT, syscall.SIGTERM)
	
	// Wait for signal
	sig := <-sh.signalChan
	
	fmt.Printf("\nReceived signal: %v\n", sig)
	fmt.Println("Initiating graceful shutdown...")
	
	sh.triggerShutdown()
}

// triggerShutdown initiates the shutdown process
func (sh *SignalHandler) triggerShutdown() {
	sh.triggerShutdownWithTimeout(30 * time.Second) // Default 30 second timeout
}

// triggerShutdownWithTimeout initiates shutdown with a specific timeout
func (sh *SignalHandler) triggerShutdownWithTimeout(timeout time.Duration) {
	sh.mu.Lock()
	if sh.isShuttingDown {
		sh.mu.Unlock()
		return // Already shutting down
	}
	sh.isShuttingDown = true
	sh.statistics.ShutdownTime = time.Now()
	if !sh.statistics.StartTime.IsZero() {
		sh.statistics.TotalRuntime = sh.statistics.ShutdownTime.Sub(sh.statistics.StartTime)
	}
	sh.mu.Unlock()
	
	// Cancel context to signal shutdown to other components
	sh.cancel()
	
	// Execute shutdown callbacks with timeout
	go sh.executeShutdownCallbacks(timeout)
}

// executeShutdownCallbacks runs all registered shutdown callbacks
func (sh *SignalHandler) executeShutdownCallbacks(timeout time.Duration) {
	defer close(sh.shutdownChan)
	
	sh.mu.RLock()
	callbacks := make([]ShutdownCallback, len(sh.shutdownCallbacks))
	copy(callbacks, sh.shutdownCallbacks)
	sh.mu.RUnlock()
	
	if len(callbacks) == 0 {
		return
	}
	
	// Create a timeout context for callbacks
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	
	// Execute callbacks concurrently with timeout
	done := make(chan struct{})
	go func() {
		defer close(done)
		
		var wg sync.WaitGroup
		for i, callback := range callbacks {
			wg.Add(1)
			go func(idx int, cb ShutdownCallback) {
				defer wg.Done()
				
				if err := cb(); err != nil {
					fmt.Printf("Warning: Shutdown callback %d failed: %v\n", idx, err)
				}
			}(i, callback)
		}
		wg.Wait()
	}()
	
	// Wait for callbacks to complete or timeout
	select {
	case <-done:
		fmt.Println("All shutdown callbacks completed successfully")
	case <-ctx.Done():
		fmt.Printf("Warning: Shutdown callbacks timed out after %v\n", timeout)
	}
}

// IsShuttingDown returns true if shutdown has been initiated
func (sh *SignalHandler) IsShuttingDown() bool {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	return sh.isShuttingDown
}

// WaitForShutdown blocks until shutdown is complete
func (sh *SignalHandler) WaitForShutdown() {
	<-sh.shutdownChan
}

// Context returns a context that is cancelled when shutdown begins
func (sh *SignalHandler) Context() context.Context {
	return sh.ctx
}

// SetStatistics updates the shutdown statistics
func (sh *SignalHandler) SetStatistics(stats ShutdownStatistics) {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	sh.statistics = stats
}

// GetStatistics returns the current shutdown statistics
func (sh *SignalHandler) GetStatistics() ShutdownStatistics {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	return sh.statistics
}

// DisplayShutdownSummary prints a summary of the watch session
func (sh *SignalHandler) DisplayShutdownSummary() {
	sh.mu.RLock()
	stats := sh.statistics
	sh.mu.RUnlock()
	
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("SHUTDOWN SUMMARY")
	fmt.Println(strings.Repeat("=", 50))
	
	if !stats.StartTime.IsZero() {
		fmt.Printf("Session Duration: %v\n", stats.TotalRuntime.Round(time.Second))
		fmt.Printf("Started: %s\n", stats.StartTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("Ended: %s\n", stats.ShutdownTime.Format("2006-01-02 15:04:05"))
	}
	
	fmt.Printf("Files Processed: %d\n", stats.ProcessedFiles)
	fmt.Printf("Errors Encountered: %d\n", stats.ErrorCount)
	
	if len(stats.WatchedPaths) > 0 {
		fmt.Printf("Watched Paths (%d):\n", len(stats.WatchedPaths))
		for _, path := range stats.WatchedPaths {
			fmt.Printf("  - %s\n", path)
		}
	}
	
	if stats.InProgressTasks > 0 {
		fmt.Printf("Tasks completed during shutdown: %d\n", stats.InProgressTasks)
	}
	
	successRate := float64(stats.ProcessedFiles-stats.ErrorCount) / float64(stats.ProcessedFiles) * 100
	if stats.ProcessedFiles > 0 {
		fmt.Printf("Success Rate: %.1f%%\n", successRate)
	}
	
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("Thank you for using JSON to Markdown Converter!")
}

// Stop gracefully stops the signal handler
func (sh *SignalHandler) Stop() {
	signal.Stop(sh.signalChan)
	close(sh.signalChan)
}