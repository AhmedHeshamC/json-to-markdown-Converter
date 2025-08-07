package watch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// OutputManager handles output directory creation and file path generation
type OutputManager struct {
	outputDir string
}

// NewOutputManager creates a new output manager with the specified output directory
func NewOutputManager(outputDir string) *OutputManager {
	if outputDir == "" {
		outputDir = "."
	}
	
	return &OutputManager{
		outputDir: outputDir,
	}
}

// GenerateOutputPath generates an output file path from an input file path
func (om *OutputManager) GenerateOutputPath(inputPath string) (string, error) {
	if inputPath == "" {
		return "", errors.New("input path cannot be empty")
	}
	
	// Get the base filename without extension
	filename := filepath.Base(inputPath)
	
	// Remove extension and add .md
	nameWithoutExt := strings.TrimSuffix(filename, filepath.Ext(filename))
	outputFilename := nameWithoutExt + ".md"
	
	// For relative paths, preserve the directory structure
	if !filepath.IsAbs(inputPath) {
		// Get the directory part of the input path
		inputDir := filepath.Dir(inputPath)
		if inputDir != "." {
			// Preserve directory structure in output
			return filepath.Join(om.outputDir, inputDir, outputFilename), nil
		}
	}
	
	// For absolute paths or files in current directory, just use the filename
	return filepath.Join(om.outputDir, outputFilename), nil
}

// EnsureOutputDir creates the output directory structure for the given file path
func (om *OutputManager) EnsureOutputDir(filePath string) error {
	if filePath == "" {
		return errors.New("file path cannot be empty")
	}
	
	// Get the directory part of the file path
	dir := filepath.Dir(filePath)
	
	// Create the directory structure with appropriate permissions
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}
	
	return nil
}

// GetOutputDir returns the current output directory
func (om *OutputManager) GetOutputDir() string {
	return om.outputDir
}

// SetOutputDir updates the output directory
func (om *OutputManager) SetOutputDir(outputDir string) {
	if outputDir == "" {
		outputDir = "."
	}
	om.outputDir = outputDir
}

// IsValidOutputPath checks if the given path is valid for output
func (om *OutputManager) IsValidOutputPath(path string) bool {
	if path == "" {
		return false
	}
	
	// Basic validation - check for obviously invalid characters
	// This is a simple check; more sophisticated validation could be added
	invalidChars := []string{"\x00"} // Null character is invalid on most filesystems
	
	for _, char := range invalidChars {
		if strings.Contains(path, char) {
			return false
		}
	}
	
	return true
}

// CreateOutputFile creates the output file and ensures its directory exists
func (om *OutputManager) CreateOutputFile(outputPath string, content string) error {
	if !om.IsValidOutputPath(outputPath) {
		return errors.New("invalid output path")
	}
	
	// Ensure the output directory exists
	err := om.EnsureOutputDir(outputPath)
	if err != nil {
		return err
	}
	
	// Write the content to the file
	err = os.WriteFile(outputPath, []byte(content), 0644)
	if err != nil {
		return err
	}
	
	return nil
}

// GetRelativeOutputPath returns the output path relative to the output directory
func (om *OutputManager) GetRelativeOutputPath(inputPath string) (string, error) {
	outputPath, err := om.GenerateOutputPath(inputPath)
	if err != nil {
		return "", err
	}
	
	// If the output directory is absolute, make the result relative to it
	if filepath.IsAbs(om.outputDir) {
		relPath, err := filepath.Rel(om.outputDir, outputPath)
		if err != nil {
			return outputPath, nil // Return absolute path if relative calculation fails
		}
		return relPath, nil
	}
	
	return outputPath, nil
}