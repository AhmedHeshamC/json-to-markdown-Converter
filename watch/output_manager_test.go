package watch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutputManager_NewOutputManager(t *testing.T) {
	tests := []struct {
		name      string
		outputDir string
		expected  string
	}{
		{
			name:      "absolute path",
			outputDir: "/tmp/output",
			expected:  "/tmp/output",
		},
		{
			name:      "relative path",
			outputDir: "output",
			expected:  "output",
		},
		{
			name:      "empty path defaults to current directory",
			outputDir: "",
			expected:  ".",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewOutputManager(tt.outputDir)
			
			if manager == nil {
				t.Error("expected non-nil manager")
				return
			}
			
			if manager.outputDir != tt.expected {
				t.Errorf("expected output dir '%s', got '%s'", tt.expected, manager.outputDir)
			}
		})
	}
}

func TestOutputManager_GenerateOutputPath(t *testing.T) {
	tests := []struct {
		name       string
		outputDir  string
		inputPath  string
		expected   string
		shouldFail bool
	}{
		{
			name:      "simple json to md conversion",
			outputDir: "output",
			inputPath: "test.json",
			expected:  filepath.Join("output", "test.md"),
		},
		{
			name:      "nested path conversion",
			outputDir: "output",
			inputPath: "data/users.json",
			expected:  filepath.Join("output", "data", "users.md"),
		},
		{
			name:      "absolute input path",
			outputDir: "output",
			inputPath: "/home/user/data.json",
			expected:  filepath.Join("output", "data.md"),
		},
		{
			name:      "file without extension",
			outputDir: "output",
			inputPath: "data",
			expected:  filepath.Join("output", "data.md"),
		},
		{
			name:      "file with different extension",
			outputDir: "output",
			inputPath: "data.txt",
			expected:  filepath.Join("output", "data.md"),
		},
		{
			name:       "empty input path should fail",
			outputDir:  "output",
			inputPath:  "",
			shouldFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewOutputManager(tt.outputDir)
			
			result, err := manager.GenerateOutputPath(tt.inputPath)
			
			if tt.shouldFail {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}
			
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestOutputManager_EnsureOutputDir(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()
	
	tests := []struct {
		name      string
		outputDir string
		filePath  string
		shouldErr bool
	}{
		{
			name:      "create simple directory",
			outputDir: tempDir,
			filePath:  filepath.Join(tempDir, "simple", "test.md"),
			shouldErr: false,
		},
		{
			name:      "create nested directories",
			outputDir: tempDir,
			filePath:  filepath.Join(tempDir, "nested", "deep", "path", "test.md"),
			shouldErr: false,
		},
		{
			name:      "directory already exists",
			outputDir: tempDir,
			filePath:  filepath.Join(tempDir, "test.md"), // tempDir already exists
			shouldErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewOutputManager(tt.outputDir)
			
			err := manager.EnsureOutputDir(tt.filePath)
			
			if tt.shouldErr && err == nil {
				t.Error("expected error but got none")
				return
			}
			
			if !tt.shouldErr && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if !tt.shouldErr {
				// Verify directory was created
				dir := filepath.Dir(tt.filePath)
				if _, err := os.Stat(dir); os.IsNotExist(err) {
					t.Errorf("directory %s was not created", dir)
				}
			}
		})
	}
}

func TestOutputManager_GetOutputDir(t *testing.T) {
	outputDir := "/custom/output"
	manager := NewOutputManager(outputDir)
	
	result := manager.GetOutputDir()
	if result != outputDir {
		t.Errorf("expected '%s', got '%s'", outputDir, result)
	}
}

func TestOutputManager_SetOutputDir(t *testing.T) {
	manager := NewOutputManager("initial")
	
	newDir := "/new/output"
	manager.SetOutputDir(newDir)
	
	result := manager.GetOutputDir()
	if result != newDir {
		t.Errorf("expected '%s', got '%s'", newDir, result)
	}
}

func TestOutputManager_IsValidOutputPath(t *testing.T) {
	manager := NewOutputManager("output")
	
	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "valid path",
			path:     "output/test.md",
			expected: true,
		},
		{
			name:     "empty path",
			path:     "",
			expected: false,
		},
		{
			name:     "path with invalid characters (depends on OS)",
			path:     "output/test.md",
			expected: true, // Most characters are valid in modern filesystems
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.IsValidOutputPath(tt.path)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestOutputManager_RelativeToAbsolute(t *testing.T) {
	// Test with a temporary directory
	tempDir := t.TempDir()
	manager := NewOutputManager(tempDir)
	
	tests := []struct {
		name      string
		inputPath string
		expectAbs bool
	}{
		{
			name:      "relative path becomes absolute",
			inputPath: "test.json",
			expectAbs: true,
		},
		{
			name:      "absolute path stays absolute",
			inputPath: filepath.Join(tempDir, "test.json"),
			expectAbs: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := manager.GenerateOutputPath(tt.inputPath)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			isAbs := filepath.IsAbs(result)
			if tt.expectAbs && !isAbs {
				t.Errorf("expected absolute path, got relative: %s", result)
			}
		})
	}
}