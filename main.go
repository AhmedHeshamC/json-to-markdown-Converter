package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"json-to-markdown-converter/converter"
)

func main() {
	var input []byte
	var err error
	var outputFile string

	// Parse command line arguments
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
		} else if !contains(args[:i], "-o") && !contains(args[:i], "--output") && arg != outputFile {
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

// Print usage information
func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [input-file] [-o|--output output-file]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nOptions:\n")
	fmt.Fprintf(os.Stderr, "  input-file          JSON file to convert (optional, reads from stdin if not provided)\n")
	fmt.Fprintf(os.Stderr, "  -o, --output FILE   Output markdown to FILE instead of stdout\n")
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  %s data.json                    # Convert data.json and output to stdout\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s data.json -o output.md       # Convert data.json and save to output.md\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  echo '{\"key\":\"value\"}' | %s -o result.md  # Convert stdin and save to result.md\n", os.Args[0])
}