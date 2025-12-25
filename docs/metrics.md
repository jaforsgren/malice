# Internal Metrics

## Overview

Malice tracks internal metrics using Prometheus-style counters and gauges. Metrics are stored in-memory and available via `malice status` command. Future versions will expose a `/metrics` endpoint for Prometheus scraping.

## Design Principles

- **Simple counters and gauges** - No histograms or summaries initially
- **In-memory only** - No external dependencies for Phase 1
- **CLI accessible** - Metrics available via `malice status` command
- **Label-based** - Use labels for rule names, action types, etc.
- **Reset on restart** - Metrics don't persist across restarts

## Core Metrics

### Request Processing

#### `malice_requests_total`
**Type:** Counter
**Description:** Total HTTP requests processed by malice
**Labels:**
- `method` - HTTP method (GET, POST, etc.)

**Example:**
```
malice_requests_total{method="GET"} 1523
malice_requests_total{method="POST"} 847
```

#### `malice_requests_current`
**Type:** Gauge
**Description:** Currently processing requests
**Labels:** None

**Example:**
```
malice_requests_current 12
```

### Rule Matching

#### `malice_rules_evaluated_total`
**Type:** Counter
**Description:** Total number of rule evaluations performed
**Labels:** None

**Example:**
```
malice_rules_evaluated_total 15234
```

#### `malice_rules_matched_total`
**Type:** Counter
**Description:** Rules that matched request criteria
**Labels:**
- `rule_name` - Name of the rule that matched

**Example:**
```
malice_rules_matched_total{rule_name="payment-timeout"} 456
malice_rules_matched_total{rule_name="database-slow"} 234
```

### Failure Injection

#### `malice_injections_total`
**Type:** Counter
**Description:** Total failures injected (probability check passed)
**Labels:**
- `rule_name` - Rule that triggered injection
- `action_type` - Type of action (delay, error, abort, etc.)

**Example:**
```
malice_injections_total{rule_name="payment-timeout",action_type="delay"} 137
malice_injections_total{rule_name="service-down",action_type="error"} 23
```

#### `malice_injections_dropped_total`
**Type:** Counter
**Description:** Matched rules where probability check failed (no injection)
**Labels:**
- `rule_name` - Rule that matched but didn't inject

**Example:**
```
malice_injections_dropped_total{rule_name="payment-timeout"} 319
```

#### `malice_injections_active`
**Type:** Gauge
**Description:** Currently active injections (delays in progress, etc.)
**Labels:**
- `action_type` - Type of action in progress

**Example:**
```
malice_injections_active{action_type="delay"} 5
malice_injections_active{action_type="throttle"} 2
```

### Action-Specific Metrics

#### `malice_delay_duration_seconds_total`
**Type:** Counter
**Description:** Total seconds of delay injected
**Labels:**
- `rule_name` - Rule that caused delay

**Example:**
```
malice_delay_duration_seconds_total{rule_name="payment-timeout"} 685.5
```

#### `malice_errors_injected_total`
**Type:** Counter
**Description:** Total error responses returned
**Labels:**
- `rule_name` - Rule that caused error
- `status_code` - HTTP status code returned

**Example:**
```
malice_errors_injected_total{rule_name="service-down",status_code="503"} 45
malice_errors_injected_total{rule_name="rate-limit",status_code="429"} 123
```

#### `malice_connections_aborted_total`
**Type:** Counter
**Description:** Total connections aborted mid-stream
**Labels:**
- `rule_name` - Rule that caused abort
- `timing` - When abort occurred (before_response, after_headers, mid_body)

**Example:**
```
malice_connections_aborted_total{rule_name="connection-reset",timing="mid_body"} 12
```

#### `malice_bytes_throttled_total`
**Type:** Counter
**Description:** Total bytes transmitted under throttle
**Labels:**
- `rule_name` - Rule that caused throttle

**Example:**
```
malice_bytes_throttled_total{rule_name="slow-download"} 10485760
```

### Errors and Health

#### `malice_errors_total`
**Type:** Counter
**Description:** Internal errors encountered during operation
**Labels:**
- `component` - Component where error occurred
- `error_type` - Type of error (config_load, rule_match, action_execute)

**Example:**
```
malice_errors_total{component="config",error_type="config_load"} 0
malice_errors_total{component="runner",error_type="action_execute"} 2
```

### Scenario Information

#### `malice_scenario_info`
**Type:** Gauge
**Description:** Metadata about current scenario (value always 1 when running)
**Labels:**
- `scenario_name` - Name of running scenario
- `config_file` - Path to config file
- `version` - Malice version

**Example:**
```
malice_scenario_info{scenario_name="chaos-test",config_file="/etc/malice/config.yaml",version="dev"} 1
```

#### `malice_scenario_start_timestamp_seconds`
**Type:** Gauge
**Description:** Unix timestamp when scenario started
**Labels:** None

**Example:**
```
malice_scenario_start_timestamp_seconds 1703188245
```

#### `malice_rules_loaded`
**Type:** Gauge
**Description:** Number of rules loaded from config
**Labels:** None

**Example:**
```
malice_rules_loaded 10
```

#### `malice_rules_enabled`
**Type:** Gauge
**Description:** Number of enabled rules
**Labels:** None

**Example:**
```
malice_rules_enabled 8
```

## Calculated Metrics

These are derived from core metrics:

### Injection Rate
```
malice_injections_total / malice_requests_total
```

### Match Rate
```
malice_rules_matched_total / malice_requests_total
```

### Drop Rate (Probability Failures)
```
malice_injections_dropped_total / malice_rules_matched_total
```

### Uptime
```
time.Now() - malice_scenario_start_timestamp_seconds
```

## Status Output Format

### Table Format (default)
```
MALICE STATUS

Scenario: chaos-test
Config: /etc/malice/http-failures.yaml
Uptime: 10m 30s

REQUESTS
  Total:      15234
  Current:    12

RULES
  Loaded:     10
  Enabled:    8
  Matched:    1523 (10.0%)

INJECTIONS
  Total:      456 (3.0% of requests)
  Dropped:    1067 (70.0% of matches)
  Active:     5

BY RULE
  payment-timeout     matched=456  injected=137  dropped=319
  database-slow       matched=234  injected=70   dropped=164
  service-down        matched=89   injected=23   dropped=66

BY ACTION TYPE
  delay      137 (30.0%)
  error      123 (27.0%)
  abort      89  (19.5%)
  throttle   107 (23.5%)

ERRORS
  Total: 2
    runner.action_execute: 2
```

### JSON Format
```json
{
  "scenario": {
    "name": "chaos-test",
    "config_file": "/etc/malice/http-failures.yaml",
    "version": "dev",
    "started_at": "2025-12-21T20:30:00Z",
    "uptime_seconds": 630
  },
  "requests": {
    "total": 15234,
    "current": 12,
    "by_method": {
      "GET": 10123,
      "POST": 5111
    }
  },
  "rules": {
    "loaded": 10,
    "enabled": 8,
    "evaluated": 152340,
    "matched": 1523
  },
  "injections": {
    "total": 456,
    "dropped": 1067,
    "active": 5,
    "by_rule": {
      "payment-timeout": {
        "matched": 456,
        "injected": 137,
        "dropped": 319
      }
    },
    "by_action_type": {
      "delay": 137,
      "error": 123,
      "abort": 89,
      "throttle": 107
    }
  },
  "errors": {
    "total": 2,
    "by_component": {
      "runner": 2
    }
  },
  "rates": {
    "match_rate": 0.100,
    "injection_rate": 0.030,
    "drop_rate": 0.700
  }
}
```

### YAML Format
```yaml
scenario:
  name: chaos-test
  config_file: /etc/malice/http-failures.yaml
  version: dev
  started_at: 2025-12-21T20:30:00Z
  uptime_seconds: 630

requests:
  total: 15234
  current: 12
  by_method:
    GET: 10123
    POST: 5111

rules:
  loaded: 10
  enabled: 8
  evaluated: 152340
  matched: 1523

injections:
  total: 456
  dropped: 1067
  active: 5
  by_rule:
    payment-timeout:
      matched: 456
      injected: 137
      dropped: 319
  by_action_type:
    delay: 137
    error: 123
    abort: 89
    throttle: 107

errors:
  total: 2
  by_component:
    runner: 2

rates:
  match_rate: 0.100
  injection_rate: 0.030
  drop_rate: 0.700
```

## Implementation Notes

### Package Structure
```
internal/metrics/
├── metrics.go      # Metric definitions and registration
├── collector.go    # Metric collection and aggregation
└── exporter.go     # Status output formatting
```

### Thread Safety

All metric operations must be thread-safe:
- Use `sync/atomic` for counters
- Use `sync.RWMutex` for gauges
- Lock-free increments where possible

### Performance

Metrics must have minimal overhead:
- No allocations in hot path
- Pre-allocate label combinations
- Batch updates where possible
- Consider sampling for very high-volume metrics

### Reset Behavior

Metrics reset when:
- Malice restarts
- `malice stop --all` is called
- New scenario starts

Metrics persist during:
- `malice stop --id=<id>` (partial stop)
- `malice status` queries

## Future Enhancements

Phase 2 and beyond:
- Prometheus `/metrics` HTTP endpoint
- Histogram metrics for latency distribution
- Summary metrics for percentiles
- Time-series data retention
- Metric persistence between restarts
- Grafana dashboard examples
