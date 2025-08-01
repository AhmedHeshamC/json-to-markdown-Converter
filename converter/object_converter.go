package converter

import (
	"fmt"
	"sort"
	"strings"
)

// ObjectConverter handles conversion of JSON objects to Markdown with headings
type ObjectConverter struct {
	primitiveConverter *PrimitiveConverter
	arrayConverter     *ArrayConverter
	mainConverter      JsonToMarkdownConverter
}

// NewObjectConverter creates a new object converter
func NewObjectConverter() *ObjectConverter {
	return &ObjectConverter{
		primitiveConverter: NewPrimitiveConverter(),
		arrayConverter:     NewArrayConverter(),
	}
}

// SetMainConverter sets the main converter for handling complex types
func (o *ObjectConverter) SetMainConverter(mainConverter JsonToMarkdownConverter) {
	o.mainConverter = mainConverter
}

// CanHandle returns true if the value is a map[string]interface{}
func (o *ObjectConverter) CanHandle(value interface{}) bool {
	if value == nil {
		return false
	}
	
	switch value.(type) {
	case map[string]interface{}:
		return true
	default:
		return false
	}
}

// Convert converts a JSON object to markdown format with headings
func (o *ObjectConverter) Convert(value interface{}, depth int) (string, error) {
	if !o.CanHandle(value) {
		return "", fmt.Errorf("object converter cannot handle value of type %T", value)
	}
	
	obj, ok := value.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("failed to cast value to map[string]interface{}")
	}
	
	if len(obj) == 0 {
		return "", nil
	}
	
	var result strings.Builder
	
	// Sort keys for consistent output
	keys := make([]string, 0, len(obj))
	for key := range obj {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	
	for i, key := range keys {
		value := obj[key]
		
		// Add heading for the key
		headingLevel := depth + 1
		if headingLevel > 6 {
			headingLevel = 6 // Markdown supports max 6 heading levels
		}
		
		heading := strings.Repeat("#", headingLevel) + " " + key
		result.WriteString(heading)
		result.WriteString("\n\n")
		
		// Convert the value based on its type
		if value == nil {
			result.WriteString("null")
		} else if o.primitiveConverter.CanHandle(value) {
			// Handle primitive values
			converted, err := o.primitiveConverter.Convert(value, depth+1)
			if err != nil {
				return "", fmt.Errorf("failed to convert primitive value for key %q: %w", key, err)
			}
			result.WriteString(converted)
		} else if o.arrayConverter.CanHandle(value) {
			// Handle arrays
			converted, err := o.arrayConverter.Convert(value, 0) // Arrays start at depth 0 for proper indentation
			if err != nil {
				return "", fmt.Errorf("failed to convert array value for key %q: %w", key, err)
			}
			// Remove trailing newline to avoid double newlines
			converted = strings.TrimSuffix(converted, "\n")
			result.WriteString(converted)
		} else if nestedObj, ok := value.(map[string]interface{}); ok {
			// Handle nested objects
			if o.mainConverter != nil {
				converted, err := o.mainConverter.ConvertWithDepth(nestedObj, depth+1)
				if err != nil {
					return "", fmt.Errorf("failed to convert nested object for key %q: %w", key, err)
				}
				// Remove trailing newlines to avoid excessive spacing
				converted = strings.TrimSuffix(converted, "\n")
				result.WriteString(converted)
			} else {
				// Fallback to recursive call if main converter is not set
				converted, err := o.Convert(nestedObj, depth+1)
				if err != nil {
					return "", fmt.Errorf("failed to convert nested object for key %q: %w", key, err)
				}
				// Remove trailing newlines to avoid excessive spacing
				converted = strings.TrimSuffix(converted, "\n")
				result.WriteString(converted)
			}
		} else {
			// For unknown types, use string representation
			result.WriteString(fmt.Sprintf("%v", value))
		}
		
		// Add spacing between sections, but not after the last one
		if i < len(keys)-1 {
			result.WriteString("\n\n")
		} else {
			result.WriteString("\n")
		}
	}
	
	return result.String(), nil
}