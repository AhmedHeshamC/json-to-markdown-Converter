# JSON to Markdown Converter

A simple and efficient command-line tool written in Go that converts JSON data into well-formatted Markdown documents with support for both single conversion and real-time watch mode.

## For Users
This is the **release branch** with all features included. Just clone and go!

## For Developers
- `main` - Core project development (basic JSON to Markdown conversion)
- `watch-mode` - Watch functionality development
- `release/v1.x` - Full-featured releases (this branch) - combines main + watch-mode

## Features

- **Flexible Input**: Read JSON from files or stdin
- **Flexible Output**: Output to stdout or save directly to markdown files
- **Clean Output**: Generates properly formatted Markdown with headers and lists
- **Nested Structure Support**: Handles complex nested JSON objects and arrays
- **Error Handling**: Provides clear error messages for invalid JSON or file issues
- **Command Line Options**: Support for `-o`/`--output` flags for file output
- **Watch Mode**: Automatically monitor JSON files for changes and convert them in real-time
- **Directory Watching**: Monitor entire directories for JSON file changes
- **Recursive Monitoring**: Watch subdirectories recursively
- **Pattern Filtering**: Filter files using glob patterns
- **Debouncing**: Intelligent debouncing to handle rapid file changes efficiently
- **Concurrent Processing**: Process multiple files simultaneously with configurable limits
- **Graceful Shutdown**: Clean shutdown with completion of in-progress conversions
- **Comprehensive Logging**: Detailed logging with configurable verbosity levels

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

### Command Line Options

```bash
Usage: json2md [OPTIONS] [input-file]

Single Conversion Mode:
  input-file          JSON file to convert (optional, reads from stdin if not provided)
  -o, --output FILE   Output markdown to FILE instead of stdout

Watch Mode Options:
  --watch FILE...     Watch specified JSON files for changes
  --watch-dir DIR     Watch all JSON files in directory
  --recursive         Watch subdirectories recursively (use with --watch-dir)
  --output-dir DIR    Output directory for converted files
  --pattern PATTERN   Glob pattern for file filtering (e.g., '*.json')
  --quiet             Suppress non-error output
  --debounce DURATION Debounce delay before processing changes (default: 500ms)

General Options:
  -h, --help          Show help message
```

### Basic Usage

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

### Watch Mode Usage

#### Watch Single Files
```bash
# Watch a single JSON file
./json2md --watch data.json

# Watch multiple JSON files
./json2md --watch file1.json file2.json file3.json

# Watch with custom output directory
./json2md --watch data.json --output-dir ./output

# Watch with quiet mode and custom debounce
./json2md --watch data.json --quiet --debounce 1s
```

#### Watch Directories
```bash
# Watch all JSON files in a directory
./json2md --watch-dir ./data

# Watch directory recursively
./json2md --watch-dir ./src --recursive

# Watch with pattern filtering
./json2md --watch-dir ./data --pattern "*.json" --output-dir ./docs

# Watch with all options
./json2md --watch-dir ./src --recursive --pattern "config*.json" --output-dir ./generated --quiet --debounce 2s
```

#### Advanced Watch Examples
```bash
# Development workflow - watch source files and output to docs
./json2md --watch-dir ./api-specs --recursive --output-dir ./documentation --pattern "*.json"

# Configuration monitoring - watch config files with fast response
./json2md --watch-dir ./config --pattern "*.json" --debounce 100ms --quiet

# Batch processing - watch input directory with high concurrency
./json2md --watch-dir ./input --output-dir ./output --recursive --pattern "data*.json"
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

## Watch Mode Configuration

### Configuration Options

| Option | Description | Default | Example |
|--------|-------------|---------|---------|
| `--watch` | Watch specific JSON files | - | `--watch file1.json file2.json` |
| `--watch-dir` | Watch directory for JSON files | - | `--watch-dir ./data` |
| `--recursive` | Watch subdirectories recursively | `false` | `--recursive` |
| `--output-dir` | Output directory for converted files | Same as input | `--output-dir ./docs` |
| `--pattern` | Glob pattern for file filtering | `*` | `--pattern "*.json"` |
| `--quiet` | Suppress non-error output | `false` | `--quiet` |
| `--debounce` | Debounce delay before processing | `500ms` | `--debounce 1s` |

### Configuration File Support

Create a `.json2md.yaml` file in your project root for persistent configuration:

```yaml
# .json2md.yaml
watch:
  debounce_delay: 500ms
  max_concurrent: 4
  recursive: true
  quiet: false
  ignore_patterns:
    - "*.tmp"
    - "*.swp"
    - ".#*"
    - "*.log"
  output_dir: "./generated"
  pattern: "*.json"
```

### Ignore Patterns

The following file patterns are automatically ignored during watch mode:

- `*.tmp` - Temporary files
- `*.swp`, `*.swo` - Vim swap files
- `*~` - Backup files
- `.#*`, `#*#` - Emacs temporary files
- `.DS_Store` - macOS system files
- `Thumbs.db` - Windows thumbnail cache
- `*.log` - Log files
- `*.lock`, `*.pid` - Lock and process ID files

### Performance Tuning

#### Debounce Delay
- **Fast response** (100-200ms): For development environments where immediate feedback is needed
- **Balanced** (500ms, default): Good balance between responsiveness and efficiency
- **Conservative** (1-2s): For systems with frequent file changes or limited resources

#### Concurrent Processing
- **Low concurrency** (1-2): For systems with limited CPU or memory
- **Default** (4): Balanced for most systems
- **High concurrency** (8+): For powerful systems processing many files

#### Memory Optimization
```bash
# For large directory structures, use pattern filtering
./json2md --watch-dir ./large-project --pattern "config*.json" --recursive

# For high-frequency changes, increase debounce delay
./json2md --watch-dir ./active-dev --debounce 2s --quiet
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

### Single Conversion Examples

#### Configuration Files
Convert configuration files to documentation:
```bash
# Output to file directly
./json2md config.json -o config-docs.md

# Or using redirection
./json2md config.json > config-docs.md
```

#### API Responses
Document API response structures:
```bash
# Save API response as markdown
curl -s https://api.example.com/users/1 | ./json2md -o user-api-docs.md

# Or using redirection
curl -s https://api.example.com/users/1 | ./json2md > user-api-docs.md
```

#### Data Analysis
Convert JSON data exports to readable format:
```bash
# Direct file output
./json2md data-export.json -o analysis-report.md

# Or using redirection
./json2md data-export.json > analysis-report.md
```

#### Batch Processing
Process multiple JSON files:
```bash
# Convert multiple files
for file in *.json; do
  ./json2md "$file" -o "${file%.json}.md"
done
```

### Watch Mode Examples

#### Development Workflow
Monitor API specification files during development:
```bash
# Watch API specs and generate documentation
./json2md --watch-dir ./api-specs --recursive --output-dir ./docs --pattern "*.json"

# Watch configuration files with fast response
./json2md --watch-dir ./config --pattern "*.json" --debounce 200ms --output-dir ./config-docs
```

#### Content Management
Automatically convert content files:
```bash
# Watch content directory for changes
./json2md --watch-dir ./content --recursive --pattern "*.json" --output-dir ./generated --quiet

# Watch specific content types
./json2md --watch-dir ./data --pattern "article*.json" --output-dir ./articles
```

#### CI/CD Integration
Use in continuous integration pipelines:
```bash
# Watch for configuration changes in CI
./json2md --watch-dir ./deploy/config --pattern "*.json" --output-dir ./deploy/docs --quiet --debounce 1s

# Monitor data files for documentation updates
./json2md --watch-dir ./schemas --recursive --pattern "schema*.json" --output-dir ./schema-docs
```

#### Multi-Environment Setup
Handle different environments:
```bash
# Development environment - fast feedback
./json2md --watch-dir ./dev-config --pattern "*.json" --debounce 100ms --output-dir ./dev-docs

# Production environment - stable processing
./json2md --watch-dir ./prod-config --pattern "*.json" --debounce 2s --quiet --output-dir ./prod-docs

# Testing environment - comprehensive monitoring
./json2md --watch-dir ./test-data --recursive --pattern "test*.json" --output-dir ./test-docs
```

#### Large Project Management
Handle large codebases efficiently:
```bash
# Watch specific modules only
./json2md --watch-dir ./src/modules --pattern "config*.json" --recursive --output-dir ./module-docs

# Process with resource limits
./json2md --watch-dir ./large-project --pattern "*.json" --debounce 2s --quiet --output-dir ./docs

# Monitor critical files only
./json2md --watch ./critical-config.json ./api-schema.json --output-dir ./critical-docs --debounce 500ms
```

#### Real-time Documentation
Keep documentation synchronized:
```bash
# Watch documentation source files
./json2md --watch-dir ./docs-src --pattern "*.json" --recursive --output-dir ./docs --quiet

# Monitor API changes for documentation updates
./json2md --watch-dir ./api --pattern "openapi*.json" --output-dir ./api-docs --debounce 1s

# Track configuration changes for ops documentation
./json2md --watch-dir ./infrastructure --pattern "*.json" --recursive --output-dir ./ops-docs
```

#### Development Team Workflows
Coordinate team development:
```bash
# Shared configuration monitoring
./json2md --watch-dir ./shared-config --pattern "*.json" --output-dir ./team-docs --quiet

# Feature branch documentation
./json2md --watch-dir ./features --recursive --pattern "feature*.json" --output-dir ./feature-docs

# Integration testing documentation
./json2md --watch-dir ./integration --pattern "test*.json" --output-dir ./integration-docs --debounce 1s
```

## Troubleshooting

### Common Issues

#### Single Conversion Mode

**"Error parsing JSON"**
- Ensure your JSON is valid using a JSON validator
- Check for trailing commas or missing quotes
- Verify the file encoding is UTF-8

**"Error reading file"**
- Verify the file path is correct
- Check file permissions (`ls -la filename.json`)
- Ensure the file exists and is readable

**"Unsupported data type"**
- The converter supports standard JSON types (object, array, string, number, boolean, null)
- Custom types or functions are not supported

#### Watch Mode Issues

**"Failed to start watching"**
- **Cause**: File system watcher initialization failed
- **Solutions**:
  - Check if the specified paths exist
  - Verify read permissions on directories
  - Ensure the system supports file system notifications
  - Try reducing the number of watched files

**"Permission denied"**
- **Cause**: Insufficient permissions to read input files or write output files
- **Solutions**:
  - Check file and directory permissions: `ls -la`
  - Ensure write permissions on output directory
  - Run with appropriate user permissions
  - Verify ownership of files and directories

**"Too many open files"**
- **Cause**: System file descriptor limit exceeded
- **Solutions**:
  - Increase file descriptor limit: `ulimit -n 4096`
  - Reduce the number of watched files
  - Use pattern filtering to limit scope
  - Check current limits: `ulimit -a`

**"No space left on device"**
- **Cause**: Insufficient disk space for output files
- **Solutions**:
  - Free up disk space
  - Choose a different output directory
  - Check available space: `df -h`

**"Resource temporarily unavailable"**
- **Cause**: System resource exhaustion
- **Solutions**:
  - Reduce concurrent processing: `--debounce 2s`
  - Limit watched files using patterns
  - Monitor system resources: `top` or `htop`
  - Restart the watch process

**"Invalid path"**
- **Cause**: Path contains invalid characters or exceeds length limits
- **Solutions**:
  - Use absolute paths instead of relative paths
  - Avoid special characters in file names
  - Check path length (max 4096 characters)
  - Verify path exists: `ls -la /path/to/file`

#### Watch Mode Performance Issues

**High CPU usage**
- **Causes**: Too frequent file changes, low debounce delay, too many watched files
- **Solutions**:
  - Increase debounce delay: `--debounce 1s`
  - Use pattern filtering: `--pattern "*.json"`
  - Reduce concurrent processing
  - Enable quiet mode: `--quiet`

**High memory usage**
- **Causes**: Large directory structures, memory leaks, too many concurrent operations
- **Solutions**:
  - Limit recursive depth
  - Use specific file patterns
  - Reduce max concurrent operations
  - Monitor with: `ps aux | grep json2md`

**Missed file changes**
- **Causes**: System overload, file system limitations, rapid successive changes
- **Solutions**:
  - Increase debounce delay
  - Check system load: `uptime`
  - Verify file system supports notifications
  - Reduce concurrent operations

### Error Codes and Meanings

| Error Category | Severity | Description | Retryable | Common Causes |
|----------------|----------|-------------|-----------|---------------|
| **FileSystem** | Medium-High | File system operation errors | Yes | Permission issues, missing files, disk space |
| **Conversion** | Low-Medium | JSON to Markdown conversion errors | Partial | Invalid JSON, unsupported structures |
| **WatchSystem** | High-Critical | Watch system failures | Limited | Resource limits, fsnotify issues |
| **Configuration** | High | Invalid configuration parameters | No | Wrong arguments, invalid paths |
| **Permission** | High | Access permission errors | No | File permissions, user privileges |
| **Resource** | High-Critical | System resource exhaustion | Yes | Memory, file descriptors, disk space |

### Diagnostic Commands

#### Check System Resources
```bash
# Check file descriptor limits
ulimit -n

# Check available disk space
df -h

# Check memory usage
free -h

# Check system load
uptime

# Monitor process resources
top -p $(pgrep json2md)
```

#### Validate Configuration
```bash
# Test file permissions
ls -la /path/to/watched/files

# Test write permissions
touch /path/to/output/test.md && rm /path/to/output/test.md

# Validate JSON files
cat file.json | python -m json.tool

# Check file system notifications support
# On Linux: check if inotify is available
ls /proc/sys/fs/inotify/
```

#### Debug Watch Mode
```bash
# Run with verbose output (remove --quiet)
./json2md --watch-dir ./data --output-dir ./output

# Test with single file first
./json2md --watch single-file.json

# Use minimal configuration
./json2md --watch-dir ./test --pattern "test.json" --debounce 2s
```

### Performance Optimization

#### For Large Projects
```bash
# Use specific patterns to limit scope
./json2md --watch-dir ./src --pattern "config*.json" --recursive

# Increase debounce for stability
./json2md --watch-dir ./project --debounce 2s --quiet

# Limit output to specific directory
./json2md --watch-dir ./input --output-dir ./docs --pattern "*.json"
```

#### For Development Environments
```bash
# Fast response for active development
./json2md --watch-dir ./dev --debounce 200ms --pattern "*.json"

# Quiet mode to reduce noise
./json2md --watch-dir ./src --recursive --quiet --output-dir ./generated
```

### Getting Help

If you encounter issues:

1. **Check the basics**:
   - Verify JSON file validity
   - Confirm file paths and permissions
   - Review command-line arguments

2. **Review error messages**:
   - Error messages include category, severity, and suggestions
   - Check the specific error code and category
   - Follow the provided suggestions

3. **Test incrementally**:
   - Start with single file conversion
   - Test watch mode with one file
   - Gradually increase complexity

4. **Check system resources**:
   - Monitor CPU, memory, and disk usage
   - Verify file descriptor limits
   - Check available disk space

5. **Enable verbose logging**:
   - Remove `--quiet` flag for detailed output
   - Monitor system logs for additional information
   - Use diagnostic commands to validate configuration

6. **Community support**:
   - Check existing issues in the repository
   - Provide error messages and system information when reporting issues
   - Include steps to reproduce the problem

---

*Built with ❤️ in Go*