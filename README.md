# Malice

A production-grade HTTP failure injection tool for chaos engineering.

Malice allows you to inject controlled failures into HTTP traffic to test system resilience, validate error handling, and improve observability.

## Requirements

- Go 1.22 or higher

## Installation

```bash
make install
```

## Quick Start

### Validate a Configuration

```bash
malice validate -f examples/simple.yaml
```

### Start Injecting Failures

```bash
malice start -f examples/simple.yaml --name my-chaos-test
```

### Check Status

```bash
malice status
```

### Stop Injection

```bash
malice stop --name my-chaos-test
```

## Configuration

Malice uses YAML files to define failure injection rules. See [Configuration Schema](docs/config-schema-v1.md) for complete documentation.

### Minimal Example

```yaml
version: v1

rules:
  - name: slow-api
    matcher:
      paths: ["/api/*"]
    probability: 0.5
    action:
      type: delay
      duration: 2s
```

### Example Configurations

- [simple.yaml](examples/simple.yaml) - Basic failure scenarios
- [http-failures.yaml](examples/http-failures.yaml) - Comprehensive HTTP failures
- [advanced.yaml](examples/advanced.yaml) - Complex matching and conditional failures

### Documentation

- [Configuration Schema v1](docs/config-schema-v1.md) - Complete schema reference
- [Quick Reference](docs/config-quickref.md) - Common patterns and examples

## Commands

```bash
# Inject failures directly via CLI
malice inject process --target myapp --action kill
malice inject network --target eth0 --action latency --latency 200ms
malice inject disk --target /data --action slow --delay 500ms
malice inject resource --target myapp --action cpu --cpu-cores 2

# Scenario management
malice start -f scenario.yaml     # Start scenario from file
malice stop --all                  # Stop all active injections
malice status -o json              # View active injections
malice validate -f scenario.yaml   # Validate configuration
```

## Logging

Malice uses structured JSON logging via [zerolog](https://github.com/rs/zerolog) for debugging, auditing, and replaying failures.

### Configuration

```bash
# Set log level (trace, debug, info, warn, error, fatal)
export MALICE_LOG_LEVEL=debug

# Pretty console output for development
export MALICE_LOG_PRETTY=true

# Production mode (JSON output)
export MALICE_LOG_LEVEL=info
unset MALICE_LOG_PRETTY
```

### Example Output

```json
{
  "timestamp": "2025-12-21T20:30:45.123Z",
  "level": "info",
  "component": "matcher",
  "message": "rule matched",
  "request_id": "req_7k9m3n2p",
  "method": "POST",
  "path": "/api/payments/process",
  "rule_name": "payment-timeout",
  "probability": 0.3,
  "injected": true,
  "action_type": "delay",
  "delay_ms": 5000
}
```

### Query Logs

```bash
# Find all injections for a specific request
cat malice.log | jq 'select(.request_id == "req_7k9m3n2p")'

# Show only errors
cat malice.log | jq 'select(.level == "error")'

# Calculate injection rates
cat malice.log | jq -s 'group_by(.rule_name) | map({rule: .[0].rule_name, injected: map(select(.injected == true)) | length})'
```

### Documentation

- [Logging Strategy](docs/logging-strategy.md) - Complete logging design and conventions
- [Logging Examples](docs/logging-examples.md) - Usage patterns and integration
- [Quick Reference](docs/logging-quickref.md) - Common logging patterns

## Metrics

Malice tracks internal metrics (Prometheus-style counters and gauges) for observability.

**Core metrics:**
- `malice_requests_total` - Total HTTP requests processed
- `malice_injections_total` - Failures injected by rule and action type
- `malice_injections_active` - Currently running injections
- `malice_errors_total` - Internal errors by component

**View metrics:**
```bash
# Table format
malice status

# JSON format
malice status -o json

# YAML format
malice status -o yaml
```

**Documentation:** [Metrics Reference](docs/metrics.md)

## Safety

Malice implements multiple safety guardrails to prevent accidental damage.

**Required for execution:**
```bash
# Must set environment variable
export MALICE_ENABLED=true

# Destructive scenarios require confirmation
malice start -f scenario.yaml --confirm
```

**Safety features:**
- `--dry-run` mode to preview without executing
- Target validation before injection
- Graceful shutdown on Ctrl+C
- Configuration validation before start
- High probability warnings (> 80%)

**Phase 1 limitations:**
- HTTP failures only (no process/network/disk injection)
- Explicit target specification required
- No wildcard matching by default

**Documentation:** [Safety Guardrails](docs/safety-guardrails.md)

## Testing

Malice uses table-driven tests with real configuration files.

**Run tests:**
```bash
# All tests
go test ./...

# With race detector
go test -race ./...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**Test focus:**
- CLI flag parsing (table-driven)
- Configuration loading and validation
- Rule matching logic
- Metric collection

**Documentation:** [Testing Approach](docs/testing-approach.md)

## Development

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Format Code

```bash
make fmt
```

### Clean Build Artifacts

```bash
make clean
```

## Project Structure

```
malice/
├── cmd/
│   └── malice/              # Application entry point
│       └── main.go
├── internal/                # Private application code
│   ├── cli/                 # CLI commands
│   │   └── root.go
│   └── version/             # Version information
│       └── version.go
├── docs/                    # Documentation
│   ├── config-schema-v1.md  # Configuration schema reference
│   └── config-quickref.md   # Quick reference guide
├── examples/                # Example configurations
│   ├── simple.yaml          # Minimal example
│   ├── http-failures.yaml   # Comprehensive HTTP failures
│   └── advanced.yaml        # Advanced patterns
├── .gitignore
├── Makefile
├── README.md
└── go.mod
```

## Architecture

Malice is designed for HTTP failure injection with planned support for:
- **Process failures** - kill, pause, crash processes
- **Network failures** - latency, packet loss, partitions
- **Disk failures** - slow I/O, ENOSPC, corruption
- **Resource exhaustion** - CPU, memory, file descriptors

See internal package structure documentation for implementation details.

## License

Proprietary
