# Malice

HTTP failure injection proxy. Breaks your traffic in controlled ways.

## What This Is

A reverse proxy that intercepts HTTP requests and injects failures based on rules you define. It sits between your client and server, matches requests against patterns, and randomly applies configured failures with specified probabilities.

Used to test if your application handles errors correctly.

## WARNING

**Read this before running malice.**

This tool deliberately breaks HTTP traffic. It will:

- Drop connections
- Return error responses
- Add latency to requests
- Corrupt response bodies
- Throttle bandwidth

Running malice means you are intentionally degrading service quality. This is the point.

**Do not:**

- Run against production systems without explicit approval and a rollback plan
- Use against third-party APIs or services you don't control
- Deploy without understanding the blast radius
- Enable without monitoring and alerting in place

## Installation

Requires Go 1.22+.

```bash
git clone <repository>
cd malice
make build
```

Binary outputs to `./malice`.

## Usage

Create a YAML configuration file defining failure rules:

```yaml
version: v1

rules:
  - name: api-timeout
    matcher:
      paths: ["/api/*"]
    probability: 0.1 # 10% of matching requests
    action:
      type: error
      status_code: 503
```

Start the proxy:

```bash
./malice start \
  --file config.yaml \
  --target http://localhost:3000 \
  --listen :8080
```

Traffic sent to `:8080` proxies to `localhost:3000` with failures injected per your rules.

Stop with Ctrl+C.

## Configuration

Rules match on:

- HTTP methods (GET, POST, etc.)
- Path patterns with wildcards (`/api/*`, `*.json`)
- Headers
- Query parameters

Actions available:

- `delay` - Add latency
- `error` - Return HTTP error status
- `abort` - Close connection without response
- `throttle` - Limit bandwidth
- `timeout` - Hold connection then close
- `random` - Pick random action from choices

Probability is `0.0` to `1.0`. `1.0` means always inject, `0.1` means 10% of matching requests.

First matching rule wins. Rules are evaluated in order.

See `examples/http-failures.yaml` for comprehensive examples.

## Commands

```bash
./malice validate -f config.yaml           # Validate config
./malice start -f config.yaml -t URL       # Start proxy
./malice status                            # Show metrics
./malice status -o json                    # Metrics as JSON
```

## Metrics

The proxy tracks:

- Total requests processed
- Rules matched and injections performed
- Active injections
- Drop rate (probability rejected)

View with `./malice status` or `./malice status -o json`.

## Logging

Structured JSON logs via zerolog.

```bash
export MALICE_LOG_LEVEL=debug  # trace, debug, info, warn, error
export MALICE_LOG_PRETTY=true  # Human-readable output
```

Logs include request IDs for tracing requests through the system.

## Testing

```bash
go test ./...              # Run all tests
go test -race ./...        # Race detector
make test                  # Via Makefile
```

267 tests covering config, matcher, metrics, runner, and proxy packages.

## Project Structure

```
internal/
├── cli/       # Cobra commands
├── config/    # YAML loading and validation
├── matcher/   # Request matching with probability
├── metrics/   # Prometheus-style counters/gauges
├── runner/    # Failure action executors
├── proxy/     # HTTP reverse proxy
├── log/       # Structured logging
└── version/   # Version info
```

## Safety

This tool has no safety guardrails beyond configuration validation. It does what you tell it to do.

Validate your config before starting:

```bash
./malice validate -f config.yaml
```

Start with low probability (< 0.1) and increase gradually.

Monitor your metrics while running. If your error rate spikes beyond expectations, stop immediately.
