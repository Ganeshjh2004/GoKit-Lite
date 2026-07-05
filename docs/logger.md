# Logger Package (`logger/`)

The `logger` package provides a simple, lightweight, and structured JSON logging mechanism built entirely on the Go standard library, avoiding heavy third-party dependencies.

## Features (v1.0)
- Outputs logs in a structured JSON format natively parseable by log aggregation tools.
- Supports `INFO`, `ERROR`, `WARN`, and `DEBUG` log levels.
- Supports both static messages and formatted strings (e.g., `Infof`, `Errorf`).
- Automatically appends a standard RFC3339 UTC timestamp to all entries.
- Output can be redirected using `SetOutput(io.Writer)`.

## API

```go
// SetOutput allows redirecting the JSON logs from standard out to any io.Writer.
func SetOutput(w io.Writer)

// Basic Logging
func Info(message string)
func Error(message string)
func Warn(message string)
func Debug(message string)

// Formatted Logging
func Infof(format string, args ...any)
func Errorf(format string, args ...any)
func Warnf(format string, args ...any)
func Debugf(format string, args ...any)
```

## Example Usage

```go
package main

import (
    "os"
    
    "github.com/sgdevelopers29-afk/GoKit-Lite/logger"
)

func main() {
    // 1. Optional: Redirect output (e.g., to a file or buffer)
    // logger.SetOutput(os.Stderr)
    
    // 2. Basic logging
    logger.Info("application initialized")
    logger.Warn("running in development mode")
    logger.Debug("cache miss for user_id=123")
    
    // 3. Formatted logging
    port := 8080
    logger.Infof("server listening on port %d", port)
    
    // Simulating an error
    err := os.ErrNotExist
    if err != nil {
        logger.Errorf("failed to open config: %v", err)
        logger.Error("shutting down due to configuration error")
    }
}
```
