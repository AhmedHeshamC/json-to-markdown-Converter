package converter

import (
	"testing"
)

func TestPrimitiveConverter_CanHandle(t *testing.T) {
	converter := NewPrimitiveConverter()
	
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"string", "hello", true},
		{"int", 42, true},
		{"int8", int8(42), true},
		{"int16", int16(42), true},
		{"int32", int32(42), true},
		{"int64", int64(42), true},
		{"uint", uint(42), true},
		{"uint8", uint8(42), true},
		{"uint16", uint16(42), true},
		{"uint32", uint32(42), true},
		{"uint64", uint64(42), true},
		{"float32", float32(3.14), true},
		{"float64", 3.14, true},
		{"bool true", true, true},
		{"bool false", false, true},
		{"nil", nil, true},
		{"slice", []int{1, 2, 3}, false},
		{"map", map[string]int{"a": 1}, false},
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

func TestPrimitiveConverter_Convert(t *testing.T) {
	converter := NewPrimitiveConverter()
	
	tests := []struct {
		name     string
		value    interface{}
		depth    int
		expected string
		hasError bool
	}{
		{"string", "hello world", 0, "hello world", false},
		{"empty string", "", 0, "", false},
		{"int", 42, 0, "42", false},
		{"negative int", -42, 0, "-42", false},
		{"float", 3.14, 0, "3.14", false},
		{"bool true", true, 0, "true", false},
		{"bool false", false, 0, "false", false},
		{"nil", nil, 0, "null", false},
		{"large number", int64(9223372036854775807), 0, "9223372036854775807", false},
		{"zero", 0, 0, "0", false},
		{"unsupported type", []int{1, 2, 3}, 0, "", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.Convert(tt.value, tt.depth)
			
			if tt.hasError {
				if err == nil {
					t.Errorf("Convert(%v, %d) expected error but got none", tt.value, tt.depth)
				}
				return
			}
			
			if err != nil {
				t.Errorf("Convert(%v, %d) unexpected error: %v", tt.value, tt.depth, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Convert(%v, %d) = %q, want %q", tt.value, tt.depth, result, tt.expected)
			}
		})
	}
}

func TestPrimitiveConverter_ConvertKeyValue(t *testing.T) {
	converter := NewPrimitiveConverter()
	
	tests := []struct {
		name     string
		key      string
		value    interface{}
		expected string
		hasError bool
	}{
		{"string value", "name", "John Doe", "**name**: John Doe", false},
		{"int value", "age", 30, "**age**: 30", false},
		{"bool value", "active", true, "**active**: true", false},
		{"bool false", "disabled", false, "**disabled**: false", false},
		{"float value", "price", 19.99, "**price**: 19.99", false},
		{"null value", "optional", nil, "**optional**: null", false},
		{"empty string key", "", "value", "****: value", false},
		{"empty string value", "empty", "", "**empty**: ", false},
		{"special chars in key", "user-name", "test", "**user-name**: test", false},
		{"unsupported value", "list", []int{1, 2, 3}, "", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ConvertKeyValue(tt.key, tt.value)
			
			if tt.hasError {
				if err == nil {
					t.Errorf("ConvertKeyValue(%q, %v) expected error but got none", tt.key, tt.value)
				}
				return
			}
			
			if err != nil {
				t.Errorf("ConvertKeyValue(%q, %v) unexpected error: %v", tt.key, tt.value, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("ConvertKeyValue(%q, %v) = %q, want %q", tt.key, tt.value, result, tt.expected)
			}
		})
	}
}

func TestPrimitiveConverter_formatPrimitive(t *testing.T) {
	converter := NewPrimitiveConverter()
	
	tests := []struct {
		name     string
		value    interface{}
		expected string
	}{
		{"string", "test", "test"},
		{"string with spaces", "hello world", "hello world"},
		{"empty string", "", ""},
		{"int", 123, "123"},
		{"negative int", -456, "-456"},
		{"float", 3.14159, "3.14159"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"nil", nil, "null"},
		{"zero", 0, "0"},
		{"large int", int64(9223372036854775807), "9223372036854775807"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.formatPrimitive(tt.value)
			if result != tt.expected {
				t.Errorf("formatPrimitive(%v) = %q, want %q", tt.value, result, tt.expected)
			}
		})
	}
}