package watch

import (
	"fmt"
	"time"
)

// StatusReporter defines the interface for real-time status reporting
type StatusReporter interface {
	ReportStartup(config WatchConfig)
	ReportFileChange(event FileEvent)
	ReportConversionStart(inputPath, outputPath string)
	ReportConversionSuccess(inputPath, outputPath string, duration time.Duration)
	ReportConversionError(inputPath string, err error)
	ReportWatchingStatus(status WatchStatus)
}

// StatusReporterImpl implements the StatusReporter interface
type StatusReporterImpl struct {
	logger Logger
}

// NewStatusReporter creates a new status reporter instance
func NewStatusReporter(logger Logger) StatusReporter {
	return &StatusReporterImpl{
		logger: logger,
	}
}

// ReportStartup displays information about watch mode startup
func (s *StatusReporterImpl) ReportStartup(config WatchConfig) {
	if config.Quiet {
		return
	}

	s.logger.Info("Starting watch mode")
	
	// Report watched paths
	if len(config.Paths) == 1 {
		s.logger.WithContext("path", config.Paths[0]).Info("Watching path")
	} else {
		s.logger.WithContext("count", fmt.Sprintf("%d", len(config.Paths))).Info("Watching multiple paths")
		for _, path := range config.Paths {
			s.logger.WithContext("path", path).Info("  - Watching")
		}
	}
	
	// Report configuration details
	if config.Recursive {
		s.logger.Info("Recursive directory monitoring enabled")
	}
	
	if config.Pattern != "" {
		s.logger.WithContext("pattern", config.Pattern).Info("File pattern filter active")
	}
	
	if config.OutputDir != "" {
		s.logger.WithContext("output_dir", config.OutputDir).Info("Output directory configured")
	}
	
	if config.DebounceDelay > 0 {
		s.logger.WithContext("delay", formatDuration(config.DebounceDelay)).Info("Debounce delay configured")
	}
}

// ReportFileChange logs when a file system event is detected
func (s *StatusReporterImpl) ReportFileChange(event FileEvent) {
	operation := formatOperation(uint32(event.Operation))
	s.logger.WithContext("file", event.Path).
		WithContext("operation", operation).
		Info("File changed")
}

// ReportConversionStart logs when a conversion begins
func (s *StatusReporterImpl) ReportConversionStart(inputPath, outputPath string) {
	s.logger.WithContext("input", inputPath).
		WithContext("output", outputPath).
		Info("Converting file")
}

// ReportConversionSuccess logs successful conversion completion
func (s *StatusReporterImpl) ReportConversionSuccess(inputPath, outputPath string, duration time.Duration) {
	s.logger.WithContext("input", inputPath).
		WithContext("output", outputPath).
		WithContext("duration", formatDuration(duration)).
		Info("Successfully converted")
}

// ReportConversionError logs conversion failures
func (s *StatusReporterImpl) ReportConversionError(inputPath string, err error) {
	s.logger.WithContext("file", inputPath).
		WithContext("error", err.Error()).
		Error("Conversion failed")
}

// ReportWatchingStatus displays current watch system status
func (s *StatusReporterImpl) ReportWatchingStatus(status WatchStatus) {
	runtime := time.Since(status.StartTime)
	lastActivity := time.Since(status.LastActivity)
	
	message := fmt.Sprintf("Watch status: %d files processed, %d errors, %d paths watched, running for %s",
		status.ProcessedFiles,
		status.ErrorCount,
		len(status.WatchedPaths),
		formatDuration(runtime))
	
	logger := s.logger.WithContext("processed", fmt.Sprintf("%d", status.ProcessedFiles)).
		WithContext("errors", fmt.Sprintf("%d", status.ErrorCount)).
		WithContext("paths", fmt.Sprintf("%d", len(status.WatchedPaths))).
		WithContext("runtime", formatDuration(runtime))
	
	if !status.LastActivity.IsZero() {
		logger = logger.WithContext("last_activity", formatDuration(lastActivity)+" ago")
	}
	
	logger.Info(message)
}

// formatOperation converts fsnotify operation to human-readable string
func formatOperation(op uint32) string {
	switch op {
	case 1: // fsnotify.Create
		return "CREATE"
	case 2: // fsnotify.Write
		return "WRITE"
	case 4: // fsnotify.Remove
		return "REMOVE"
	case 8: // fsnotify.Rename
		return "RENAME"
	case 16: // fsnotify.Chmod
		return "CHMOD"
	default:
		return "UNKNOWN"
	}
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	
	if d < time.Minute {
		if d%time.Second == 0 {
			return fmt.Sprintf("%ds", int(d.Seconds()))
		}
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	
	if d < time.Hour {
		minutes := int(d.Minutes())
		seconds := int(d.Seconds()) % 60
		if seconds == 0 {
			return fmt.Sprintf("%dm", minutes)
		}
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	}
	
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	
	result := fmt.Sprintf("%dh", hours)
	if minutes > 0 {
		result += fmt.Sprintf("%dm", minutes)
	}
	if seconds > 0 {
		result += fmt.Sprintf("%ds", seconds)
	}
	
	return result
}