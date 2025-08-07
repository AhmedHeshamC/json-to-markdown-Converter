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
		"--pattern", "--quiet", "--debounce", "--help", "-h", "--version", "-v",
		"--help-watch", "--help-examples", "--help-troubleshooting",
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
		case "--version", "-v":
			printVersion()
			os.Exit(0)
		case "--help-watch":
			printWatchHelp()
			os.Exit(0)
		case "--help-examples":
			printExamplesHelp()
			os.Exit(0)
		case "--help-troubleshooting":
			printTroubleshootingHelp()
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
	printHeader()
	printBasicUsage()
	printOptions()
	printExamples()
	printPerformanceTuning()
	printErrorCodes()
	printTroubleshooting()
}

// printHeader prints the application header and description
func printHeader() {
	fmt.Fprintf(os.Stderr, "JSON to Markdown Converter v1.0.0\n")
	fmt.Fprintf(os.Stderr, "A tool for converting JSON data to well-formatted Markdown with real-time watch capabilities.\n\n")
}

// printBasicUsage prints the basic usage syntax
func printBasicUsage() {
	fmt.Fprintf(os.Stderr, "USAGE:\n")
	fmt.Fprintf(os.Stderr, "  %s [OPTIONS] [input-file]\n\n", os.Args[0])
}

// printOptions prints all available command-line options
func printOptions() {
	fmt.Fprintf(os.Stderr, "OPTIONS:\n\n")
	
	fmt.Fprintf(os.Stderr, "Single Conversion Mode:\n")
	fmt.Fprintf(os.Stderr, "  input-file              JSON file to convert (reads from stdin if not provided)\n")
	fmt.Fprintf(os.Stderr, "  -o, --output FILE       Output markdown to FILE instead of stdout\n\n")
	
	fmt.Fprintf(os.Stderr, "Watch Mode:\n")
	fmt.Fprintf(os.Stderr, "  --watch FILE...         Watch specified JSON files for changes\n")
	fmt.Fprintf(os.Stderr, "  --watch-dir DIR         Watch all JSON files in directory\n")
	fmt.Fprintf(os.Stderr, "  --recursive             Watch subdirectories recursively (use with --watch-dir)\n")
	fmt.Fprintf(os.Stderr, "  --output-dir DIR        Output directory for converted files\n")
	fmt.Fprintf(os.Stderr, "  --pattern PATTERN       Glob pattern for file filtering (e.g., '*.json')\n")
	fmt.Fprintf(os.Stderr, "  --quiet                 Suppress non-error output\n")
	fmt.Fprintf(os.Stderr, "  --debounce DURATION     Debounce delay before processing (default: 500ms)\n\n")
	
	fmt.Fprintf(os.Stderr, "General:\n")
	fmt.Fprintf(os.Stderr, "  -h, --help              Show this help message\n")
	fmt.Fprintf(os.Stderr, "  -v, --version           Show version information\n")
	fmt.Fprintf(os.Stderr, "  --help-watch            Show detailed watch mode help\n")
	fmt.Fprintf(os.Stderr, "  --help-examples         Show comprehensive examples\n")
	fmt.Fprintf(os.Stderr, "  --help-troubleshooting  Show troubleshooting guide\n\n")
}

// printExamples prints comprehensive usage examples
func printExamples() {
	fmt.Fprintf(os.Stderr, "EXAMPLES:\n\n")
	
	fmt.Fprintf(os.Stderr, "Single Conversion:\n")
	fmt.Fprintf(os.Stderr, "  %s data.json                           # Convert to stdout\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s data.json -o output.md              # Convert to file\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  echo '{\"key\":\"value\"}' | %s           # Convert from stdin\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  curl -s api.com/data | %s -o result.md # Convert API response\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Watch Mode - Basic:\n")
	fmt.Fprintf(os.Stderr, "  %s --watch config.json                 # Watch single file\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch file1.json file2.json      # Watch multiple files\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./data                  # Watch directory\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./src --recursive       # Watch recursively\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Watch Mode - Advanced:\n")
	fmt.Fprintf(os.Stderr, "  # Development workflow\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./api --pattern '*.json' --output-dir ./docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # Fast response for active development\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./dev --debounce 200ms --quiet\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
}

// printPerformanceTuning prints performance tuning recommendations
func printPerformanceTuning() {
	fmt.Fprintf(os.Stderr, "PERFORMANCE TUNING:\n\n")
	
	fmt.Fprintf(os.Stderr, "Debounce Delay Guidelines:\n")
	fmt.Fprintf(os.Stderr, "  Fast response (100-200ms)    - Development environments\n")
	fmt.Fprintf(os.Stderr, "  Balanced (500ms, default)    - General use\n")
	fmt.Fprintf(os.Stderr, "  Conservative (1-2s)          - High-frequency changes or limited resources\n\n")
	
	fmt.Fprintf(os.Stderr, "Resource Optimization:\n")
	fmt.Fprintf(os.Stderr, "  --pattern '*.json'           - Limit file scope with patterns\n")
	fmt.Fprintf(os.Stderr, "  --debounce 2s                - Reduce processing frequency\n")
	fmt.Fprintf(os.Stderr, "  --quiet                      - Minimize output overhead\n")
	fmt.Fprintf(os.Stderr, "  Avoid deep recursion         - Use specific directories when possible\n\n")
}

// printErrorCodes prints error codes and their meanings
func printErrorCodes() {
	fmt.Fprintf(os.Stderr, "ERROR CODES:\n\n")
	
	fmt.Fprintf(os.Stderr, "Exit Codes:\n")
	fmt.Fprintf(os.Stderr, "  0    Success\n")
	fmt.Fprintf(os.Stderr, "  1    General error (invalid arguments, file not found, etc.)\n\n")
	
	fmt.Fprintf(os.Stderr, "Error Categories:\n")
	fmt.Fprintf(os.Stderr, "  [FileSystem:*]      File system operation errors\n")
	fmt.Fprintf(os.Stderr, "  [Conversion:*]      JSON to Markdown conversion errors\n")
	fmt.Fprintf(os.Stderr, "  [WatchSystem:*]     Watch system failures\n")
	fmt.Fprintf(os.Stderr, "  [Configuration:*]   Invalid configuration parameters\n")
	fmt.Fprintf(os.Stderr, "  [Permission:*]      Access permission errors\n")
	fmt.Fprintf(os.Stderr, "  [Resource:*]        System resource exhaustion\n\n")
}

// printTroubleshooting prints common troubleshooting steps
func printTroubleshooting() {
	fmt.Fprintf(os.Stderr, "TROUBLESHOOTING:\n\n")
	
	fmt.Fprintf(os.Stderr, "Common Issues:\n")
	fmt.Fprintf(os.Stderr, "  \"Permission denied\"          - Check file permissions: ls -la\n")
	fmt.Fprintf(os.Stderr, "  \"Too many open files\"       - Increase limit: ulimit -n 4096\n")
	fmt.Fprintf(os.Stderr, "  \"No space left\"             - Check disk space: df -h\n")
	fmt.Fprintf(os.Stderr, "  \"Invalid JSON\"              - Validate JSON: cat file.json | python -m json.tool\n")
	fmt.Fprintf(os.Stderr, "  \"Failed to start watching\"  - Verify paths exist and are readable\n\n")
	
	fmt.Fprintf(os.Stderr, "For detailed help:\n")
	fmt.Fprintf(os.Stderr, "  %s --help-watch            - Watch mode detailed help\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --help-examples         - Comprehensive examples\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --help-troubleshooting  - Detailed troubleshooting guide\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nFor more help, see the README.md file or visit the project repository.\n")
}

// printVersion prints version information
func printVersion() {
	fmt.Printf("JSON to Markdown Converter v1.0.0\n")
	fmt.Printf("Built with Go %s\n", "1.24.4")
	fmt.Printf("Features: Single conversion, Watch mode, Recursive monitoring, Pattern filtering\n")
	fmt.Printf("Repository: https://github.com/your-org/json-to-markdown-converter\n")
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

// printWatchHelp prints detailed help for watch mode
func printWatchHelp() {
	fmt.Fprintf(os.Stderr, "WATCH MODE DETAILED HELP\n")
	fmt.Fprintf(os.Stderr, "========================\n\n")
	
	fmt.Fprintf(os.Stderr, "Watch mode automatically monitors JSON files for changes and converts them to Markdown.\n")
	fmt.Fprintf(os.Stderr, "It supports both individual file watching and directory monitoring with various options.\n\n")
	
	fmt.Fprintf(os.Stderr, "WATCH MODE OPTIONS:\n\n")
	fmt.Fprintf(os.Stderr, "--watch FILE...         Watch specific JSON files\n")
	fmt.Fprintf(os.Stderr, "                        Example: --watch config.json data.json\n")
	fmt.Fprintf(os.Stderr, "                        • Monitors specified files for changes\n")
	fmt.Fprintf(os.Stderr, "                        • Supports multiple files\n")
	fmt.Fprintf(os.Stderr, "                        • Files must exist at startup\n\n")
	
	fmt.Fprintf(os.Stderr, "--watch-dir DIR         Watch all JSON files in directory\n")
	fmt.Fprintf(os.Stderr, "                        Example: --watch-dir ./data\n")
	fmt.Fprintf(os.Stderr, "                        • Monitors all JSON files in directory\n")
	fmt.Fprintf(os.Stderr, "                        • Automatically detects new files\n")
	fmt.Fprintf(os.Stderr, "                        • Directory must exist at startup\n\n")
	
	fmt.Fprintf(os.Stderr, "--recursive             Enable recursive directory watching\n")
	fmt.Fprintf(os.Stderr, "                        Example: --watch-dir ./src --recursive\n")
	fmt.Fprintf(os.Stderr, "                        • Monitors subdirectories\n")
	fmt.Fprintf(os.Stderr, "                        • Detects new subdirectories\n")
	fmt.Fprintf(os.Stderr, "                        • Use with caution on large directory trees\n\n")
	
	fmt.Fprintf(os.Stderr, "--output-dir DIR        Specify output directory\n")
	fmt.Fprintf(os.Stderr, "                        Example: --output-dir ./docs\n")
	fmt.Fprintf(os.Stderr, "                        • All converted files go to this directory\n")
	fmt.Fprintf(os.Stderr, "                        • Preserves relative path structure\n")
	fmt.Fprintf(os.Stderr, "                        • Creates directory if it doesn't exist\n\n")
	
	fmt.Fprintf(os.Stderr, "--pattern PATTERN       Filter files using glob patterns\n")
	fmt.Fprintf(os.Stderr, "                        Example: --pattern 'config*.json'\n")
	fmt.Fprintf(os.Stderr, "                        • Supports standard glob patterns\n")
	fmt.Fprintf(os.Stderr, "                        • Use quotes to prevent shell expansion\n")
	fmt.Fprintf(os.Stderr, "                        • Improves performance on large directories\n\n")
	
	fmt.Fprintf(os.Stderr, "--debounce DURATION     Set debounce delay\n")
	fmt.Fprintf(os.Stderr, "                        Example: --debounce 1s\n")
	fmt.Fprintf(os.Stderr, "                        • Prevents excessive processing\n")
	fmt.Fprintf(os.Stderr, "                        • Supports: ms, s, m, h units\n")
	fmt.Fprintf(os.Stderr, "                        • Default: 500ms\n\n")
	
	fmt.Fprintf(os.Stderr, "--quiet                 Suppress non-error output\n")
	fmt.Fprintf(os.Stderr, "                        Example: --quiet\n")
	fmt.Fprintf(os.Stderr, "                        • Reduces output noise\n")
	fmt.Fprintf(os.Stderr, "                        • Still shows errors\n")
	fmt.Fprintf(os.Stderr, "                        • Useful for background processing\n\n")
	
	fmt.Fprintf(os.Stderr, "WATCH MODE BEHAVIOR:\n\n")
	fmt.Fprintf(os.Stderr, "File Detection:\n")
	fmt.Fprintf(os.Stderr, "• Monitors Write, Create, Remove, and Rename events\n")
	fmt.Fprintf(os.Stderr, "• Automatically ignores temporary files (*.tmp, *.swp, etc.)\n")
	fmt.Fprintf(os.Stderr, "• Handles rapid successive changes with debouncing\n\n")
	
	fmt.Fprintf(os.Stderr, "Output Management:\n")
	fmt.Fprintf(os.Stderr, "• Generates .md files with same base name as .json files\n")
	fmt.Fprintf(os.Stderr, "• Preserves directory structure in output\n")
	fmt.Fprintf(os.Stderr, "• Overwrites existing output files\n\n")
	
	fmt.Fprintf(os.Stderr, "Error Handling:\n")
	fmt.Fprintf(os.Stderr, "• Continues watching after conversion errors\n")
	fmt.Fprintf(os.Stderr, "• Provides detailed error messages with suggestions\n")
	fmt.Fprintf(os.Stderr, "• Categorizes errors by type and severity\n\n")
	
	fmt.Fprintf(os.Stderr, "Shutdown:\n")
	fmt.Fprintf(os.Stderr, "• Press Ctrl+C for graceful shutdown\n")
	fmt.Fprintf(os.Stderr, "• Completes in-progress conversions\n")
	fmt.Fprintf(os.Stderr, "• Displays summary statistics\n\n")
}

// printExamplesHelp prints comprehensive examples
func printExamplesHelp() {
	fmt.Fprintf(os.Stderr, "COMPREHENSIVE EXAMPLES\n")
	fmt.Fprintf(os.Stderr, "======================\n\n")
	
	fmt.Fprintf(os.Stderr, "SINGLE CONVERSION EXAMPLES:\n\n")
	fmt.Fprintf(os.Stderr, "Basic file conversion:\n")
	fmt.Fprintf(os.Stderr, "  %s data.json                    # Output to stdout\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s data.json -o output.md       # Save to file\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Stdin processing:\n")
	fmt.Fprintf(os.Stderr, "  echo '{\"name\":\"John\"}' | %s                    # Process JSON string\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  cat config.json | %s -o config.md              # Process file via stdin\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  curl -s api.com/data.json | %s -o api-docs.md  # Process API response\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Batch processing:\n")
	fmt.Fprintf(os.Stderr, "  for f in *.json; do %s \"$f\" -o \"${f%%.json}.md\"; done\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  find . -name '*.json' -exec %s {} -o {}.md \\;\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "WATCH MODE EXAMPLES:\n\n")
	fmt.Fprintf(os.Stderr, "Basic watching:\n")
	fmt.Fprintf(os.Stderr, "  %s --watch config.json                          # Watch single file\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch file1.json file2.json               # Watch multiple files\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./data                           # Watch directory\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./src --recursive                # Watch recursively\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Development workflows:\n")
	fmt.Fprintf(os.Stderr, "  # API documentation generation\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./api-specs --pattern '*.json' --output-dir ./docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # Configuration documentation\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./config --pattern 'config*.json' --output-dir ./config-docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # Fast development feedback\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./dev --debounce 200ms --quiet\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Production workflows:\n")
	fmt.Fprintf(os.Stderr, "  # Stable processing with logging\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./production --debounce 2s --output-dir ./prod-docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # Background processing\n")
	fmt.Fprintf(os.Stderr, "  nohup %s --watch-dir ./data --quiet --output-dir ./output > watch.log 2>&1 &\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "Large project management:\n")
	fmt.Fprintf(os.Stderr, "  # Monitor specific file types\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./large-project --pattern 'schema*.json' --recursive\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # Process with resource limits\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./project --debounce 3s --quiet --pattern '*.json'\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	
	fmt.Fprintf(os.Stderr, "CI/CD integration:\n")
	fmt.Fprintf(os.Stderr, "  # Docker container\n")
	fmt.Fprintf(os.Stderr, "  docker run -v $(pwd):/data myapp %s --watch-dir /data --output-dir /data/docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  # GitHub Actions\n")
	fmt.Fprintf(os.Stderr, "  %s --watch-dir ./schemas --pattern '*.json' --output-dir ./generated-docs\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n")
}

// printTroubleshootingHelp prints detailed troubleshooting guide
func printTroubleshootingHelp() {
	fmt.Fprintf(os.Stderr, "TROUBLESHOOTING GUIDE\n")
	fmt.Fprintf(os.Stderr, "=====================\n\n")
	
	fmt.Fprintf(os.Stderr, "COMMON ERROR SCENARIOS:\n\n")
	
	fmt.Fprintf(os.Stderr, "1. Permission Denied Errors:\n")
	fmt.Fprintf(os.Stderr, "   Error: [Permission:High] Operation: watch | File: /path/to/file | Permission denied\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Diagnosis:\n")
	fmt.Fprintf(os.Stderr, "   • Check file permissions: ls -la /path/to/file\n")
	fmt.Fprintf(os.Stderr, "   • Check directory permissions: ls -la /path/to/\n")
	fmt.Fprintf(os.Stderr, "   • Verify user ownership: whoami\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Solutions:\n")
	fmt.Fprintf(os.Stderr, "   • Fix permissions: chmod 644 /path/to/file\n")
	fmt.Fprintf(os.Stderr, "   • Fix directory permissions: chmod 755 /path/to/directory\n")
	fmt.Fprintf(os.Stderr, "   • Change ownership: sudo chown $USER /path/to/file\n")
	fmt.Fprintf(os.Stderr, "   • Run with appropriate user privileges\n\n")
	
	fmt.Fprintf(os.Stderr, "2. Too Many Open Files:\n")
	fmt.Fprintf(os.Stderr, "   Error: [Resource:Critical] Operation: watch | Too many open files\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Diagnosis:\n")
	fmt.Fprintf(os.Stderr, "   • Check current limit: ulimit -n\n")
	fmt.Fprintf(os.Stderr, "   • Check open files: lsof | grep json2md | wc -l\n")
	fmt.Fprintf(os.Stderr, "   • Monitor file descriptors: ls /proc/$(pgrep json2md)/fd | wc -l\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Solutions:\n")
	fmt.Fprintf(os.Stderr, "   • Increase limit temporarily: ulimit -n 4096\n")
	fmt.Fprintf(os.Stderr, "   • Increase limit permanently: edit /etc/security/limits.conf\n")
	fmt.Fprintf(os.Stderr, "   • Reduce watched files using --pattern\n")
	fmt.Fprintf(os.Stderr, "   • Avoid deep recursive watching\n\n")
	
	fmt.Fprintf(os.Stderr, "3. Invalid JSON Errors:\n")
	fmt.Fprintf(os.Stderr, "   Error: [Conversion:Medium] Operation: convert | File: data.json | Invalid JSON syntax\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Diagnosis:\n")
	fmt.Fprintf(os.Stderr, "   • Validate JSON: cat data.json | python -m json.tool\n")
	fmt.Fprintf(os.Stderr, "   • Check for common issues: trailing commas, unquoted keys\n")
	fmt.Fprintf(os.Stderr, "   • Verify file encoding: file data.json\n")
	fmt.Fprintf(os.Stderr, "   \n")
	fmt.Fprintf(os.Stderr, "   Solutions:\n")
	fmt.Fprintf(os.Stderr, "   • Fix JSON syntax errors\n")
	fmt.Fprintf(os.Stderr, "   • Use JSON linter or formatter\n")
	fmt.Fprintf(os.Stderr, "   • Check file for corruption\n")
	fmt.Fprintf(os.Stderr, "   • Verify file is complete (not partially written)\n\n")
	
	fmt.Fprintf(os.Stderr, "DIAGNOSTIC WORKFLOW:\n\n")
	fmt.Fprintf(os.Stderr, "Step 1: Basic Validation\n")
	fmt.Fprintf(os.Stderr, "• Test single file conversion: %s test.json\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "• Verify JSON validity: cat test.json | python -m json.tool\n")
	fmt.Fprintf(os.Stderr, "• Check file permissions: ls -la test.json\n\n")
	
	fmt.Fprintf(os.Stderr, "Step 2: Watch Mode Testing\n")
	fmt.Fprintf(os.Stderr, "• Start with single file: %s --watch test.json\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "• Remove --quiet flag for verbose output\n")
	fmt.Fprintf(os.Stderr, "• Test file modification: echo '{\"test\": true}' > test.json\n\n")
	
	fmt.Fprintf(os.Stderr, "Step 3: System Resource Check\n")
	fmt.Fprintf(os.Stderr, "• Check limits: ulimit -a\n")
	fmt.Fprintf(os.Stderr, "• Check disk space: df -h\n")
	fmt.Fprintf(os.Stderr, "• Check memory: free -h\n")
	fmt.Fprintf(os.Stderr, "• Check load: uptime\n\n")
	
	fmt.Fprintf(os.Stderr, "For additional help:\n")
	fmt.Fprintf(os.Stderr, "• Check the README.md file for detailed documentation\n")
	fmt.Fprintf(os.Stderr, "• Visit the project repository for latest updates\n")
	fmt.Fprintf(os.Stderr, "• Report issues with detailed error messages and system information\n")
}