# Logging Integration Guide

## Overview

This guide shows how to integrate zerolog logging throughout the malice codebase.

## Application Initialization

Update `cmd/malice/main.go` to initialize logging:

```go
package main

import (
    "github.com/johanforsgren/malice/internal/cli"
    "github.com/johanforsgren/malice/internal/log"
)

func main() {
    // Initialize structured logging first
    log.Init()

    // Execute CLI
    cli.Execute()
}
```

## CLI Integration

Update `internal/cli/root.go` to add logging to commands:

```go
package cli

import (
    "fmt"
    "os"

    "github.com/johanforsgren/malice/internal/log"
    "github.com/johanforsgren/malice/internal/version"
    "github.com/spf13/cobra"
)

var logger = log.With(log.ComponentCLI)

var rootCmd = &cobra.Command{
    Use:   "malice",
    Short: "Failure injection CLI",
    Long:  `Malice is a production-grade failure injection tool for chaos engineering.`,
    PersistentPreRun: func(cmd *cobra.Command, args []string) {
        logger.Debug().
            Str("command", cmd.Name()).
            Strs("args", args).
            Msg("executing command")
    },
    Run: func(cmd *cobra.Command, args []string) {
        cmd.Help()
    },
}

var startCmd = &cobra.Command{
    Use:   "start",
    Short: "Start a failure scenario from file",
    Long:  `Start executing a failure scenario defined in a YAML or JSON file.`,
    Run: func(cmd *cobra.Command, args []string) {
        file, _ := cmd.Flags().GetString("file")
        name, _ := cmd.Flags().GetString("name")
        background, _ := cmd.Flags().GetBool("background")

        logger.Info().
            Str("config_file", file).
            Str("scenario_name", name).
            Bool("background", background).
            Msg("starting scenario")

        // Implementation here...
        fmt.Println("start - not implemented")
    },
}

var statusCmd = &cobra.Command{
    Use:   "status",
    Short: "Show active failure injections",
    Long:  `Display status of all running failure injections.`,
    Run: func(cmd *cobra.Command, args []string) {
        output, _ := cmd.Flags().GetString("output")

        logger.Debug().
            Str("output_format", output).
            Msg("retrieving status")

        // Implementation here...
        fmt.Println("status - not implemented")
    },
}

var validateCmd = &cobra.Command{
    Use:   "validate",
    Short: "Validate a scenario file",
    Long:  `Validate the syntax and structure of a failure scenario file.`,
    Run: func(cmd *cobra.Command, args []string) {
        file, _ := cmd.Flags().GetString("file")
        strict, _ := cmd.Flags().GetBool("strict")

        logger.Info().
            Str("config_file", file).
            Bool("strict", strict).
            Msg("validating configuration")

        // Implementation here...
        fmt.Println("validate - not implemented")
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        logger.Error().
            Err(err).
            Msg("command execution failed")
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

## Package-Level Loggers

Each package should create its own component logger:

### internal/config/loader.go
```go
package config

import (
    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentConfig)

func Load(path string) (*Config, error) {
    logger.Debug().
        Str("config_file", path).
        Msg("loading configuration")

    // Load config...
}
```

### internal/matcher/matcher.go
```go
package matcher

import (
    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentMatcher)

func Match(requestID string, rules []Rule, req Request) *Result {
    reqLogger := log.WithRequest(log.ComponentMatcher, requestID)

    reqLogger.Debug().
        Str("method", req.Method).
        Str("path", req.Path).
        Int("rules_count", len(rules)).
        Msg("matching request")

    // Matching logic...
}
```

### internal/runner/runner.go
```go
package runner

import (
    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentRunner)

func Execute(requestID string, action Action) error {
    reqLogger := log.WithRequest(log.ComponentRunner, requestID)

    reqLogger.Info().
        Str("action_type", action.Type).
        Msg("executing action")

    // Execution logic...
}
```

## Request Context Pattern

For HTTP request handling, create a request-scoped logger and pass it through:

```go
package http

import (
    "net/http"

    "github.com/google/uuid"
    "github.com/johanforsgren/malice/internal/log"
    "github.com/johanforsgren/malice/internal/matcher"
    "github.com/johanforsgren/malice/internal/runner"
)

func HandleRequest(w http.ResponseWriter, r *http.Request) {
    // Generate request ID
    requestID := generateRequestID()

    // Create request-scoped logger
    logger := log.WithRequest(log.ComponentHTTP, requestID)

    logger.Info().
        Str("method", r.Method).
        Str("path", r.URL.Path).
        Str("remote_addr", r.RemoteAddr).
        Msg("request received")

    // Pass request ID to downstream functions
    result := matcher.Match(requestID, rules, convertRequest(r))

    if result != nil && result.Injected {
        err := runner.Execute(requestID, result.Action)
        if err != nil {
            logger.Error().
                Err(err).
                Str("rule_name", result.RuleName).
                Msg("action execution failed")
        }
    }

    logger.Info().
        Int("status_code", 200).
        Msg("request completed")
}

func generateRequestID() string {
    return "req_" + uuid.New().String()[:12]
}
```

## Error Handling Pattern

Always log errors with context:

```go
file, err := os.Open(path)
if err != nil {
    logger.Error().
        Err(err).
        Str("file_path", path).
        Str("context", "opening configuration").
        Msg("file operation failed")
    return nil, fmt.Errorf("failed to open %s: %w", path, err)
}
```

## Testing with Logging

For unit tests, you can disable logging or capture it:

```go
package matcher_test

import (
    "testing"

    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func TestMain(m *testing.M) {
    // Disable logging during tests
    zerolog.SetGlobalLevel(zerolog.Disabled)

    // Or set to debug for verbose test output
    // zerolog.SetGlobalLevel(zerolog.DebugLevel)

    os.Exit(m.Run())
}

func TestMatch(t *testing.T) {
    // Test code...
}
```

## Log Sampling for High-Volume

For high-volume operations, use sampling:

```go
package http

import (
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

// Sample 1 in 100 requests at debug level
var sampledLogger = log.Sample(&zerolog.BurstSampler{
    Burst: 100,
    Period: 1,
})

func logHighVolumeEvent(requestID string) {
    sampledLogger.Debug().
        Str("request_id", requestID).
        Msg("high volume event")
}
```

## Production Configuration

### Systemd Service
```ini
[Service]
Environment="MALICE_LOG_LEVEL=info"
Environment="MALICE_LOG_PRETTY=false"
ExecStart=/usr/local/bin/malice start -f /etc/malice/config.yaml
StandardOutput=append:/var/log/malice/malice.log
```

### Docker
```dockerfile
ENV MALICE_LOG_LEVEL=info
ENV MALICE_LOG_PRETTY=false
```

### Docker Compose
```yaml
services:
  malice:
    image: malice:latest
    environment:
      - MALICE_LOG_LEVEL=info
      - MALICE_LOG_PRETTY=false
    volumes:
      - ./logs:/var/log/malice
```

## Log Aggregation

### JSON to Logfmt (for grep-friendly logs)
```bash
cat malice.log | jq -r '[.timestamp, .level, .component, .message, .request_id // ""] | @tsv'
```

### Import to Elasticsearch
```bash
cat malice.log | jq -c '.' | curl -X POST "localhost:9200/malice-logs/_bulk" -H 'Content-Type: application/json' --data-binary @-
```

### Import to Loki
Configure Promtail to read JSON logs:
```yaml
scrape_configs:
  - job_name: malice
    static_configs:
      - targets:
          - localhost
        labels:
          job: malice
          __path__: /var/log/malice/malice.log
    pipeline_stages:
      - json:
          expressions:
            level: level
            component: component
            message: message
      - labels:
          level:
          component:
```

## Performance Tips

1. **Use `Enabled()` checks** for expensive debug logging
2. **Pre-allocate loggers** with context instead of creating new ones
3. **Avoid logging in hot paths** unless necessary
4. **Use sampling** for high-frequency events
5. **Truncate large payloads** before logging
6. **Use `Dur()` instead of manually calculating durations**

## Migration Checklist

- [ ] Add `log.Init()` to `main.go`
- [ ] Create component loggers in each package
- [ ] Replace all `fmt.Println()` with structured logging
- [ ] Add request ID generation to HTTP handlers
- [ ] Pass request IDs through call chains
- [ ] Add error logging with context
- [ ] Configure log level via environment
- [ ] Test with `MALICE_LOG_PRETTY=true` for development
- [ ] Test with `MALICE_LOG_LEVEL=debug` for debugging
- [ ] Verify JSON output in production mode
- [ ] Set up log aggregation pipeline
