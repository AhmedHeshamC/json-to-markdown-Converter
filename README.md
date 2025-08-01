# JSON to Markdown Converter

A simple and efficient command-line tool written in Go that converts JSON data into well-formatted Markdown documents.

## Features

- **Flexible Input**: Read JSON from files or stdin
- **Flexible Output**: Output to stdout or save directly to markdown files
- **Clean Output**: Generates properly formatted Markdown with headers and lists
- **Nested Structure Support**: Handles complex nested JSON objects and arrays
- **Error Handling**: Provides clear error messages for invalid JSON or file issues
- **Command Line Options**: Support for `-o`/`--output` flags for file output
- **Zero Dependencies**: Built with Go standard library only

## Installation

### Prerequisites
- Go 1.24.4 or later

### Build from Source
```bash
git clone <repository-url>
cd json-to-markdown-converter
go build -o json2md main.go
```

### Run without Building
```bash
go run main.go [input-file]
```

## Usage

### Basic Usage

#### Command Line Options
```bash
Usage: json2md [input-file] [-o|--output output-file]

Options:
  input-file          JSON file to convert (optional, reads from stdin if not provided)
  -o, --output FILE   Output markdown to FILE instead of stdout
```

#### From File to Stdout
```bash
# Using built binary
./json2md input.json

# Using go run
go run main.go input.json
```

#### From File to File
```bash
# Using built binary
./json2md input.json -o output.md

# Using go run
go run main.go input.json --output result.md
```

#### From Stdin to Stdout
```bash
# Pipe JSON data
echo '{"name": "John", "age": 30}' | ./json2md

# From another command
curl -s https://api.example.com/data.json | ./json2md

# Using go run
echo '{"name": "John", "age": 30}' | go run main.go
```

#### From Stdin to File
```bash
# Pipe JSON data to file
echo '{"name": "John", "age": 30}' | ./json2md -o person.md

# From API to file
curl -s https://api.example.com/data.json | ./json2md --output api-data.md

# Using go run
echo '{"config": {"debug": true}}' | go run main.go -o config.md
```

### Examples

#### Simple Object
**Input:**
```json
{
  "name": "John Doe",
  "age": 30,
  "active": true
}
```

**Output:**
```markdown
# active

true

# age

30

# name

John Doe
```

#### Nested Object with Arrays
**Input:**
```json
{
  "project": {
    "name": "JSON to Markdown Converter",
    "version": "1.0.0",
    "authors": ["John Doe", "Jane Smith"],
    "dependencies": {
      "go": "1.24.4"
    },
    "features": ["CLI", "JSON parsing", "Markdown generation"]
  },
  "status": "active"
}
```

**Output:**
```markdown
# project

## authors

- John Doe
- Jane Smith

## dependencies

### go

1.24.4

## features

- CLI
- JSON parsing
- Markdown generation

## name

JSON to Markdown Converter

## version

1.0.0

# status

active
```

#### Array Input
**Input:**
```json
["apple", "banana", "cherry"]
```

**Output:**
```markdown
- apple
- banana
- cherry
```

## Conversion Rules

### Objects
- Each key becomes a Markdown header
- Nesting level determines header level (# ## ### etc.)
- Keys are sorted alphabetically

### Arrays
- Converted to Markdown unordered lists
- Each element becomes a list item with `-`
- Nested arrays create nested lists

### Primitive Values
- Strings, numbers, and booleans are displayed as-is
- `null` values are displayed as "null"

### Complex Nested Structures
- Objects within arrays become sub-sections
- Arrays within objects become lists under headers
- Unlimited nesting depth supported

## Error Handling

The tool provides clear error messages for common issues:

- **Invalid JSON**: Shows parsing error with location
- **File not found**: Clear message when input file doesn't exist
- **Permission errors**: Helpful message for file access issues
- **Conversion errors**: Details about unsupported data types

## Project Structure

```
json-to-markdown-converter/
├── main.go                 # CLI interface
├── converter/
│   ├── interfaces.go       # Core interfaces
│   ├── json_to_markdown.go # Main converter implementation
│   ├── object_converter.go # Object conversion logic
│   ├── array_converter.go  # Array conversion logic
│   └── primitive_converter.go # Primitive value conversion
├── go.mod                  # Go module definition
└── README.md              # This file
```

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o json2md main.go
```

### Contributing
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request

## License

This project is open source. See LICENSE file for details.

## Examples in Practice

### Configuration Files
Convert configuration files to documentation:
```bash
# Output to file directly
./json2md config.json -o config-docs.md

# Or using redirection
./json2md config.json > config-docs.md
```

### API Responses
Document API response structures:
```bash
# Save API response as markdown
curl -s https://api.example.com/users/1 | ./json2md -o user-api-docs.md

# Or using redirection
curl -s https://api.example.com/users/1 | ./json2md > user-api-docs.md
```

### Data Analysis
Convert JSON data exports to readable format:
```bash
# Direct file output
./json2md data-export.json -o analysis-report.md

# Or using redirection
./json2md data-export.json > analysis-report.md
```

### Batch Processing
Process multiple JSON files:
```bash
# Convert multiple files
for file in *.json; do
  ./json2md "$file" -o "${file%.json}.md"
done
```

## Troubleshooting

### Common Issues

**"Error parsing JSON"**
- Ensure your JSON is valid using a JSON validator
- Check for trailing commas or missing quotes

**"Error reading file"**
- Verify the file path is correct
- Check file permissions

**"Unsupported data type"**
- The converter supports standard JSON types (object, array, string, number, boolean, null)
- Custom types or functions are not supported

### Getting Help

If you encounter issues:
1. Check that your JSON is valid
2. Verify file paths and permissions
3. Review the error message for specific details
4. Check the examples in this README

---

*Built with ❤️ in Go*