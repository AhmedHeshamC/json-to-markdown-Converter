package converter

import (
	"strings"
	"testing"
)

func TestArrayConverter_CanHandle(t *testing.T) {
	converter := NewArrayConverter()
	
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"empty slice", []interface{}{}, true},
		{"string slice", []interface{}{"a", "b", "c"}, true},
		{"int slice", []interface{}{1, 2, 3}, true},
		{"mixed slice", []interface{}{"hello", 42, true}, true},
		{"nested slice", []interface{}{[]interface{}{1, 2}, []interface{}{3, 4}}, true},
		{"nil", nil, false},
		{"string", "hello", false},
		{"int", 42, false},
		{"bool", true, false},
		{"map", map[string]interface{}{"key": "value"}, false},
		{"struct", struct{}{}, false},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.CanHandle(tt.value)
			if result != tt.expected {
				t.Errorf("CanHandle(%v) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

func TestArrayConverter_Convert_EmptyArray(t *testing.T) {
	converter := NewArrayConverter()
	
	result, err := converter.Convert([]interface{}{}, 0)
	if err != nil {
		t.Errorf("Convert(empty array) unexpected error: %v", err)
	}
	
	if result != "" {
		t.Errorf("Convert(empty array) = %q, want empty string", result)
	}
}

func TestArrayConverter_Convert_PrimitiveValues(t *testing.T) {
	converter := NewArrayConverter()
	
	tests := []struct {
		name     string
		array    []interface{}
		depth    int
		expected string
	}{
		{
			name:     "string array",
			array:    []interface{}{"apple", "banana", "cherry"},
			depth:    0,
			expected: "- apple\n- banana\n- cherry\n",
		},
		{
			name:     "number array",
			array:    []interface{}{1, 2, 3},
			depth:    0,
			expected: "- 1\n- 2\n- 3\n",
		},
		{
			name:     "boolean array",
			array:    []interface{}{true, false, true},
			depth:    0,
			expected: "- true\n- false\n- true\n",
		},
		{
			name:     "mixed primitive array",
			array:    []interface{}{"hello", 42, true, nil},
			depth:    0,
			expected: "- hello\n- 42\n- true\n- null\n",
		},
		{
			name:     "single item array",
			array:    []interface{}{"single"},
			depth:    0,
			expected: "- single\n",
		},
		{
			name:     "array with depth 1",
			array:    []interface{}{"item1", "item2"},
			depth:    1,
			expected: "  - item1\n  - item2\n",
		},
		{
			name:     "array with depth 2",
			array:    []interface{}{"nested"},
			depth:    2,
			expected: "    - nested\n",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.array, tt.depth)
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.array, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.array, tt.depth, result, tt.expected)
			}
		})
	}
}

func TestArrayConverter_Convert_NestedArrays(t *testing.T) {
	converter := NewArrayConverter()
	
	tests := []struct {
		name     string
		array    []interface{}
		depth    int
		expected string
	}{
		{
			name:  "simple nested array",
			array: []interface{}{[]interface{}{"a", "b"}, []interface{}{"c", "d"}},
			depth: 0,
			expected: "- \n  - a\n  - b\n- \n  - c\n  - d\n",
		},
		{
			name:  "mixed nested array",
			array: []interface{}{"item1", []interface{}{"nested1", "nested2"}, "item2"},
			depth: 0,
			expected: "- item1\n- \n  - nested1\n  - nested2\n- item2\n",
		},
		{
			name:  "deeply nested array",
			array: []interface{}{[]interface{}{[]interface{}{"deep"}}},
			depth: 0,
			expected: "- \n  - \n    - deep\n",
		},
		{
			name:  "nested array with mixed types",
			array: []interface{}{[]interface{}{"text", 123, true}, "simple"},
			depth: 0,
			expected: "- \n  - text\n  - 123\n  - true\n- simple\n",
		},
		{
			name:  "empty nested arrays",
			array: []interface{}{[]interface{}{}, "item", []interface{}{}},
			depth: 0,
			expected: "- \n- item\n- \n",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.array, tt.depth)
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.array, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.array, tt.depth, result, tt.expected)
				// Print line by line for easier debugging
				resultLines := strings.Split(result, "\n")
				expectedLines := strings.Split(tt.expected, "\n")
				t.Errorf("Result lines: %v", resultLines)
				t.Errorf("Expected lines: %v", expectedLines)
			}
		})
	}
}

func TestArrayConverter_Convert_ErrorCases(t *testing.T) {
	converter := NewArrayConverter()
	
	tests := []struct {
		name  string
		value interface{}
		depth int
	}{
		{"nil value", nil, 0},
		{"string value", "not an array", 0},
		{"int value", 42, 0},
		{"map value", map[string]interface{}{"key": "value"}, 0},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := converter.Convert(tt.value, tt.depth)
			if err == nil {
				t.Errorf("Convert(%v, %d) expected error but got none", tt.value, tt.depth)
			}
		})
	}
}

func TestArrayConverter_Convert_ComplexMixedTypes(t *testing.T) {
	converter := NewArrayConverter()
	
	// Test array with various mixed types including nested structures
	complexArray := []interface{}{
		"string item",
		42,
		true,
		nil,
		[]interface{}{"nested", "array"},
		[]interface{}{1, 2, []interface{}{"deeply", "nested"}},
		false,
		3.14,
	}
	
	result, err := converter.Convert(complexArray, 0)
	if err != nil {
		t.Errorf("Convert(complex mixed array) unexpected error: %v", err)
		return
	}
	
	expected := "- string item\n- 42\n- true\n- null\n- \n  - nested\n  - array\n- \n  - 1\n  - 2\n  - \n    - deeply\n    - nested\n- false\n- 3.14\n"
	
	if result != expected {
		t.Errorf("Convert(complex mixed array) = %q, want %q", result, expected)
		// Print line by line for easier debugging
		resultLines := strings.Split(result, "\n")
		expectedLines := strings.Split(expected, "\n")
		t.Errorf("Result lines: %v", resultLines)
		t.Errorf("Expected lines: %v", expectedLines)
	}
}