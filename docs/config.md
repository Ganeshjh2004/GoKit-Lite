# Config Package (`config/`)

The `config` package provides a foundational configuration management system. Currently, it acts as a centralized abstraction layer for environment variable retrieval.

## Features (v1.0)
- Retrieves environment variables via a safe `os.Getenv` wrapper.
- Supports default fallbacks for missing environment variables.
- Loads `.env` files dynamically, safely skipping if they don't exist.
- Provides a `.env.example` template for documenting required application settings.

## API

```go
// Get retrieves the value of the environment variable named by the key.
// It returns an empty string if the variable is not present.
func Get(key string) string

// GetOrDefault retrieves the value of the environment variable named by the key.
// If the variable is not present or is empty, it returns the provided defaultVal.
func GetOrDefault(key, defaultVal string) string

// Load reads an environment file from the given path and loads its contents into the system environment.
// Returns an error if the file cannot be read or parsed.
func Load(path string) error

// LoadIfExists attempts to load an environment file if it exists.
// If the file does not exist, it safely returns nil without error.
func LoadIfExists(path string) error
```

## Example Usage

```go
package main

import (
    "fmt"
    
    "github.com/sgdevelopers29-afk/GoKit-Lite/config"
)

func main() {
    // 1. Safely load .env file if present (useful for local dev)
    err := config.LoadIfExists(".env")
    if err != nil {
        fmt.Println("Error parsing .env file:", err)
    }
    
    // 2. Load file strictly (fails if missing)
    // err = config.Load(".env.production")
    
    // 3. Get with default fallback
    port := config.GetOrDefault("PORT", "8080")
    fmt.Println("Server running on port:", port)
    
    // 4. Get strictly (returns empty string if missing)
    secret := config.Get("JWT_SECRET")
    if secret == "" {
        fmt.Println("Warning: JWT_SECRET not set!")
    }
}
```
