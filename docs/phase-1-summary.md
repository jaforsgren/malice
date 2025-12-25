# Phase 1 Summary

## Overview

This document summarizes the complete design for malice Phase 1, including metrics, testing strategy, and safety guardrails.

## What Phase 1 Includes

### 1. Core Functionality
- **HTTP failure injection only**
- Configuration-driven rule matching
- Probabilistic failure injection
- Multiple action types (delay, error, abort, throttle, corrupt, timeout, random)

### 2. CLI Interface
- `malice start` - Start scenario from YAML config
- `malice stop` - Stop running scenarios
- `malice status` - View active injections and metrics
- `malice validate` - Validate config files
- `malice inject` - Direct CLI injection (HTTP only in Phase 1)
- `malice version` - Version information

### 3. Configuration
- YAML-based scenario definitions
- Rule matching (methods, paths, headers, query params, body)
- Action specifications with type-specific parameters
- Probability-based activation
- Global defaults

### 4. Logging
- Structured JSON logging via zerolog
- Request-scoped tracing with request IDs
- Component-based logging
- Environment-based configuration
- Replay support from logs

### 5. Metrics
- In-memory Prometheus-style counters and gauges
- Request processing metrics
- Rule matching metrics
- Injection metrics by rule and action type
- Error tracking
- Available via `malice status` command

### 6. Safety Guardrails
- **Mandatory:** `MALICE_ENABLED=true` environment variable
- **Mandatory:** Config validation before execution
- Dry-run mode for all commands
- Explicit confirmation for destructive scenarios
- Target validation
- Graceful shutdown on signals
- High probability warnings
- HTTP-only limitation

### 7. Testing
- Table-driven tests for CLI parsing
- Real YAML files for config testing
- Validation logic tests
- No mocks (no external dependencies yet)
- Coverage targeting 85%+

## What Phase 1 Does NOT Include

### Out of Scope
- ❌ Process injection (kill, pause, crash)
- ❌ Network manipulation (tc, iptables)
- ❌ Disk I/O failures
- ❌ Resource exhaustion (CPU, memory)
- ❌ Prometheus `/metrics` endpoint
- ❌ TUI/interactive mode
- ❌ Persistent metrics storage
- ❌ Distributed scenario coordination
- ❌ Container/Kubernetes integration

These are planned for future phases.

## Metrics Reference

### Core Counters
| Metric | Type | Description |
|--------|------|-------------|
| `malice_requests_total` | Counter | Total HTTP requests |
| `malice_rules_evaluated_total` | Counter | Total rule evaluations |
| `malice_rules_matched_total` | Counter | Rules that matched |
| `malice_injections_total` | Counter | Failures injected |
| `malice_injections_dropped_total` | Counter | Matches where probability failed |
| `malice_errors_total` | Counter | Internal errors |

### Core Gauges
| Metric | Type | Description |
|--------|------|-------------|
| `malice_requests_current` | Gauge | Currently processing requests |
| `malice_injections_active` | Gauge | Active injections |
| `malice_rules_loaded` | Gauge | Rules loaded from config |
| `malice_rules_enabled` | Gauge | Enabled rules |
| `malice_scenario_info` | Gauge | Scenario metadata |

### Action-Specific Metrics
- `malice_delay_duration_seconds_total` - Total delay time
- `malice_errors_injected_total` - Error responses by status code
- `malice_connections_aborted_total` - Aborted connections by timing
- `malice_bytes_throttled_total` - Bytes under throttle

See [docs/metrics.md](metrics.md) for complete reference.

## Safety Guardrail Summary

| Guardrail | Mandatory | Purpose |
|-----------|-----------|---------|
| `MALICE_ENABLED=true` | Yes | Prevent accidental prod execution |
| `--confirm` flag | Yes* | Acknowledge destructive scenarios |
| Config validation | Yes | Fail fast on invalid config |
| Target validation | Yes | Ensure targets exist |
| `--dry-run` mode | Optional | Preview without executing |
| Graceful shutdown | Always | Clean up on Ctrl+C |
| HTTP-only limit | Phase 1 | Reduce blast radius |
| High probability warning | p > 0.8 | Prevent accidental 100% failure |
| Root warning | Advisory | Discourage unnecessary privileges |

\* Required only for scenarios with destructive actions

See [docs/safety-guardrails.md](safety-guardrails.md) for implementation details.

## Testing Coverage Targets

| Component | Target | Focus |
|-----------|--------|-------|
| CLI parsing | 80%+ | Flag validation, command routing |
| Config loading | 90%+ | YAML parsing, structure validation |
| Config validation | 95%+ | Business logic rules |
| Matcher logic | 85%+ | Pattern matching, probability |
| Metrics | 80%+ | Counter/gauge operations |

See [docs/testing-approach.md](testing-approach.md) for detailed strategy.

## Logging Conventions

### Log Levels
- `trace` - Matcher evaluation details (dev only)
- `debug` - Config parsing, rule details (dev/troubleshooting)
- `info` - Rule hits, injections, lifecycle (production default)
- `warn` - Deprecated config, misconfigurations
- `error` - Validation failures, execution errors
- `fatal` - Startup failures

### Required Fields
Every log entry includes:
- `timestamp` - ISO8601 with nanoseconds
- `level` - Log level
- `component` - Package identifier
- `message` - Brief, lowercase, action-oriented

Request-scoped logs add:
- `request_id` - Unique request identifier
- `method` - HTTP method
- `path` - Request path
- `remote_addr` - Client IP

See [docs/logging-strategy.md](logging-strategy.md) for complete conventions.

## File Structure

```
malice/
├── cmd/
│   └── malice/
│       └── main.go
├── internal/
│   ├── cli/           # Cobra command definitions
│   ├── config/        # YAML loading and validation
│   ├── log/           # Structured logging
│   ├── matcher/       # Rule matching logic
│   ├── runner/        # Failure execution
│   ├── metrics/       # Metric collection
│   ├── target/        # Target identification
│   └── version/       # Version information
├── docs/
│   ├── config-schema-v1.md
│   ├── config-quickref.md
│   ├── logging-strategy.md
│   ├── logging-examples.md
│   ├── logging-quickref.md
│   ├── metrics.md
│   ├── safety-guardrails.md
│   ├── testing-approach.md
│   └── phase-1-summary.md (this file)
├── examples/
│   ├── simple.yaml
│   ├── http-failures.yaml
│   ├── advanced.yaml
│   └── sample-logs.jsonl
├── go.mod
├── Makefile
└── README.md
```

## Implementation Order

Recommended order for Phase 1 implementation:

1. **Foundation** (complete)
   - [x] Project structure
   - [x] CLI command tree
   - [x] Version command
   - [x] Logging infrastructure
   - [x] Documentation

2. **Configuration** (next)
   - [ ] Config struct definitions
   - [ ] YAML loader
   - [ ] Validation logic
   - [ ] Tests for config

3. **Matcher** (after config)
   - [ ] Request struct
   - [ ] Pattern matching (paths, headers, methods)
   - [ ] Probability evaluation
   - [ ] Tests for matcher

4. **Metrics** (parallel with matcher)
   - [ ] Metric definitions
   - [ ] Counter/gauge implementations
   - [ ] Status output formatter
   - [ ] Tests for metrics

5. **Runner** (after matcher + metrics)
   - [ ] Action execution (delay, error, etc.)
   - [ ] Graceful shutdown
   - [ ] Cleanup logic
   - [ ] Tests for runner

6. **HTTP Proxy** (after runner)
   - [ ] HTTP proxy/interceptor
   - [ ] Request ID generation
   - [ ] Integration with matcher + runner
   - [ ] Integration tests

7. **CLI Integration** (final)
   - [ ] Wire up start command
   - [ ] Wire up stop command
   - [ ] Wire up status command
   - [ ] Wire up validate command
   - [ ] End-to-end tests

8. **Safety** (throughout)
   - [ ] MALICE_ENABLED check
   - [ ] Dry-run implementation
   - [ ] Target validation
   - [ ] Confirmation prompts
   - [ ] Tests for guardrails

## Success Criteria

Phase 1 is complete when:

- [ ] All CLI commands work as specified
- [ ] Configuration loading and validation works
- [ ] HTTP proxy intercepts and matches requests
- [ ] All action types execute correctly
- [ ] Metrics are collected and displayed via `status`
- [ ] Logging produces structured JSON
- [ ] All safety guardrails are implemented
- [ ] Test coverage exceeds targets
- [ ] Documentation is complete and accurate
- [ ] Examples run successfully

## Example Usage

```bash
# Set up environment
export MALICE_ENABLED=true
export MALICE_LOG_LEVEL=info

# Validate configuration
malice validate -f examples/simple.yaml

# Dry-run to preview
malice start -f examples/simple.yaml --name test --dry-run

# Start scenario
malice start -f examples/simple.yaml --name test --confirm

# Check status
malice status

# View detailed metrics
malice status -o json | jq .

# Stop scenario
malice stop --name test

# Or stop everything
malice stop --all
```

## Key Takeaways

### Metrics
- Prometheus-style counters and gauges
- In-memory only for Phase 1
- Available via `malice status` command
- Track requests, matches, injections, errors
- Future: `/metrics` HTTP endpoint

### Testing
- Table-driven tests with real YAML files
- No mocks (no external dependencies yet)
- Focus on CLI, config, validation, matcher
- Don't test actual HTTP injection yet (integration tests later)
- Coverage targets: 80-95% depending on component

### Safety
- 10 guardrails prevent accidental damage
- Mandatory: `MALICE_ENABLED=true`, config validation
- Optional: `--dry-run`, `--confirm`, target validation
- HTTP-only in Phase 1 (lowest risk)
- Graceful shutdown always cleans up
- All guardrails are simple checks (no runtime complexity)

## Next Steps

After Phase 1:
1. **Phase 2:** Process injection (kill, pause)
2. **Phase 3:** Network injection (latency, loss, partition)
3. **Phase 4:** Disk injection (slow, fill, corrupt)
4. **Phase 5:** Resource exhaustion (CPU, memory, FD)
5. **Future:** Kubernetes integration, distributed scenarios, TUI

Each phase adds:
- New injection capabilities
- Additional safety guardrails
- More comprehensive testing
- Enhanced documentation
