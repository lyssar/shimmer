<div align="center">
  <img src="assets/logo.png" alt="Shimmer Logo" width="200"/>
  
  # Shimmer
  
  **A beautiful, adaptive slog handler for Go**
  
  [![Go Reference](https://pkg.go.dev/badge/github.com/lyssar/shimmer.svg)](https://pkg.go.dev/github.com/lyssar/shimmer)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
  
  *Automatically adapts between stunning terminal output and structured pipeline logs*
</div>

---

## ✨ Features

- 🎨 **Smart TTY Detection** - Automatically switches between terminal and pipeline modes
- 💎 **UX-First Design** - Beautiful pastel colors, clean layouts, easy on the eyes
- 📊 **Structured Output** - Machine-readable logs for CI/CD and log aggregation
- ⚡ **Zero Configuration** - Works perfectly out of the box
- 🔧 **Fully Compatible** - Drop-in replacement for Go's standard `log/slog`
- 🎭 **Powered by Lipgloss** - Leverages [Charmbracelet](https://github.com/charmbracelet/lipgloss) for stunning visuals

## 📦 Installation

```bash
go get github.com/lyssar/shimmer
```

## 🚀 Quick Start

```go
package main

import (
    "log/slog"
    "github.com/lyssar/shimmer"
)

func main() {
    // Bootstrap with defaults and set as global logger
    shimmer.BootstrapDefault()
    
    // Use standard slog functions
    slog.Info("Application started", "version", "1.0.0")
    slog.Debug("Processing request", "user", "alice", "duration_ms", 42)
    slog.Warn("Rate limit approaching", "usage", "85%")
    slog.Error("Database connection failed", "error", "timeout")
}
```

That's it! Shimmer will automatically detect if you're in a terminal or pipeline and format accordingly.

## 📖 Usage Guide

### Bootstrap Options

#### 1. Default Setup (Recommended)
Sets up Shimmer as your global logger with sensible defaults:

```go
shimmer.BootstrapDefault()
slog.Info("Ready to go!")
```

#### 2. Custom Configuration
Fine-tune your logger settings:

```go
logger := shimmer.Bootstrap(&shimmer.Config{
    Level:        slog.LevelDebug,    // Set minimum log level
    Writer:       os.Stdout,          // Specify output writer
    SetAsDefault: true,               // Set as global default logger
})

logger.Info("Custom logger ready", "config", "debug")
```

#### 3. Level-Specific Logger
Create a logger with a specific level:

```go
// Debug logger for development
debugLogger := shimmer.BootstrapWithLevel(slog.LevelDebug)
debugLogger.Debug("Detailed diagnostics", "state", "initializing")

// Error-only logger for production
errorLogger := shimmer.BootstrapWithLevel(slog.LevelError)
errorLogger.Error("Critical failure", "component", "database")
```

### Working with Attributes

Shimmer supports all standard slog attribute patterns:

```go
// Simple key-value pairs
slog.Info("User login", "username", "alice", "ip", "192.168.1.1")

// With structured context
logger := slog.With("service", "api", "version", "2.0")
logger.Info("Request handled", "endpoint", "/users", "status", 200)

// Grouped attributes
slog.Info("Transaction complete",
    slog.Group("payment",
        slog.String("method", "credit_card"),
        slog.Float64("amount", 99.99),
    ),
)
```

### Log Levels

Shimmer supports all standard slog levels with beautiful visual differentiation:

```go
slog.Debug("Verbose debugging info")   // Gray bar - for development
slog.Info("Normal operation")          // Blue bar - general info
slog.Warn("Something needs attention") // Yellow bar - warnings
slog.Error("Something went wrong")     // Red bar - errors (bold)
```

## 🎨 Output Modes

### Terminal Mode (TTY)
When running in a terminal, Shimmer provides a clean, multi-line format with colored bars:

<div align="center">
  <img src="assets/example.png" alt="Shimmer Terminal Output Example" width="600"/>
</div>

**Design highlights:**
- **Colored bars** - Level-specific colors (debug/info/warn/error)
- **Message-first** - Important content is prominent and bold
- **Subdued metadata** - Timestamps and attributes in muted colors
- **Clean spacing** - Perfect balance between compact and readable
- **Visual continuity** - Bars connect message and metadata seamlessly

### Pipeline Mode (Non-TTY)
When piped or in CI/CD, Shimmer outputs structured, parseable logs:

```
level=INFO time=2026-02-09T15:04:23.000Z msg="Application started" version=1.0.0
level=INFO time=2026-02-09T15:04:24.000Z msg="Processing request" user="alice" duration_ms=42
level=WARN time=2026-02-09T15:04:25.000Z msg="Rate limit approaching" usage="85%"
level=ERROR time=2026-02-09T15:04:26.000Z msg="Database connection failed" error="timeout"
```

**Perfect for:**
- CI/CD pipelines (GitHub Actions, GitLab CI, etc.)
- Log aggregation systems (ELK, Splunk, Datadog)
- Text processing tools (`grep`, `awk`, `jq`)
- Container orchestration (Kubernetes, Docker)

## 🎯 Use Cases

### Web Server Logging

```go
package main

import (
    "log/slog"
    "net/http"
    "github.com/lyssar/shimmer"
)

func main() {
    shimmer.Bootstrap(&shimmer.Config{
        Level:        slog.LevelInfo,
        SetAsDefault: true,
    })
    
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        slog.Info("Request received",
            "method", r.Method,
            "path", r.URL.Path,
            "remote", r.RemoteAddr,
        )
        w.Write([]byte("Hello, World!"))
    })
    
    slog.Info("Server starting", "port", 8080)
    http.ListenAndServe(":8080", nil)
}
```

### CLI Application

```go
package main

import (
    "flag"
    "log/slog"
    "github.com/lyssar/shimmer"
)

func main() {
    verbose := flag.Bool("verbose", false, "Enable verbose logging")
    flag.Parse()
    
    level := slog.LevelInfo
    if *verbose {
        level = slog.LevelDebug
    }
    
    shimmer.Bootstrap(&shimmer.Config{
        Level:        level,
        SetAsDefault: true,
    })
    
    slog.Info("CLI tool started")
    slog.Debug("Verbose mode enabled", "args", flag.Args())
    
    // Your CLI logic here
}
```

### Multiple Loggers

```go
package main

import (
    "log/slog"
    "os"
    "github.com/lyssar/shimmer"
)

func main() {
    // Main application logger
    appLogger := shimmer.Bootstrap(&shimmer.Config{
        Level:        slog.LevelInfo,
        Writer:       os.Stdout,
        SetAsDefault: true,
    })
    
    // Separate debug logger for specific component
    debugLogger := shimmer.Bootstrap(&shimmer.Config{
        Level:        slog.LevelDebug,
        Writer:       os.Stderr,
        SetAsDefault: false,
    }).With("component", "diagnostics")
    
    appLogger.Info("Application running")
    debugLogger.Debug("Detailed component state", "state", "active")
}
```

## 🧪 Testing Your Integration

Try these commands to see both output modes:

```bash
# Terminal mode (colored, formatted)
go run main.go

# Pipeline mode (structured)
go run main.go | cat

# Save logs to file (structured)
go run main.go > app.log

# Filter logs with grep (pipeline mode)
go run main.go 2>&1 | grep ERROR
```

## 💡 Tips & Best Practices

1. **Use `BootstrapDefault()` for most cases** - It sets sensible defaults and works globally
2. **Add context with `.With()`** - Attach common attributes to logger instances
3. **Use appropriate log levels** - Debug for development, Info for normal ops, Warn/Error for issues
4. **Test both modes** - Run with `| cat` to verify pipeline output works
5. **Leverage structured logging** - Use key-value pairs instead of formatting strings
6. **Consider log levels in production** - Set to `LevelInfo` or `LevelWarn` to reduce noise

## 📚 API Reference

### Configuration Types

```go
type Config struct {
    Level        slog.Level  // Minimum log level (default: Info)
    Writer       io.Writer   // Output writer (default: os.Stdout)
    SetAsDefault bool        // Set as global logger (default: false)
}
```

### Bootstrap Functions

```go
// Bootstrap with custom config
func Bootstrap(config *Config) *slog.Logger

// Bootstrap with defaults and set as global logger
func BootstrapDefault() *slog.Logger

// Bootstrap with specific level (not set as default)
func BootstrapWithLevel(level slog.Level) *slog.Logger
```

### Handler

```go
// Create a custom handler (advanced usage)
func NewHandler(w io.Writer, opts *slog.HandlerOptions) *Handler
```

## 🤝 Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

## 📄 License

Shimmer is released under the [MIT License](LICENSE).

## 🙏 Acknowledgments

- Built with [Charmbracelet Lipgloss](https://github.com/charmbracelet/lipgloss) for beautiful terminal styling
- Inspired by the need for developer-friendly logging that also works in production
- Designed with a UX-first philosophy - logs should be easy to read, not just functional

---

<div align="center">
  Made with ❤️ for the Go community
</div>
