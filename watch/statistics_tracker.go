package watch

import (
	"fmt"
	"sync"
	"time"
)

// StatisticsTracker defines the interface for tracking and reporting statistics
type StatisticsTracker interface {
	IncrementProcessedFiles()
	IncrementErrors()
	UpdateLastActivity()
	SetInProgressTasks(count int)
	GetStatistics() WatchStatus
	ReportProgress()
	StartPeriodicReporting(interval time.Duration)
	StopPeriodicReporting()
	GetShutdownSummary() ShutdownStatistics
	DisplayShutdownSummary()
}

// StatisticsTrackerImpl implements the StatisticsTracker interface
type StatisticsTrackerImpl struct {
	mu               sync.RWMutex
	logger           Logger
	status           WatchStatus
	startTime        time.Time
	periodicTicker   *time.Ticker
	periodicDone     chan bool
	periodicRunning  bool
}

// NewStatisticsTracker creates a new statistics tracker instance
func NewStatisticsTracker(logger Logger) StatisticsTracker {
	return &StatisticsTrackerImpl{
		logger:    logger,
		startTime: time.Now(),
		status: WatchStatus{
			IsRunning:       true,
			WatchedPaths:    []string{},
			ProcessedFiles:  0,
			ErrorCount:      0,
			StartTime:       time.Now(),
			LastActivity:    time.Time{}, // Zero value indicates no activity yet
			InProgressTasks: 0,
		},
		periodicDone: make(chan bool),
	}
}

// IncrementProcessedFiles increments the count of successfully processed files
func (s *StatisticsTrackerImpl) IncrementProcessedFiles() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.status.ProcessedFiles++
	s.status.LastActivity = time.Now()
}

// IncrementErrors increments the error count
func (s *StatisticsTrackerImpl) IncrementErrors() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.status.ErrorCount++
	s.status.LastActivity = time.Now()
}

// UpdateLastActivity updates the last activity timestamp
func (s *StatisticsTrackerImpl) UpdateLastActivity() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.status.LastActivity = time.Now()
}

// SetInProgressTasks sets the number of tasks currently in progress
func (s *StatisticsTrackerImpl) SetInProgressTasks(count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.status.InProgressTasks = count
}

// GetStatistics returns the current watch statistics
func (s *StatisticsTrackerImpl) GetStatistics() WatchStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy of the status to avoid race conditions
	return WatchStatus{
		IsRunning:       s.status.IsRunning,
		WatchedPaths:    append([]string(nil), s.status.WatchedPaths...),
		ProcessedFiles:  s.status.ProcessedFiles,
		ErrorCount:      s.status.ErrorCount,
		StartTime:       s.status.StartTime,
		LastActivity:    s.status.LastActivity,
		InProgressTasks: s.status.InProgressTasks,
	}
}

// ReportProgress logs current progress statistics
func (s *StatisticsTrackerImpl) ReportProgress() {
	s.mu.RLock()
	runtime := time.Since(s.status.StartTime)
	processedFiles := s.status.ProcessedFiles
	errorCount := s.status.ErrorCount
	inProgressTasks := s.status.InProgressTasks
	s.mu.RUnlock()
	
	message := fmt.Sprintf("Progress update: %d files processed, %d errors, %d tasks in progress, running for %s",
		processedFiles,
		errorCount,
		inProgressTasks,
		formatDuration(runtime))
	
	s.logger.WithContext("processed", fmt.Sprintf("%d", processedFiles)).
		WithContext("errors", fmt.Sprintf("%d", errorCount)).
		WithContext("in_progress", fmt.Sprintf("%d", inProgressTasks)).
		WithContext("runtime", formatDuration(runtime)).
		Info(message)
}

// StartPeriodicReporting begins periodic progress reporting
func (s *StatisticsTrackerImpl) StartPeriodicReporting(interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.periodicRunning {
		return // Already running
	}
	
	s.periodicTicker = time.NewTicker(interval)
	s.periodicRunning = true
	
	go func() {
		for {
			select {
			case <-s.periodicTicker.C:
				s.ReportProgress()
			case <-s.periodicDone:
				return
			}
		}
	}()
}

// StopPeriodicReporting stops periodic progress reporting
func (s *StatisticsTrackerImpl) StopPeriodicReporting() {
	s.mu.Lock()
	if !s.periodicRunning {
		s.mu.Unlock()
		return // Not running
	}
	
	s.periodicTicker.Stop()
	s.periodicRunning = false
	s.mu.Unlock()
	
	// Send done signal without holding the lock to avoid deadlock
	s.periodicDone <- true
}

// GetShutdownSummary returns statistics formatted for shutdown summary
func (s *StatisticsTrackerImpl) GetShutdownSummary() ShutdownStatistics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	now := time.Now()
	return ShutdownStatistics{
		ProcessedFiles: s.status.ProcessedFiles,
		ErrorCount:     s.status.ErrorCount,
		StartTime:      s.status.StartTime,
		ShutdownTime:   now,
		WatchedPaths:    append([]string(nil), s.status.WatchedPaths...),
		InProgressTasks: s.status.InProgressTasks,
		TotalRuntime:    now.Sub(s.status.StartTime),
	}
}

// DisplayShutdownSummary logs the final session summary
func (s *StatisticsTrackerImpl) DisplayShutdownSummary() {
	summary := s.GetShutdownSummary()
	
	message := fmt.Sprintf("Watch session summary: %d files processed, %d errors, Total runtime: %s",
		summary.ProcessedFiles,
		summary.ErrorCount,
		formatDuration(summary.TotalRuntime))
	
	// Always display shutdown summary, even in quiet mode
	s.logger.WithContext("processed", fmt.Sprintf("%d", summary.ProcessedFiles)).
		WithContext("errors", fmt.Sprintf("%d", summary.ErrorCount)).
		WithContext("runtime", formatDuration(summary.TotalRuntime)).
		WithContext("paths_watched", fmt.Sprintf("%d", len(summary.WatchedPaths))).
		Important(message)
	
	// If there were watched paths, list them
	if len(summary.WatchedPaths) > 0 {
		s.logger.WithContext("count", fmt.Sprintf("%d", len(summary.WatchedPaths))).
			Important("Watched paths during session")
		for _, path := range summary.WatchedPaths {
			s.logger.WithContext("path", path).Important("  - Watched")
		}
	}
}