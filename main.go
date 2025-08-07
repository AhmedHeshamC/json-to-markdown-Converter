package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"json-to-markdown-converter/converter"
	"json-to-markdown-converter/watch"
)

// WatchFlags holds all watch-related command line flags
type WatchFlags struct {
	Watch         bool
	WatchDir      string
	WatchPaths    []string
	Recursive     bool
	OutputDir     string
	Pattern       string
	Quiet         bool
	DebounceDelay time.Duration
	MaxConcurrent int
}

func main() {
	// Parse command line arguments
	watchFlags, err := parseWatchFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing arguments: %v\n", err)
		printUsage()
		os.Exit(1)
	}

	// Check if we're in watch mode
	if watchFlags.Watch || watchFlags.WatchDir != "" {
		err := initializeWatchMode(watchFlags)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing watch mode: %v\n", err)
			os.Exit(1)
		}
		return // Watch mode runs indefinitely, so we don't continue to single conversion
	}

	// Original single conversion mode
	var input []byte
	var outputFile string

	// Parse command line arguments for single conversion
	args := os.Args[1:]
	var inputFile string

	// Parse arguments for input file and output file
	for i, arg := range args {
		if arg == "-o" || arg == "--output" {
			if i+1 < len(args) {
				outputFile = args[i+1]
			} else {
				fmt.Fprintf(os.Stderr, "Error: -o/--output flag requires a filename\n")
				printUsage()
				os.Exit(1)
			}
		} else if !contains(args[:i], "-o") && !contains(args[:i], "--output") && arg != outputFile && !isWatchFlag(arg) {
			inputFile = arg
		}
	}

	// Read input
	if inputFile != "" {
		// Read from file
		input, err = os.ReadFile(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", inputFile, err)
			os.Exit(1)
		}
	} else {
		// Read from stdin
		input, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
			os.Exit(1)
		}
	}

	// Parse JSON
	var jsonData interface{}
	err = json.Unmarshal(input, &jsonData)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	// Convert to Markdown
	converter := converter.NewJsonToMarkdownConverter()
	markdown, err := converter.Convert(jsonData)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting to Markdown: %v\n", err)
		os.Exit(1)
	}

	// Output to file or stdout
	if outputFile != "" {
		err = os.WriteFile(outputFile, []byte(markdown), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to file %s: %v\n", outputFile, err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Successfully converted JSON to Markdown and saved to %s\n", outputFile)
	} else {
		// Output to stdout
		fmt.Print(markdown)
	}
}

// Helper function to check if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Helper function to check if an argument is a watch-related flag
func isWatchFlag(arg string) bool {
	watchFlags := []string{
		"--watch", "--watch-dir", "--recursive", "--output-dir",
		"--pattern", "--quiet", "--debounce", "--help", "-h",
	}
	for _, flag := range watchFlags {
		if arg == flag {
			return true
		}
	}
	return false
}

// parseWatchFlags parses command line arguments for watch mode flags
func parseWatchFlags() (WatchFlags, error) {
	flags := WatchFlags{
		DebounceDelay: 500 * time.Millisecond, // Default debounce delay
		MaxConcurrent: 4,                      // Default max concurrent conversions
	}

	args := os.Args[1:]
	
	for i := 0; i < len(args); i++ {
		arg := args[i]
		
		switch arg {
		case "--help", "-h":
			printUsage()
			os.Exit(0)
		case "--watch":
			flags.Watch = true
			// Collect all non-flag arguments as watch paths
			for j := i + 1; j < len(args) && !strings.HasPrefix(args[j], "-"); j++ {
				flags.WatchPaths = append(flags.WatchPaths, args[j])
				i = j
			}
		case "--watch-dir":
			if i+1 >= len(args) {
				return flags, fmt.Errorf("--watch-dir flag requires a directory path")
			}
			flags.WatchDir = args[i+1]
			i++
		case "--recursive":
			flags.Recursive = true
		case "--output-dir":
			if i+1 >= len(args) {
				return flags, fmt.Errorf("--output-dir flag requires a directory path")
			}
			flags.OutputDir = args[i+1]
			i++
		case "--pattern":
			if i+1 >= len(args) {
				return flags, fmt.Errorf("--pattern flag requires a glob pattern")
			}
			flags.Pattern = args[i+1]
			i++
		case "--quiet":
			flags.Quiet = true
		case "--debounce":
			if i+1 >= len(args) {
				return flags, fmt.Errorf("--debounce flag requires a duration")
			}
			duration, err := time.ParseDuration(args[i+1])
			if err != nil {
				return flags, fmt.Errorf("invalid debounce duration '%s': %v", args[i+1], err)
			}
			flags.DebounceDelay = duration
			i++
		}
	}

	return flags, validateWatchFlags(flags)
}

// validateWatchFlags validates the parsed watch flags for consistency and security
func validateWatchFlags(flags WatchFlags) error {
	// Check for conflicting flags
	if flags.Watch && flags.WatchDir != "" {
		return fmt.Errorf("cannot specify both --watch and --watch-dir")
	}

	// Validate watch paths if --watch is specified
	if flags.Watch && len(flags.WatchPaths) == 0 {
		return fmt.Errorf("--watch flag requires at least one file path")
	}

	// Security validation for watch paths
	for _, path := range flags.WatchPaths {
		if err := watch.ValidatePath(path); err != nil {
			return fmt.Errorf("invalid watch path '%s': %v", path, err)
		}
	}

	// Security validation for watch directory
	if flags.WatchDir != "" {
		if err := watch.ValidatePath(flags.WatchDir); err != nil {
			return fmt.Errorf("invalid watch directory '%s': %v", flags.WatchDir, err)
		}
	}

	// Security validation for output directory
	if flags.OutputDir != "" {
		if err := watch.ValidatePath(flags.OutputDir); err != nil {
			return fmt.Errorf("invalid output directory '%s': %v", flags.OutputDir, err)
		}
	}

	// Validate pattern (basic validation - patterns can contain special characters)
	if flags.Pattern != "" && len(flags.Pattern) > watch.MaxPathLength {
		return fmt.Errorf("pattern too long (max %d characters)", watch.MaxPathLength)
	}

	// Validate debounce delay
	if flags.DebounceDelay < 0 {
		return fmt.Errorf("debounce delay cannot be negative")
	}

	// Validate max concurrent
	if flags.MaxConcurrent < 0 {
		return fmt.Errorf("max concurrent cannot be negative")
	}

	return nil
}

// Print usage information
func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS] [input-file]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nSingle Conversion Mode:\n")
	fmt.Fprintf(os.Stderr, "  input-file          JSON file to convert (optional, reads from stdin if not provided)\n")
	fmt.Fprintf(os.Stderr, "  -o, --output FILE   Output markdown to FILE instead of stdout\n")
	fmt.Fprintf(os.Stderr, "\nWatch Mode Options:\n")
	fmt.Fprintf(os.Stderr, "  --watch FILE...     Watch specified JSON files for changes\n")
	fmt.Fprintf(os.Stderr, "  --watch-dir DIR     Watch all JSON files in directory\n")
	fmt.Fprintf(os.Stderr, "  --recursive         Watch subdirectories recursively (use with --watch-dir)\n")
	fmt.Fprintf(os.Stderr, "  --output-dir DIR    Output directory for converted files\n")
	fmt.Fprintf(os.Stderr, "  --pattern PATTERN   Glob pattern for file filtering (e.g., '*.json')\n")
	fmt.Fprintf(os.Stderr, "  --quiet             Suppress non-error output\n")
	fmt.Fprintf(os.Stderr, "  --debounce DURATION Debounce delay before processing changes (default: 500ms)\n")
	fmt.Fprintf(os.Stderr, "\nGeneral Options:\n")
	fmt.Fprintf(os.Stderr, "  -h, --help          Show this help message\n")
	fmt.Fprintf(os.Stderr, "\nSingle Conversion Examples:\n")
	fmt.Fprintf(os.Stderr, "  %s data.json                    # Convert data.json and output to stdout\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s data.json -o output.md       # Convert data.json and save to output.md\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  echo '{\"key\":\"value\"}' | %s -o result.md  # Convert stdin and save to result.md\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nWatch Mode Examples:\n")
	fmt.Fprintf(os.Stderr, "  %s --watch input.json           # Watch input.json for changes\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./data           # Watch all JSON files in ./data directory\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./src --recursive --pattern '*.json' --output-dir ./docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch input.json --quiet --debounce 1s\n", os.Args[0])
}

// createWatchConfig creates a WatchConfig from parsed command line flags
func createWatchConfig(flags WatchFlags) (watch.WatchConfig, error) {
	var config watch.WatchConfig

	// Determine paths to watch
	if flags.Watch {
		if len(flags.WatchPaths) == 0 {
			return config, fmt.Errorf("no paths specified for watch mode")
		}
		config.Paths = flags.WatchPaths
	} else if flags.WatchDir != "" {
		config.Paths = []string{flags.WatchDir}
	} else {
		return config, fmt.Errorf("neither --watch nor --watch-dir specified")
	}

	// Set configuration options
	config.Recursive = flags.Recursive
	config.OutputDir = flags.OutputDir
	config.Pattern = flags.Pattern
	config.Quiet = flags.Quiet
	config.DebounceDelay = flags.DebounceDelay
	config.MaxConcurrent = flags.MaxConcurrent

	// Set default ignore patterns for common temporary files
	config.IgnorePatterns = []string{
		"*.tmp",
		"*.swp",
		"*.swo",
		"*~",
		".#*",
		"#*#",
		".DS_Store",
		"Thumbs.db",
		"*.log",
		"*.lock",
		"*.pid",
	}

	return config, nil
}

// initializeWatchMode initializes and starts the watch mode
func initializeWatchMode(flags WatchFlags) error {
	// Create watch configuration from flags
	config, err := createWatchConfig(flags)
	if err != nil {
		return fmt.Errorf("failed to create watch configuration: %v", err)
	}

	// Validate the configuration
	if err := validateWatchConfig(config); err != nil {
		return fmt.Errorf("invalid watch configuration: %v", err)
	}

	// Create watch manager
	manager := watch.NewWatchManager()

	// Display startup information
	if !config.Quiet {
		fmt.Printf("Starting watch mode...\n")
		fmt.Printf("Watching paths: %v\n", config.Paths)
		if config.Recursive {
			fmt.Printf("Recursive watching enabled\n")
		}
		if config.OutputDir != "" {
			fmt.Printf("Output directory: %s\n", config.OutputDir)
		}
		if config.Pattern != "" {
			fmt.Printf("File pattern: %s\n", config.Pattern)
		}
		fmt.Printf("Debounce delay: %v\n", config.DebounceDelay)
		fmt.Printf("Max concurrent conversions: %d\n", config.MaxConcurrent)
		fmt.Printf("Press Ctrl+C to stop watching...\n\n")
	}

	// Setup graceful shutdown handling
	signalHandler := manager.SetupGracefulShutdown()
	
	// Start signal handling in a goroutine
	go signalHandler.Start()
	
	// Start watching
	err = manager.StartWatching(config)
	if err != nil {
		return fmt.Errorf("failed to start watching: %v", err)
	}

	// Wait for graceful shutdown
	manager.WaitForShutdown()
	return nil
}

// validateWatchConfig validates the watch configuration with security-first approach
func validateWatchConfig(config watch.WatchConfig) error {
	if len(config.Paths) == 0 {
		return fmt.Errorf("no paths specified for watching")
	}

	for _, path := range config.Paths {
		if path == "" {
			return fmt.Errorf("empty path specified")
		}
		
		// Security validation first - use the watch package's security functions
		if err := watch.ValidatePath(path); err != nil {
			return fmt.Errorf("invalid path '%s': %v", path, err)
		}
		
		// Check if path exists after security validation
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", path)
		}
	}

	if config.DebounceDelay < 0 {
		return fmt.Errorf("debounce delay cannot be negative")
	}

	if config.MaxConcurrent <= 0 {
		return fmt.Errorf("max concurrent must be positive")
	}

	// Validate output directory if specified
	if config.OutputDir != "" {
		if err := watch.ValidatePath(config.OutputDir); err != nil {
			return fmt.Errorf("invalid output directory '%s': %v", config.OutputDir, err)
		}
	}

	// Validate pattern if specified
	if config.Pattern != "" {
		if err := watch.ValidatePath(config.Pattern); err != nil {
			return fmt.Errorf("invalid pattern '%s': %v", config.Pattern, err)
		}
	}

	return nil
}