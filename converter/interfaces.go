package converter

// JsonToMarkdownConverter is the main interface for converting JSON to Markdown
type JsonToMarkdownConverter interface {
	Convert(data interface{}) (string, error)
	ConvertWithDepth(data interface{}, depth int) (string, error)
}

// ValueConverter handles conversion of specific value types
type ValueConverter interface {
	CanHandle(value interface{}) bool
	Convert(value interface{}, depth int) (string, error)
}

// ConversionContext provides context for the conversion process
type ConversionContext struct {
	Depth      int
	ParentType string // "object", "array", or "root"
}