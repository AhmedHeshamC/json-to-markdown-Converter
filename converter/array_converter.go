package converter

import (
	"fmt"
	"strings"
)

// ArrayConverter handles conversion of JSON arrays to Markdown lists
type ArrayConverter struct {
	primitiveConverter *PrimitiveConverter
	mainConverter      JsonToMarkdownConverter
}

// NewArrayConverter creates a new array converter
func NewArrayConverter() *ArrayConverter {
	return &ArrayConverter{
		primitiveConverter: NewPrimitiveConverter(),
	}
}

// SetMainConverter sets the main converter for handling complex types
func (a *ArrayConverter) SetMainConverter(mainConverter JsonToMarkdownConverter) {
	a.mainConverter = mainConverter
}

// CanHandle returns true if the value is a slice or array
func (a *ArrayConverter) CanHandle(value interface{}) bool {
	if value == nil {
		return false
	}

	switch value.(type) {
	case []interface{}:
		return true
	default:
		return false
	}
}

// Convert converts an array to markdown list format
func (a *ArrayConverter) Convert(value interface{}, depth int) (string, error) {
	if !a.CanHandle(value) {
		return "", fmt.Errorf("array converter cannot handle value of type %T", value)
	}

	arr, ok := value.([]interface{})
	if !ok {
		return "", fmt.Errorf("failed to cast value to []interface{}")
	}

	if len(arr) == 0 {
		return "", nil
	}

	// Check if all items are objects with 'heading' and 'content' fields
	allSections := true
	for _, item := range arr {
		obj, ok := item.(map[string]interface{})
		if !ok || obj["heading"] == nil || obj["content"] == nil {
			allSections = false
			break
		}
	}

	var result strings.Builder
	indent := strings.Repeat("  ", depth)

	if allSections {
		// Render as Markdown sections
		for _, item := range arr {
			obj := item.(map[string]interface{})
			heading := fmt.Sprintf("## %v\n\n", obj["heading"])
			content := fmt.Sprintf("%v\n\n", obj["content"])
			result.WriteString(indent)
			result.WriteString(heading)
			result.WriteString(indent)
			result.WriteString(content)
		}
	} else {
		// Fallback to original list rendering
		for _, item := range arr {
			result.WriteString(indent)
			result.WriteString("- ")

			// Handle different types of array items
			if item == nil {
				result.WriteString("null")
			} else if a.primitiveConverter.CanHandle(item) {
				// Handle primitive values
				converted, err := a.primitiveConverter.Convert(item, depth+1)
				if err != nil {
					return "", fmt.Errorf("failed to convert primitive item: %w", err)
				}
				result.WriteString(converted)
			} else if nestedArr, ok := item.([]interface{}); ok {
				// Handle nested arrays
				if len(nestedArr) > 0 {
					result.WriteString("\n")
					converted, err := a.Convert(nestedArr, depth+1)
					if err != nil {
						return "", fmt.Errorf("failed to convert nested array: %w", err)
					}
					// Remove trailing newline from nested conversion to avoid double newlines
					converted = strings.TrimSuffix(converted, "\n")
					result.WriteString(converted)
				}
			} else if obj, ok := item.(map[string]interface{}); ok {
				// Handle objects within arrays
				if a.mainConverter != nil {
					result.WriteString("\n")
					converted, err := a.mainConverter.ConvertWithDepth(obj, depth+1)
					if err != nil {
						return "", fmt.Errorf("failed to convert object item: %w", err)
					}
					// Add proper indentation to each line of the converted object
					lines := strings.Split(strings.TrimSuffix(converted, "\n"), "\n")
					for i, line := range lines {
						if i > 0 {
							result.WriteString(indent + "  ")
						}
						result.WriteString(line)
						if i < len(lines)-1 {
							result.WriteString("\n")
						}
					}
				} else {
					// Fallback to string representation if main converter is not set
					result.WriteString(fmt.Sprintf("%v", item))
				}
			} else {
				// For other types, handle as string representation
				result.WriteString(fmt.Sprintf("%v", item))
			}

			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
