# Logging Strategy

## Overview

Malice uses [zerolog](https://github.com/rs/zerolog) for structured, high-performance JSON logging. All logs must support debugging, auditing, and replaying failures.

## Principles

1. **Structured only** - No printf-style logging
2. **JSON format** - Machine-readable, parseable
3. **Request-scoped** - Every log tied to a request ID
4. **Reproducible** - Logs contain enough data to replay scenarios
5. **Performance** - Zero allocation logging where possible

## Log Levels

| Level | Usage | Examples |
|-------|-------|----------|
| `trace` | Extremely verbose, disabled by default | Rule evaluation details, probability calculations |
| `debug` | Development debugging | Configuration parsing, matcher evaluation |
| `info` | Normal operations | Rule hits, injection events, scenario start/stop |
| `warn` | Unexpected but handled | Deprecated config, misconfigured rules |
| `error` | Operation failures | File I/O errors, invalid config, injection failures |
| `fatal` | Unrecoverable errors | Startup failures, critical system errors |

**Default level:** `info`

## Required Fields

Every log entry MUST include:

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `timestamp` | `string` | ISO8601 timestamp | `2025-12-21T20:30:45.123Z` |
| `level` | `string` | Log level | `info` |
| `component` | `string` | Logging component | `matcher`, `runner`, `cli` |
| `message` | `string` | Human-readable message | `rule matched` |

## Request-Scoped Fields

For HTTP failure injection, include:

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `request_id` | `string` | Unique request identifier | `req_7k9m3n2p` |
| `method` | `string` | HTTP method | `POST` |
| `path` | `string` | Request path | `/api/users/123` |
| `remote_addr` | `string` | Client IP | `192.168.1.100` |

## Rule Execution Fields

When evaluating or executing rules:

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `rule_name` | `string` | Rule identifier | `payment-timeout` |
| `rule_matched` | `bool` | Whether rule matched | `true` |
| `probability` | `float64` | Rule probability | `0.3` |
| `random_value` | `float64` | Generated random value | `0.247` |
| `injected` | `bool` | Whether failure was injected | `true` |
| `action_type` | `string` | Action executed | `delay`, `error`, `abort` |

## Action-Specific Fields

### Delay Actions
| Field | Type | Description |
|-------|------|-------------|
| `delay_ms` | `int64` | Delay in milliseconds |
| `delay_min_ms` | `int64` | Minimum random delay |
| `delay_max_ms` | `int64` | Maximum random delay |

### Error Actions
| Field | Type | Description |
|-------|------|-------------|
| `status_code` | `int` | HTTP status code returned |
| `response_body` | `string` | Response body (truncated if large) |

### Abort Actions
| Field | Type | Description |
|-------|------|-------------|
| `abort_timing` | `string` | When to abort (`before_response`, `after_headers`, `mid_body`) |

### Throttle Actions
| Field | Type | Description |
|-------|------|-------------|
| `bytes_per_second` | `int64` | Bandwidth limit |
| `bytes_sent` | `int64` | Actual bytes transmitted |

## Conventions

### Component Names

Use consistent component identifiers:

- `cli` - Command-line interface
- `config` - Configuration parsing
- `matcher` - Rule matching logic
- `runner` - Failure execution
- `http` - HTTP proxy/interceptor
- `target` - Target identification
- `fault.process` - Process fault injection
- `fault.network` - Network fault injection
- `fault.disk` - Disk fault injection
- `fault.resource` - Resource fault injection

### Message Format

Messages should be:
- **Lowercase** - `rule matched` not `Rule Matched`
- **Brief** - 2-4 words
- **Action-oriented** - Use verbs (`started`, `matched`, `injected`)
- **Consistent** - Same event, same message

### Error Logging

Always include:
```go
Err(err)              // Original error
Str("context", "...")  // What was being done
```

### Duration Logging

Use `Dur()` for time.Duration:
```go
Dur("duration", elapsed)  // Automatically formats
```

### Sensitive Data

NEVER log:
- Authorization headers (log presence, not value)
- API keys or secrets
- Password fields
- PII unless explicitly configured

Sanitize:
```go
Str("auth_header", sanitizeAuth(header))  // "Bearer ***"
```

## Example Log Entries

### Rule Match and Injection

```json
{
  "timestamp": "2025-12-21T20:30:45.123Z",
  "level": "info",
  "component": "matcher",
  "message": "rule matched",
  "request_id": "req_7k9m3n2p",
  "method": "POST",
  "path": "/api/payments/process",
  "remote_addr": "192.168.1.100:52341",
  "rule_name": "payment-timeout",
  "rule_matched": true,
  "probability": 0.3,
  "random_value": 0.247,
  "injected": true,
  "action_type": "delay",
  "delay_ms": 5000
}
```

### Rule Match but Drop (Probability)

```json
{
  "timestamp": "2025-12-21T20:30:45.456Z",
  "level": "debug",
  "component": "matcher",
  "message": "probability check failed",
  "request_id": "req_8x2y4z1w",
  "method": "POST",
  "path": "/api/orders",
  "remote_addr": "192.168.1.101:52342",
  "rule_name": "database-timeout",
  "rule_matched": true,
  "probability": 0.3,
  "random_value": 0.782,
  "injected": false,
  "reason": "random_value exceeds probability"
}
```

### Delay Injection Execution

```json
{
  "timestamp": "2025-12-21T20:30:45.789Z",
  "level": "info",
  "component": "runner",
  "message": "delay injected",
  "request_id": "req_7k9m3n2p",
  "method": "POST",
  "path": "/api/payments/process",
  "rule_name": "payment-timeout",
  "action_type": "delay",
  "delay_ms": 5000,
  "delay_started_at": "2025-12-21T20:30:45.789Z",
  "delay_completed_at": "2025-12-21T20:30:50.789Z",
  "duration_ms": 5001
}
```

### Error Response Injection

```json
{
  "timestamp": "2025-12-21T20:31:10.234Z",
  "level": "info",
  "component": "runner",
  "message": "error response injected",
  "request_id": "req_3a5b7c9d",
  "method": "POST",
  "path": "/api/orders",
  "remote_addr": "192.168.1.102:52343",
  "rule_name": "service-unavailable",
  "action_type": "error",
  "status_code": 503,
  "response_body": "{\"error\": \"service temporarily unavailable\"}",
  "response_headers": {
    "Content-Type": "application/json",
    "Retry-After": "30"
  }
}
```

### Connection Abort

```json
{
  "timestamp": "2025-12-21T20:31:15.567Z",
  "level": "info",
  "component": "runner",
  "message": "connection aborted",
  "request_id": "req_9m2n4p6q",
  "method": "GET",
  "path": "/api/downloads/large-file.zip",
  "remote_addr": "192.168.1.103:52344",
  "rule_name": "connection-reset",
  "action_type": "abort",
  "abort_timing": "mid_body",
  "bytes_sent": 2048576,
  "total_bytes": 10485760,
  "percent_complete": 19.5
}
```

### No Rule Match

```json
{
  "timestamp": "2025-12-21T20:31:20.890Z",
  "level": "debug",
  "component": "matcher",
  "message": "no rule matched",
  "request_id": "req_1q3w5e7r",
  "method": "GET",
  "path": "/health",
  "remote_addr": "192.168.1.104:52345",
  "rules_evaluated": 10,
  "evaluation_duration_us": 127
}
```

### Scenario Start

```json
{
  "timestamp": "2025-12-21T20:30:00.000Z",
  "level": "info",
  "component": "cli",
  "message": "scenario started",
  "scenario_name": "chaos-test",
  "config_file": "/etc/malice/http-failures.yaml",
  "rules_loaded": 10,
  "rules_enabled": 8,
  "default_probability": 0.1
}
```

### Scenario Stop

```json
{
  "timestamp": "2025-12-21T20:40:00.000Z",
  "level": "info",
  "component": "cli",
  "message": "scenario stopped",
  "scenario_name": "chaos-test",
  "duration_seconds": 600,
  "total_requests": 15234,
  "rules_matched": 1523,
  "failures_injected": 456,
  "injection_rate": 0.0299
}
```

### Configuration Error

```json
{
  "timestamp": "2025-12-21T20:29:55.123Z",
  "level": "error",
  "component": "config",
  "message": "invalid configuration",
  "config_file": "/etc/malice/broken.yaml",
  "error": "yaml: line 15: mapping values are not allowed in this context",
  "line": 15,
  "context": "parsing rule 'payment-timeout'"
}
```

### Rule Evaluation Detail (Trace)

```json
{
  "timestamp": "2025-12-21T20:30:45.124Z",
  "level": "trace",
  "component": "matcher",
  "message": "evaluating matcher",
  "request_id": "req_7k9m3n2p",
  "rule_name": "payment-timeout",
  "method_match": true,
  "path_match": true,
  "header_match": true,
  "body_match": null,
  "overall_match": true
}
```

## Replay Support

To replay a failure from logs:

1. Extract `request_id` from logs
2. Find all entries with that `request_id`
3. Reconstruct sequence:
   - Rule matching decision (`rule_matched`, `probability`, `random_value`)
   - Action execution (`action_type`, action-specific fields)
   - Timing (`duration_ms`, `delay_ms`)

Example filter:
```bash
cat malice.log | jq 'select(.request_id == "req_7k9m3n2p")'
```

## Performance Considerations

- Use `log.Debug().Enabled()` to avoid expensive operations when debug disabled
- Pre-allocate logger with request context: `log := log.With().Str("request_id", id).Logger()`
- Avoid logging in hot paths unless necessary
- Sample high-frequency events at info level if needed

## Configuration

See `internal/log/logger.go` for logger initialization:
- Environment-based level: `MALICE_LOG_LEVEL`
- JSON output for production
- Pretty console output for development (`MALICE_LOG_PRETTY=true`)
- Sampling for high-volume scenarios
