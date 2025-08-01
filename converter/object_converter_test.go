package converter

import (
	"strings"
	"testing"
)

func TestObjectConverter_CanHandle(t *testing.T) {
	converter := NewObjectConverter()
	
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"empty map", map[string]interface{}{}, true},
		{"simple map", map[string]interface{}{"key": "value"}, true},
		{"nested map", map[string]interface{}{"outer": map[string]interface{}{"inner": "value"}}, true},
		{"map with mixed values", map[string]interface{}{"str": "hello", "num": 42, "bool": true}, true},
		{"nil", nil, false},
		{"string", "hello", false},
		{"int", 42, false},
		{"bool", true, false},
		{"slice", []interface{}{1, 2, 3}, false},
		{"struct", struct{}{}, false},
		{"wrong map type", map[int]string{1: "one"}, false},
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

func TestObjectConverter_Convert_EmptyObject(t *testing.T) {
	converter := NewObjectConverter()
	
	result, err := converter.Convert(map[string]interface{}{}, 0)
	if err != nil {
		t.Errorf("Convert(empty object) unexpected error: %v", err)
	}
	
	if result != "" {
		t.Errorf("Convert(empty object) = %q, want empty string", result)
	}
}

func TestObjectConverter_Convert_PrimitiveValues(t *testing.T) {
	converter := NewObjectConverter()
	
	tests := []struct {
		name     string
		object   map[string]interface{}
		depth    int
		expected string
	}{
		{
			name:     "single string value",
			object:   map[string]interface{}{"name": "John"},
			depth:    0,
			expected: "# name\n\nJohn\n",
		},
		{
			name:     "single number value",
			object:   map[string]interface{}{"age": 30},
			depth:    0,
			expected: "# age\n\n30\n",
		},
		{
			name:     "single boolean value",
			object:   map[string]interface{}{"active": true},
			depth:    0,
			expected: "# active\n\ntrue\n",
		},
		{
			name:     "null value",
			object:   map[string]interface{}{"optional": nil},
			depth:    0,
			expected: "# optional\n\nnull\n",
		},
		{
			name: "multiple primitive values",
			object: map[string]interface{}{
				"name":   "Alice",
				"age":    25,
				"active": false,
			},
			depth:    0,
			expected: "# active\n\nfalse\n\n# age\n\n25\n\n# name\n\nAlice\n",
		},
		{
			name:     "depth 1 heading",
			object:   map[string]interface{}{"title": "Test"},
			depth:    1,
			expected: "## title\n\nTest\n",
		},
		{
			name:     "depth 2 heading",
			object:   map[string]interface{}{"subtitle": "Sub"},
			depth:    2,
			expected: "### subtitle\n\nSub\n",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.object, tt.depth)
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.object, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.object, tt.depth, result, tt.expected)
			}
		})
	}
}

func TestObjectConverter_Convert_ArrayValues(t *testing.T) {
	converter := NewObjectConverter()
	
	tests := []struct {
		name     string
		object   map[string]interface{}
		depth    int
		expected string
	}{
		{
			name: "simple array",
			object: map[string]interface{}{
				"items": []interface{}{"apple", "banana", "cherry"},
			},
			depth:    0,
			expected: "# items\n\n- apple\n- banana\n- cherry\n",
		},
		{
			name: "mixed type array",
			object: map[string]interface{}{
				"data": []interface{}{"text", 42, true, nil},
			},
			depth:    0,
			expected: "# data\n\n- text\n- 42\n- true\n- null\n",
		},
		{
			name: "nested array",
			object: map[string]interface{}{
				"matrix": []interface{}{
					[]interface{}{1, 2},
					[]interface{}{3, 4},
				},
			},
			depth:    0,
			expected: "# matrix\n\n- \n  - 1\n  - 2\n- \n  - 3\n  - 4\n",
		},
		{
			name: "empty array",
			object: map[string]interface{}{
				"empty": []interface{}{},
			},
			depth:    0,
			expected: "# empty\n\n\n",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.object, tt.depth)
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.object, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.object, tt.depth, result, tt.expected)
			}
		})
	}
}

func TestObjectConverter_Convert_NestedObjects(t *testing.T) {
	converter := NewObjectConverter()
	
	tests := []struct {
		name     string
		object   map[string]interface{}
		depth    int
		expected string
	}{
		{
			name: "simple nested object",
			object: map[string]interface{}{
				"user": map[string]interface{}{
					"name": "John",
					"age":  30,
				},
			},
			depth:    0,
			expected: "# user\n\n## age\n\n30\n\n## name\n\nJohn\n",
		},
		{
			name: "deeply nested objects",
			object: map[string]interface{}{
				"company": map[string]interface{}{
					"department": map[string]interface{}{
						"team": map[string]interface{}{
							"lead": "Alice",
						},
					},
				},
			},
			depth:    0,
			expected: "# company\n\n## department\n\n### team\n\n#### lead\n\nAlice\n",
		},
		{
			name: "multiple nested objects",
			object: map[string]interface{}{
				"config": map[string]interface{}{
					"database": map[string]interface{}{
						"host": "localhost",
						"port": 5432,
					},
					"cache": map[string]interface{}{
						"enabled": true,
						"ttl":     300,
					},
				},
			},
			depth:    0,
			expected: "# config\n\n## cache\n\n### enabled\n\ntrue\n\n### ttl\n\n300\n\n## database\n\n### host\n\nlocalhost\n\n### port\n\n5432\n",
		},
		{
			name: "nested object with depth",
			object: map[string]interface{}{
				"settings": map[string]interface{}{
					"theme": "dark",
				},
			},
			depth:    2,
			expected: "### settings\n\n#### theme\n\ndark\n",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.object, tt.depth)
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.object, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.object, tt.depth, result, tt.expected)
				// Print line by line for easier debugging
				resultLines := strings.Split(result, "\n")
				expectedLines := strings.Split(tt.expected, "\n")
				t.Errorf("Result lines: %v", resultLines)
				t.Errorf("Expected lines: %v", expectedLines)
			}
		})
	}
}

func TestObjectConverter_Convert_MaxHeadingDepth(t *testing.T) {
	converter := NewObjectConverter()
	
	// Create a deeply nested object that would exceed 6 heading levels
	deepObject := map[string]interface{}{
		"level1": map[string]interface{}{
			"level2": map[string]interface{}{
				"level3": map[string]interface{}{
					"level4": map[string]interface{}{
						"level5": map[string]interface{}{
							"level6": map[string]interface{}{
								"level7": "deep value",
							},
						},
					},
				},
			},
		},
	}
	
	result, err := converter.Convert(deepObject, 0)
	if err != nil {
		t.Errorf("Convert(deep object) unexpected error: %v", err)
		return
	}
	
	// Check that we don't exceed 6 # symbols (max heading level)
	lines := strings.Split(result, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "#") {
			headingLevel := 0
			for _, char := range line {
				if char == '#' {
					headingLevel++
				} else {
					break
				}
			}
			if headingLevel > 6 {
				t.Errorf("Found heading with level %d (more than 6): %s", headingLevel, line)
			}
		}
	}
	
	// Verify the deepest level uses exactly 6 # symbols
	expectedDeepHeading := "###### level7"
	if !strings.Contains(result, expectedDeepHeading) {
		t.Errorf("Expected to find heading %q in result, but didn't. Result: %q", expectedDeepHeading, result)
	}
}

func TestObjectConverter_Convert_MixedContent(t *testing.T) {
	converter := NewObjectConverter()
	
	complexObject := map[string]interface{}{
		"title": "My Document",
		"metadata": map[string]interface{}{
			"author":  "John Doe",
			"version": 1.2,
			"tags":    []interface{}{"documentation", "example"},
		},
		"sections": []interface{}{
			map[string]interface{}{
				"name":    "Introduction",
				"content": "This is the intro",
			},
			map[string]interface{}{
				"name":    "Details",
				"items":   []interface{}{"item1", "item2"},
			},
		},
		"published": true,
	}
	
	result, err := converter.Convert(complexObject, 0)
	if err != nil {
		t.Errorf("Convert(complex object) unexpected error: %v", err)
		return
	}
	
	// Verify key components are present
	expectedComponents := []string{
		"# metadata",
		"## author",
		"John Doe",
		"## tags",
		"- documentation",
		"- example",
		"# published",
		"true",
		"# sections",
		"# title",
		"My Document",
	}
	
	for _, component := range expectedComponents {
		if !strings.Contains(result, component) {
			t.Errorf("Expected to find %q in result, but didn't. Result: %q", component, result)
		}
	}
}

func TestObjectConverter_Convert_ErrorCases(t *testing.T) {
	converter := NewObjectConverter()
	
	tests := []struct {
		name  string
		value interface{}
		depth int
	}{
		{"nil value", nil, 0},
		{"string value", "not an object", 0},
		{"int value", 42, 0},
		{"array value", []interface{}{1, 2, 3}, 0},
		{"wrong map type", map[int]string{1: "one"}, 0},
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

func TestObjectConverter_Convert_KeySorting(t *testing.T) {
	converter := NewObjectConverter()
	
	// Create object with keys in non-alphabetical order
	object := map[string]interface{}{
		"zebra":  "last",
		"alpha":  "first",
		"beta":   "second",
		"gamma":  "third",
	}
	
	result, err := converter.Convert(object, 0)
	if err != nil {
		t.Errorf("Convert(unsorted keys) unexpected error: %v", err)
		return
	}
	
	// Find positions of headings to verify they're sorted
	alphaPos := strings.Index(result, "# alpha")
	betaPos := strings.Index(result, "# beta")
	gammaPos := strings.Index(result, "# gamma")
	zebraPos := strings.Index(result, "# zebra")
	
	if alphaPos == -1 || betaPos == -1 || gammaPos == -1 || zebraPos == -1 {
		t.Errorf("Not all expected headings found in result: %q", result)
		return
	}
	
	if !(alphaPos < betaPos && betaPos < gammaPos && gammaPos < zebraPos) {
		t.Errorf("Keys are not sorted alphabetically. Positions: alpha=%d, beta=%d, gamma=%d, zebra=%d", 
			alphaPos, betaPos, gammaPos, zebraPos)
	}
}