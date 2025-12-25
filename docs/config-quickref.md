# Configuration Quick Reference

## Minimal Config

```yaml
version: v1
rules:
  - name: rule-name
    matcher:
      paths: ["/api/*"]
    probability: 0.5
    action:
      type: delay
      duration: 2s
```

## Matchers

| Field | Type | Example |
|-------|------|---------|
| `methods` | `[]string` | `[POST, PUT]` |
| `paths` | `[]string` | `["/api/*", "/users"]` |
| `headers` | `map` | `Content-Type: "application/json"` |
| `query_params` | `map` | `api_key: "test-*"` |
| `body.json_path` | `string` | `"$.amount"` |
| `body.operator` | `string` | `>`, `<`, `==`, `!=`, `>=`, `<=`, `contains` |
| `body.value` | `any` | `1000`, `"test"`, `true` |

## Actions

### Delay
```yaml
action:
  type: delay
  duration: 5s
  # OR
  duration_min: 100ms
  duration_max: 500ms
```

### Error
```yaml
action:
  type: error
  status_code: 503
  body: '{"error": "msg"}'
  headers:
    Retry-After: "30"
```

### Abort
```yaml
action:
  type: abort
  timing: mid_body  # before_response | after_headers | mid_body
```

### Throttle
```yaml
action:
  type: throttle
  bytes_per_second: 1024
```

### Corrupt
```yaml
action:
  type: corrupt
  strategy: invalid_json  # truncate | invalid_json | random_bytes
```

### Timeout
```yaml
action:
  type: timeout
  duration: 30s
```

### Random
```yaml
action:
  type: random
  choices:
    - type: error
      status_code: 500
    - type: delay
      duration: 3s
```

## Common Patterns

### API Latency
```yaml
- name: slow-api
  matcher:
    paths: ["/api/*"]
  probability: 0.3
  action:
    type: delay
    duration_min: 100ms
    duration_max: 2s
```

### Service Unavailable
```yaml
- name: service-down
  matcher:
    methods: [POST]
    paths: ["/api/orders"]
  probability: 0.1
  action:
    type: error
    status_code: 503
```

### Rate Limiting
```yaml
- name: rate-limit
  matcher:
    query_params:
      api_key: "test-*"
  probability: 0.2
  action:
    type: error
    status_code: 429
    headers:
      Retry-After: "60"
```

### Connection Issues
```yaml
- name: connection-reset
  matcher:
    paths: ["/api/stream/*"]
  probability: 0.05
  action:
    type: abort
    timing: mid_body
```

### Database Timeout
```yaml
- name: db-timeout
  matcher:
    paths: ["/api/users/*"]
  probability: 0.1
  action:
    type: delay
    duration: 30s
```

### Conditional Failure
```yaml
- name: large-transaction-fail
  matcher:
    paths: ["/api/transactions"]
    body:
      json_path: "$.amount"
      operator: ">"
      value: 10000
  probability: 0.8
  action:
    type: error
    status_code: 422
```

## Probability Values

- `1.0` = 100% (always inject)
- `0.5` = 50% (half of requests)
- `0.1` = 10% (one in ten)
- `0.01` = 1% (one in hundred)

## Duration Syntax

- `ms` = milliseconds (`500ms`)
- `s` = seconds (`5s`)
- `m` = minutes (`2m`)
- `h` = hours (`1h`)

Combine: `1h30m`, `2m30s`

## Wildcards

- `*` matches anything
- `/api/*` matches `/api/users`, `/api/orders`
- `Bearer *` matches any Bearer token
- `test-*` matches `test-123`, `test-abc`

## CLI Usage

```bash
# Validate configuration
malice validate -f config.yaml

# Start scenario
malice start -f config.yaml --name chaos-test

# Check status
malice status

# Stop scenario
malice stop --name chaos-test
```
