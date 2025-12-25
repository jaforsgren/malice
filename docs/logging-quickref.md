# Logging Quick Reference

## Setup

```go
import "github.com/johanforsgren/malice/internal/log"

// In main.go
log.Init()

// Component logger
var logger = log.With(log.ComponentMatcher)

// Request-scoped logger
reqLogger := log.WithRequest(log.ComponentRunner, requestID)
```

## Log Levels

```go
logger.Trace().Msg("extremely verbose")  // Development only
logger.Debug().Msg("debug info")         // Development/troubleshooting
logger.Info().Msg("normal operation")    // Default production level
logger.Warn().Msg("unexpected but ok")   // Warnings
logger.Error().Msg("operation failed")   // Errors
logger.Fatal().Msg("cannot continue")    // Fatal errors
```

## Common Patterns

### Basic Message
```go
logger.Info().Msg("scenario started")
```

### With Fields
```go
logger.Info().
    Str("rule_name", "payment-timeout").
    Int("status_code", 503).
    Float64("probability", 0.3).
    Bool("injected", true).
    Msg("rule matched")
```

### With Error
```go
logger.Error().
    Err(err).
    Str("file_path", path).
    Msg("failed to open file")
```

### With Duration
```go
logger.Info().
    Dur("duration", elapsed).
    Msg("operation completed")
```

### Request Context
```go
logger.Info().
    Str("request_id", reqID).
    Str("method", "POST").
    Str("path", "/api/users").
    Str("remote_addr", "192.168.1.100").
    Msg("request received")
```

### Conditional Debug
```go
if logger.Debug().Enabled() {
    expensiveData := computeDebugInfo()
    logger.Debug().
        Interface("data", expensiveData).
        Msg("debug data")
}
```

### Sanitize Sensitive Data
```go
logger.Info().
    Str("auth", log.SanitizeAuthHeader(header)).
    Msg("authenticated request")
```

## Field Types

| Type | Method | Example |
|------|--------|---------|
| `string` | `Str(key, val)` | `Str("path", "/api")` |
| `int` | `Int(key, val)` | `Int("status", 200)` |
| `int64` | `Int64(key, val)` | `Int64("bytes", 1024)` |
| `float64` | `Float64(key, val)` | `Float64("rate", 0.5)` |
| `bool` | `Bool(key, val)` | `Bool("enabled", true)` |
| `error` | `Err(err)` | `Err(err)` |
| `time.Time` | `Time(key, val)` | `Time("started", t)` |
| `time.Duration` | `Dur(key, val)` | `Dur("elapsed", d)` |
| `any` | `Interface(key, val)` | `Interface("data", obj)` |

## Components

```go
log.ComponentCLI             // "cli"
log.ComponentConfig          // "config"
log.ComponentMatcher         // "matcher"
log.ComponentRunner          // "runner"
log.ComponentHTTP            // "http"
log.ComponentTarget          // "target"
log.ComponentFaultProcess    // "fault.process"
log.ComponentFaultNetwork    // "fault.network"
log.ComponentFaultDisk       // "fault.disk"
log.ComponentFaultResource   // "fault.resource"
```

## Environment Variables

```bash
# Set log level (trace, debug, info, warn, error, fatal)
export MALICE_LOG_LEVEL=debug

# Pretty console output (development)
export MALICE_LOG_PRETTY=true

# Production (JSON)
export MALICE_LOG_LEVEL=info
unset MALICE_LOG_PRETTY
```

## Query Logs

### By Request ID
```bash
cat malice.log | jq 'select(.request_id == "req_7k9m3n2p")'
```

### By Rule Name
```bash
cat malice.log | jq 'select(.rule_name == "payment-timeout")'
```

### Only Errors
```bash
cat malice.log | jq 'select(.level == "error")'
```

### Injected Failures
```bash
cat malice.log | jq 'select(.injected == true)'
```

### Calculate Injection Rate
```bash
cat malice.log | jq -s '
  group_by(.rule_name) |
  map({
    rule: .[0].rule_name,
    matched: map(select(.rule_matched == true)) | length,
    injected: map(select(.injected == true)) | length
  })
'
```

### Real-time Monitoring
```bash
tail -f malice.log | jq -r '[.timestamp, .level, .component, .message] | @tsv'
```

## Best Practices

✓ Always include `component` field
✓ Use request IDs for tracing
✓ Log errors with context
✓ Use `Dur()` for durations
✓ Sanitize sensitive data
✓ Use appropriate log levels
✓ Keep messages brief (2-4 words)
✓ Use lowercase messages
✓ Check `Enabled()` for expensive debug logs

✗ Don't use `fmt.Println()`
✗ Don't log secrets or PII
✗ Don't log in hot paths unnecessarily
✗ Don't create new loggers repeatedly
✗ Don't use printf-style formatting
