package converter

import (
	"fmt"
)

// JsonToMarkdownConverterImpl is the main implementation of the JsonToMarkdownConverter interface
type JsonToMarkdownConverterImpl struct {
	objectConverter    *ObjectConverter
	arrayConverter     *ArrayConverter
	primitiveConverter *PrimitiveConverter
}

// NewJsonToMarkdownConverter creates a new instance of the main converter
func NewJsonToMarkdownConverter() JsonToMarkdownConverter {
	objectConverter := NewObjectConverter()
	arrayConverter := NewArrayConverter()
	primitiveConverter := NewPrimitiveConverter()
	
	converter := &JsonToMarkdownConverterImpl{
		objectConverter:    objectConverter,
		arrayConverter:     arrayConverter,
		primitiveConverter: primitiveConverter,
	}
	
	// Set the main converter reference to avoid circular dependencies
	objectConverter.SetMainConverter(converter)
	arrayConverter.SetMainConverter(converter)
	
	return converter
}

// Convert is the main entry point that converts any JSON data to Markdown format
func (j *JsonToMarkdownConverterImpl) Convert(data interface{}) (string, error) {
	return j.ConvertWithDepth(data, 0)
}

// ConvertWithDepth converts data with a specific depth context
func (j *JsonToMarkdownConverterImpl) ConvertWithDepth(data interface{}, depth int) (string, error) {
	// Validate input first
	if err := j.validateInput(data); err != nil {
		return "", err
	}

	if data == nil {
		return j.primitiveConverter.Convert(data, depth)
	}

	// Delegate to the appropriate converter based on the data type
	if j.primitiveConverter.CanHandle(data) {
		return j.primitiveConverter.Convert(data, depth)
	}

	if j.arrayConverter.CanHandle(data) {
		return j.arrayConverter.Convert(data, depth)
	}

	if j.objectConverter.CanHandle(data) {
		return j.objectConverter.Convert(data, depth)
	}

	// If no converter can handle the data type, return an error
	return "", fmt.Errorf("unsupported data type: %T", data)
}

// validateInput performs deep validation of input data to ensure all nested values are supported
func (j *JsonToMarkdownConverterImpl) validateInput(data interface{}) error {
	if data == nil {
		return nil
	}

	switch v := data.(type) {
	case string, int, int8, int16, int32, int64,
		 uint, uint8, uint16, uint32, uint64,
		 float32, float64, bool:
		return nil
	case []interface{}:
		for i, item := range v {
			if err := j.validateInput(item); err != nil {
				return fmt.Errorf("invalid item at array index %d: %w", i, err)
			}
		}
		return nil
	case map[string]interface{}:
		for key, value := range v {
			if err := j.validateInput(value); err != nil {
				return fmt.Errorf("invalid value for key %q: %w", key, err)
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported data type: %T", data)
	}
}