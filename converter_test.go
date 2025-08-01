package main

import (
	"encoding/json"
	"strings"
	"testing"

	"json-to-markdown-converter/converter"
)

func TestMainConverter_Convert_PrimitiveValues(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "string value",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "integer value",
			input:    42,
			expected: "42",
		},
		{
			name:     "float value",
			input:    3.14,
			expected: "3.14",
		},
		{
			name:     "boolean true",
			input:    true,
			expected: "true",
		},
		{
			name:     "boolean false",
			input:    false,
			expected: "false",
		},
		{
			name:     "null value",
			input:    nil,
			expected: "null",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			if err != nil {
				t.Errorf("Convert() error = %v", err)
				return
			}
			if strings.TrimSpace(result) != tt.expected {
				t.Errorf("Convert() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestMainConverter_Convert_Arrays(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:  "simple array",
			input: []interface{}{"apple", "banana", "cherry"},
			expected: `- apple
- banana
- cherry`,
		},
		{
			name:  "mixed type array",
			input: []interface{}{"text", 42, true, nil},
			expected: `- text
- 42
- true
- null`,
		},
		{
			name:  "nested array",
			input: []interface{}{"item1", []interface{}{"nested1", "nested2"}},
			expected: `- item1
- 
  - nested1
  - nested2`,
		},
		{
			name:     "empty array",
			input:    []interface{}{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			if err != nil {
				t.Errorf("Convert() error = %v", err)
				return
			}
			if strings.TrimSpace(result) != tt.expected {
				t.Errorf("Convert() = %q, want %q", strings.TrimSpace(result), tt.expected)
			}
		})
	}
}

func TestMainConverter_Convert_Objects(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name: "simple object",
			input: map[string]interface{}{
				"name": "John",
				"age":  30,
			},
			expected: `# age

30

# name

John`,
		},
		{
			name: "object with array",
			input: map[string]interface{}{
				"name":    "John",
				"hobbies": []interface{}{"reading", "swimming"},
			},
			expected: `# hobbies

- reading
- swimming

# name

John`,
		},
		{
			name: "nested object",
			input: map[string]interface{}{
				"person": map[string]interface{}{
					"name": "John",
					"age":  30,
				},
			},
			expected: `# person

## age

30

## name

John`,
		},
		{
			name:     "empty object",
			input:    map[string]interface{}{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			if err != nil {
				t.Errorf("Convert() error = %v", err)
				return
			}
			if strings.TrimSpace(result) != tt.expected {
				t.Errorf("Convert() = %q, want %q", strings.TrimSpace(result), tt.expected)
			}
		})
	}
}

func TestMainConverter_Convert_ComplexStructures(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	// Test complex nested structure
	complexInput := map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{
				"name": "Alice",
				"age":  25,
				"skills": []interface{}{"Go", "Python"},
			},
			map[string]interface{}{
				"name": "Bob",
				"age":  30,
				"skills": []interface{}{"JavaScript", "React"},
			},
		},
		"metadata": map[string]interface{}{
			"version": "1.0",
			"active":  true,
		},
	}

	result, err := conv.Convert(complexInput)
	if err != nil {
		t.Errorf("Convert() error = %v", err)
		return
	}

	// Check that result contains expected sections
	expectedSections := []string{
		"# metadata",
		"## active",
		"true",
		"## version",
		"1.0",
		"# users",
		"- ", // Array items should start with list markers
	}

	for _, section := range expectedSections {
		if !strings.Contains(result, section) {
			t.Errorf("Expected result to contain %q, but it didn't. Result: %q", section, result)
		}
	}

	// Check that objects within arrays are properly converted with indented headings
	// The exact format may vary, but we should see the object properties
	objectProperties := []string{
		"Alice", "Bob", "25", "30", "Go", "Python", "JavaScript", "React",
	}

	for _, prop := range objectProperties {
		if !strings.Contains(result, prop) {
			t.Errorf("Expected result to contain property %q, but it didn't. Result: %q", prop, result)
		}
	}
}

func TestMainConverter_Convert_FromJSONString(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	// Test converting from actual JSON string
	jsonStr := `{
		"name": "Test Project",
		"version": "1.0.0",
		"dependencies": ["go", "testing"],
		"config": {
			"debug": true,
			"port": 8080
		}
	}`

	var data interface{}
	err := json.Unmarshal([]byte(jsonStr), &data)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	result, err := conv.Convert(data)
	if err != nil {
		t.Errorf("Convert() error = %v", err)
		return
	}

	// Verify key sections are present
	expectedSections := []string{
		"# config",
		"## debug",
		"true",
		"## port",
		"8080",
		"# dependencies",
		"- go",
		"- testing",
		"# name",
		"Test Project",
		"# version",
		"1.0.0",
	}

	for _, section := range expectedSections {
		if !strings.Contains(result, section) {
			t.Errorf("Expected result to contain %q, but it didn't", section)
		}
	}
}

func TestMainConverter_Convert_ErrorHandling(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name        string
		input       interface{}
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil input",
			input:       nil,
			expectError: false, // nil should be handled as "null"
		},
		{
			name:        "unsupported type - function",
			input:       func() {},
			expectError: true,
			errorMsg:    "unsupported data type",
		},
		{
			name:        "unsupported type - channel",
			input:       make(chan int),
			expectError: true,
			errorMsg:    "unsupported data type",
		},
		{
			name:        "unsupported type - complex number",
			input:       complex(1, 2),
			expectError: true,
			errorMsg:    "unsupported data type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Convert() expected error but got none, result: %q", result)
					return
				}
				if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Convert() error = %q, expected to contain %q", err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Convert() unexpected error = %v", err)
					return
				}
				// For nil input, we expect "null" output
				if tt.input == nil && result != "null" {
					t.Errorf("Convert() = %q, want %q for nil input", result, "null")
				}
			}
		})
	}
}

func TestMainConverter_Convert_InvalidJSONScenarios(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name        string
		input       interface{}
		expectError bool
		description string
	}{
		{
			name:        "empty interface with unsupported underlying type",
			input:       struct{ Name string }{Name: "test"},
			expectError: true,
			description: "struct types should not be supported",
		},
		{
			name:        "slice of unsupported types",
			input:       []func(){func() {}, func() {}},
			expectError: true,
			description: "slices containing unsupported types should fail",
		},
		{
			name:        "map with unsupported values",
			input:       map[string]interface{}{"func": func() {}},
			expectError: true,
			description: "maps containing unsupported values should fail",
		},
		{
			name:        "deeply nested unsupported type",
			input: map[string]interface{}{
				"level1": map[string]interface{}{
					"level2": []interface{}{
						map[string]interface{}{
							"badValue": make(chan int),
						},
					},
				},
			},
			expectError: true,
			description: "deeply nested unsupported types should be caught",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Convert() expected error for %s but got none, result: %q", tt.description, result)
				}
			} else {
				if err != nil {
					t.Errorf("Convert() unexpected error for %s: %v", tt.description, err)
				}
			}
		})
	}
}

func TestMainConverter_Convert_ErrorMessages(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name             string
		input            interface{}
		expectedErrorMsg string
	}{
		{
			name:             "function type error message",
			input:            func() {},
			expectedErrorMsg: "unsupported data type: func()",
		},
		{
			name:             "channel type error message",
			input:            make(chan int),
			expectedErrorMsg: "unsupported data type: chan int",
		},
		{
			name: "nested error with context",
			input: map[string]interface{}{
				"validKey": "validValue",
				"badKey":   func() {},
			},
			expectedErrorMsg: "invalid value for key \"badKey\"",
		},
		{
			name: "array error with index",
			input: []interface{}{
				"valid",
				42,
				func() {},
			},
			expectedErrorMsg: "invalid item at array index 2",
		},
		{
			name: "deeply nested error with full context",
			input: map[string]interface{}{
				"outer": map[string]interface{}{
					"inner": []interface{}{
						"good",
						map[string]interface{}{
							"problem": make(chan string),
						},
					},
				},
			},
			expectedErrorMsg: "invalid value for key \"outer\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := conv.Convert(tt.input)
			
			if err == nil {
				t.Errorf("Convert() expected error but got none")
				return
			}
			
			if !strings.Contains(err.Error(), tt.expectedErrorMsg) {
				t.Errorf("Convert() error = %q, expected to contain %q", err.Error(), tt.expectedErrorMsg)
			}
		})
	}
}

func TestMainConverter_Convert_NullAndUndefinedHandling(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "explicit nil",
			input:    nil,
			expected: "null",
		},
		{
			name:     "nil in array",
			input:    []interface{}{nil, "value", nil},
			expected: "- null\n- value\n- null",
		},
		{
			name: "nil in object",
			input: map[string]interface{}{
				"nullValue": nil,
				"realValue": "test",
			},
			expected: "# nullValue\n\nnull\n\n# realValue\n\ntest",
		},
		{
			name: "mixed null and valid values",
			input: map[string]interface{}{
				"data": []interface{}{
					map[string]interface{}{
						"name":  "John",
						"email": nil,
					},
					nil,
					"string value",
				},
			},
			expected: "# data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input)
			if err != nil {
				t.Errorf("Convert() error = %v", err)
				return
			}
			
			// For complex structures, just check that key parts are present
			if strings.Contains(tt.expected, "# data") {
				if !strings.Contains(result, "# data") {
					t.Errorf("Convert() result should contain '# data', got: %q", result)
				}
				if !strings.Contains(result, "null") {
					t.Errorf("Convert() result should contain 'null', got: %q", result)
				}
				if !strings.Contains(result, "John") {
					t.Errorf("Convert() result should contain 'John', got: %q", result)
				}
			} else {
				if strings.TrimSpace(result) != tt.expected {
					t.Errorf("Convert() = %q, want %q", strings.TrimSpace(result), tt.expected)
				}
			}
		})
	}
}

func TestMainConverter_Convert_JSONParsingSimulation(t *testing.T) {
	conv := converter.NewJsonToMarkdownConverter()

	// Simulate what happens when JSON is parsed with various edge cases
	tests := []struct {
		name        string
		jsonString  string
		expectError bool
		description string
	}{
		{
			name:        "valid JSON with nulls",
			jsonString:  `{"name": "test", "value": null, "items": [1, null, "text"]}`,
			expectError: false,
			description: "valid JSON with null values should work",
		},
		{
			name:        "empty JSON object",
			jsonString:  `{}`,
			expectError: false,
			description: "empty JSON object should work",
		},
		{
			name:        "empty JSON array",
			jsonString:  `[]`,
			expectError: false,
			description: "empty JSON array should work",
		},
		{
			name:        "JSON with only primitives",
			jsonString:  `"just a string"`,
			expectError: false,
			description: "JSON primitive should work",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data interface{}
			err := json.Unmarshal([]byte(tt.jsonString), &data)
			if err != nil {
				t.Fatalf("Failed to unmarshal test JSON: %v", err)
			}

			result, err := conv.Convert(data)
			
			if tt.expectError {
				if err == nil {
					t.Errorf("Convert() expected error for %s but got none, result: %q", tt.description, result)
				}
			} else {
				if err != nil {
					t.Errorf("Convert() unexpected error for %s: %v", tt.description, err)
				}
				// Basic validation that we got some output for valid cases
				if tt.jsonString != `{}` && tt.jsonString != `[]` && len(result) == 0 {
					t.Errorf("Convert() returned empty result for valid input: %s", tt.jsonString)
				}
			}
		})
	}
}