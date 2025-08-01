package converter

import (
	"fmt"
)

// PrimitiveConverter handles conversion of primitive values (string, number, boolean, null)
type PrimitiveConverter struct{}

// NewPrimitiveConverter creates a new primitive converter
func NewPrimitiveConverter() *PrimitiveConverter {
	return &PrimitiveConverter{}
}

// CanHandle returns true if the value is a primitive type
func (p *PrimitiveConverter) CanHandle(value interface{}) bool {
	if value == nil {
		return true
	}
	
	switch value.(type) {
	case string, int, int8, int16, int32, int64,
		 uint, uint8, uint16, uint32, uint64,
		 float32, float64, bool:
		return true
	default:
		return false
	}
}

// Convert converts a primitive value to markdown format
func (p *PrimitiveConverter) Convert(value interface{}, depth int) (string, error) {
	if !p.CanHandle(value) {
		return "", fmt.Errorf("primitive converter cannot handle value of type %T", value)
	}
	
	return p.formatPrimitive(value), nil
}

// formatPrimitive formats a primitive value as a string
func (p *PrimitiveConverter) formatPrimitive(value interface{}) string {
	if value == nil {
		return "null"
	}
	
	switch v := value.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ConvertKeyValue converts a key-value pair to markdown format
func (p *PrimitiveConverter) ConvertKeyValue(key string, value interface{}) (string, error) {
	if !p.CanHandle(value) {
		return "", fmt.Errorf("primitive converter cannot handle value of type %T", value)
	}
	
	formattedValue := p.formatPrimitive(value)
	return fmt.Sprintf("**%s**: %s", key, formattedValue), nil
}