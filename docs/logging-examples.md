# Logging Examples

## Usage Patterns

### Initialize Logger (Application Startup)

```go
package main

import (
    "github.com/johanforsgren/malice/internal/log"
)

func main() {
    // Initialize logger with environment-based configuration
    log.Init()

    // Rest of application...
}
```

### Component Logger

```go
package matcher

import (
    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentMatcher)

func Match(rule Rule, req Request) bool {
    logger.Debug().
        Str("rule_name", rule.Name).
        Str("path", req.Path).
        Msg("evaluating rule")

    // Matching logic...
}
```

### Request-Scoped Logger

```go
package runner

import (
    "github.com/johanforsgren/malice/internal/log"
)

func Execute(requestID string, action Action) error {
    logger := log.WithRequest(log.ComponentRunner, requestID)

    logger.Info().
        Str("action_type", action.Type).
        Msg("executing action")

    // Execution logic...
}
```

### Conditional Debug Logging

```go
// Avoid expensive operations when debug is disabled
if logger.Debug().Enabled() {
    expensiveData := computeExpensiveDebugInfo()
    logger.Debug().
        Interface("data", expensiveData).
        Msg("debug info")
}
```

### Error Logging with Context

```go
file, err := os.Open(configPath)
if err != nil {
    logger.Error().
        Err(err).
        Str("config_file", configPath).
        Str("context", "loading scenario").
        Msg("failed to open file")
    return err
}
```

### Duration Logging

```go
start := time.Now()
// ... do work ...
elapsed := time.Since(start)

logger.Info().
    Dur("duration", elapsed).
    Msg("operation completed")
```

### Sanitizing Sensitive Data

```go
logger.Info().
    Str("authorization", log.SanitizeAuthHeader(req.Header.Get("Authorization"))).
    Str("path", req.URL.Path).
    Msg("request received")
// Outputs: "authorization": "Bearer ***"
```

## Real-World Scenarios

### HTTP Request Processing

```go
package http

import (
    "net/http"
    "time"

    "github.com/google/uuid"
    "github.com/johanforsgren/malice/internal/log"
)

func HandleRequest(w http.ResponseWriter, r *http.Request) {
    requestID := uuid.New().String()[:12]
    logger := log.WithRequest(log.ComponentHTTP, requestID)

    logger.Info().
        Str("method", r.Method).
        Str("path", r.URL.Path).
        Str("remote_addr", r.RemoteAddr).
        Msg("request received")

    start := time.Now()
    defer func() {
        logger.Info().
            Dur("duration", time.Since(start)).
            Msg("request completed")
    }()

    // Handle request...
}
```

### Rule Matching Flow

```go
package matcher

import (
    "math/rand"

    "github.com/johanforsgren/malice/internal/log"
)

type MatchResult struct {
    Matched  bool
    Injected bool
    RuleName string
}

func EvaluateRules(requestID string, rules []Rule, req Request) *MatchResult {
    logger := log.WithRequest(log.ComponentMatcher, requestID)

    for _, rule := range rules {
        if !rule.Enabled {
            logger.Trace().
                Str("rule_name", rule.Name).
                Msg("rule disabled")
            continue
        }

        matched := matchRule(rule, req)

        if logger.Trace().Enabled() {
            logger.Trace().
                Str("rule_name", rule.Name).
                Bool("method_match", matchMethod(rule, req)).
                Bool("path_match", matchPath(rule, req)).
                Bool("overall_match", matched).
                Msg("evaluating matcher")
        }

        if !matched {
            continue
        }

        // Probability check
        randomValue := rand.Float64()
        shouldInject := randomValue < rule.Probability

        if shouldInject {
            logger.Info().
                Str("method", req.Method).
                Str("path", req.Path).
                Str("remote_addr", req.RemoteAddr).
                Str("rule_name", rule.Name).
                Bool("rule_matched", true).
                Float64("probability", rule.Probability).
                Float64("random_value", randomValue).
                Bool("injected", true).
                Str("action_type", rule.Action.Type).
                Msg("rule matched")

            return &MatchResult{
                Matched:  true,
                Injected: true,
                RuleName: rule.Name,
            }
        } else {
            logger.Debug().
                Str("method", req.Method).
                Str("path", req.Path).
                Str("remote_addr", req.RemoteAddr).
                Str("rule_name", rule.Name).
                Bool("rule_matched", true).
                Float64("probability", rule.Probability).
                Float64("random_value", randomValue).
                Bool("injected", false).
                Str("reason", "random_value exceeds probability").
                Msg("probability check failed")

            return &MatchResult{
                Matched:  true,
                Injected: false,
                RuleName: rule.Name,
            }
        }
    }

    logger.Debug().
        Str("method", req.Method).
        Str("path", req.Path).
        Str("remote_addr", req.RemoteAddr).
        Int("rules_evaluated", len(rules)).
        Msg("no rule matched")

    return nil
}
```

### Action Execution with Detailed Logging

```go
package runner

import (
    "time"

    "github.com/johanforsgren/malice/internal/log"
)

func ExecuteDelay(requestID, ruleName string, delayMS int64) error {
    logger := log.WithRequest(log.ComponentRunner, requestID)

    started := time.Now()

    logger.Info().
        Str("rule_name", ruleName).
        Str("action_type", "delay").
        Int64("delay_ms", delayMS).
        Time("delay_started_at", started).
        Msg("starting delay")

    time.Sleep(time.Duration(delayMS) * time.Millisecond)

    completed := time.Now()
    actualDuration := completed.Sub(started).Milliseconds()

    logger.Info().
        Str("rule_name", ruleName).
        Str("action_type", "delay").
        Int64("delay_ms", delayMS).
        Time("delay_started_at", started).
        Time("delay_completed_at", completed).
        Int64("duration_ms", actualDuration).
        Msg("delay injected")

    return nil
}

func ExecuteError(requestID, ruleName string, statusCode int, body string, headers map[string]string) error {
    logger := log.WithRequest(log.ComponentRunner, requestID)

    logger.Info().
        Str("rule_name", ruleName).
        Str("action_type", "error").
        Int("status_code", statusCode).
        Str("response_body", truncate(body, 200)).
        Interface("response_headers", headers).
        Msg("error response injected")

    // Write response...
    return nil
}

func truncate(s string, maxLen int) string {
    if len(s) <= maxLen {
        return s
    }
    return s[:maxLen] + "..."
}
```

### Configuration Loading

```go
package config

import (
    "os"

    "gopkg.in/yaml.v3"
    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentConfig)

func Load(path string) (*Config, error) {
    logger.Debug().
        Str("config_file", path).
        Msg("loading configuration")

    data, err := os.ReadFile(path)
    if err != nil {
        logger.Error().
            Err(err).
            Str("config_file", path).
            Str("context", "reading file").
            Msg("failed to read config")
        return nil, err
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        logger.Error().
            Err(err).
            Str("config_file", path).
            Str("context", "parsing yaml").
            Msg("invalid configuration")
        return nil, err
    }

    logger.Info().
        Str("config_file", path).
        Str("version", cfg.Version).
        Int("rules_loaded", len(cfg.Rules)).
        Msg("configuration loaded")

    return &cfg, nil
}
```

### Scenario Lifecycle

```go
package cli

import (
    "time"

    "github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentCLI)

func StartScenario(name, configFile string, cfg *Config) error {
    rulesEnabled := countEnabledRules(cfg.Rules)

    logger.Info().
        Str("scenario_name", name).
        Str("config_file", configFile).
        Int("rules_loaded", len(cfg.Rules)).
        Int("rules_enabled", rulesEnabled).
        Float64("default_probability", cfg.Defaults.Probability).
        Msg("scenario started")

    // Run scenario...
    return nil
}

func StopScenario(name string, duration time.Duration, stats Stats) {
    injectionRate := 0.0
    if stats.TotalRequests > 0 {
        injectionRate = float64(stats.FailuresInjected) / float64(stats.TotalRequests)
    }

    logger.Info().
        Str("scenario_name", name).
        Int64("duration_seconds", int64(duration.Seconds())).
        Int("total_requests", stats.TotalRequests).
        Int("rules_matched", stats.RulesMatched).
        Int("failures_injected", stats.FailuresInjected).
        Float64("injection_rate", injectionRate).
        Msg("scenario stopped")
}
```

## Environment Configuration

```bash
# Set log level (trace, debug, info, warn, error, fatal)
export MALICE_LOG_LEVEL=debug

# Enable pretty console output (for development)
export MALICE_LOG_PRETTY=true

# Run malice
malice start -f config.yaml
```

## Querying Logs

### Find all injections for a specific rule
```bash
cat malice.log | jq 'select(.rule_name == "payment-timeout" and .injected == true)'
```

### Replay a specific request
```bash
cat malice.log | jq 'select(.request_id == "req_7k9m3n2p") | {timestamp, message, action_type, delay_ms, status_code}'
```

### Calculate injection rates by rule
```bash
cat malice.log | jq -s 'group_by(.rule_name) | map({rule: .[0].rule_name, total: length, injected: map(select(.injected == true)) | length})'
```

### Find all errors
```bash
cat malice.log | jq 'select(.level == "error")'
```

### Monitor in real-time (pretty output)
```bash
tail -f malice.log | jq -r '[.timestamp, .level, .component, .message] | @tsv'
```
