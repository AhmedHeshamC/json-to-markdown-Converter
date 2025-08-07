# Debouncing Mechanism

## Overview

The debouncing mechanism in the watch mode prevents excessive file conversions when files are modified rapidly in succession. This is particularly important when editors save files multiple times during editing or when automated tools make frequent changes.

## How It Works

### Per-File Debouncing

- Each file has its own debounce timer
- When a file event is received, any existing timer for that file is cancelled
- A new timer is started with the configured debounce delay
- Only when the timer expires is the event actually processed
- This ensures that rapid successive changes to the same file result in only one conversion

### Configurable Delay

- Default debounce delay: 500ms
- Minimum delay: 10ms (for security)
- Maximum delay: 1 hour (to prevent DoS)
- Can be configured via `SetDebounceDelay()`

### Thread Safety

- All debouncing operations are protected by mutexes
- Safe for concurrent access from multiple goroutines
- Proper cleanup of resources when stopping

## Security Features

### Path Validation

- All file paths are validated before debouncing
- Directory traversal attacks are prevented
- Absolute paths outside working directory are rejected

### Resource Protection

- Maximum debounce delay is capped to prevent DoS
- Zero delays are converted to minimum safe values
- Proper cleanup of timers and pending events

### Race Condition Prevention

- Double-checking of paths in timer callbacks
- Atomic operations for timer management
- Proper synchronization of shared state

## Usage Examples

### Basic Usage

```go
processor := NewEventProcessor()
processor.SetDebounceDelay(200 * time.Millisecond)

// Set callback for processed events
processor.SetEventCallback(func(event FileEvent) error {
    // Handle the debounced event
    return convertFile(event.Path)
})

// Process events (will be debounced)
processor.ProcessEvent(FileEvent{
    Path: "data.json",
    Operation: fsnotify.Write,
    Timestamp: time.Now(),
})
```

### With Custom Callback

```go
processor := NewEventProcessorWithCallback(func(event FileEvent) error {
    fmt.Printf("Processing debounced event: %s\n", event.Path)
    return nil
})
```

### Cleanup

```go
// Always call Stop() to clean up resources
defer processor.Stop()
```

## Testing

The debouncing mechanism includes comprehensive tests:

- **Single File Debouncing**: Verifies that rapid changes to one file result in one conversion
- **Multiple File Debouncing**: Ensures per-file debouncing doesn't affect other files
- **Timer Cancellation**: Tests that new events cancel previous timers
- **Concurrent Access**: Validates thread safety under concurrent load
- **Resource Cleanup**: Ensures proper cleanup of timers and pending events
- **Security Validation**: Tests that debouncing doesn't bypass security checks

## Performance Characteristics

### Memory Usage

- O(n) memory usage where n is the number of files with pending events
- Automatic cleanup when events are processed or cancelled
- No memory leaks with proper Stop() usage

### CPU Usage

- Minimal CPU overhead for timer management
- Efficient cancellation of previous timers
- Lock contention minimized with read/write mutexes

### Scalability

- Scales linearly with number of watched files
- Independent timers per file prevent blocking
- Configurable delays allow tuning for different use cases

## Best Practices

1. **Choose Appropriate Delays**: Balance responsiveness vs. efficiency
2. **Always Call Stop()**: Prevent resource leaks
3. **Handle Callback Errors**: Implement proper error handling in callbacks
4. **Monitor Resource Usage**: Watch memory usage in long-running applications
5. **Test Under Load**: Verify behavior with high-frequency file changes

## Troubleshooting

### Events Not Processing

- Check if debounce delay is too long
- Verify callback is set correctly
- Ensure Stop() hasn't been called

### High Memory Usage

- Call Stop() when done
- Check for excessive pending events
- Consider shorter debounce delays

### Race Conditions

- All operations are thread-safe by design
- Use proper synchronization in callbacks
- Don't access processor state directly