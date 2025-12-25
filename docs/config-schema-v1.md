# Malice Configuration Schema v1

## Overview

Malice uses YAML files to define HTTP failure injection rules. Each configuration file specifies what traffic to match and what failures to inject.

## Top-Level Structure

```yaml
version: v1

defaults:
  enabled: bool
  probability: float

rules:
  - name: string
    enabled: bool
    matcher: {...}
    probability: float
    action: {...}
```

## Fields

### `version` (required)

API version of the configuration format.

- **Type:** `string`
- **Values:** `v1`
- **Example:** `version: v1`

### `defaults` (optional)

Global defaults applied to all rules unless overridden.

#### `defaults.enabled`
- **Type:** `bool`
- **Default:** `true`
- **Description:** Whether rules are enabled by default

#### `defaults.probability`
- **Type:** `float` (0.0 to 1.0)
- **Default:** `1.0`
- **Description:** Default injection probability (1.0 = 100%, 0.5 = 50%)

### `rules` (required)

List of injection rules. Rules are evaluated in order; first match wins.

## Rule Structure

### `name` (required)
- **Type:** `string`
- **Description:** Unique identifier for this rule
- **Example:** `database-timeout`

### `enabled` (optional)
- **Type:** `bool`
- **Default:** Inherits from `defaults.enabled` or `true`
- **Description:** Whether this rule is active

### `probability` (optional)
- **Type:** `float` (0.0 to 1.0)
- **Default:** Inherits from `defaults.probability` or `1.0`
- **Description:** Chance of injection when matcher succeeds

### `matcher` (required)

Conditions that must be met for rule to apply.

#### `matcher.methods` (optional)
- **Type:** `[]string`
- **Values:** `GET`, `POST`, `PUT`, `DELETE`, `PATCH`, `HEAD`, `OPTIONS`
- **Description:** HTTP methods to match
- **Example:** `methods: [POST, PUT]`

#### `matcher.paths` (optional)
- **Type:** `[]string`
- **Description:** URL path patterns (supports `*` wildcard)
- **Example:**
  ```yaml
  paths:
    - "/api/users/*"
    - "/health"
  ```

#### `matcher.headers` (optional)
- **Type:** `map[string]string`
- **Description:** Request headers that must match (supports `*` wildcard in values)
- **Example:**
  ```yaml
  headers:
    Content-Type: "application/json"
    Authorization: "Bearer *"
  ```

#### `matcher.query_params` (optional)
- **Type:** `map[string]string`
- **Description:** Query parameters that must match (supports `*` wildcard in values)
- **Example:**
  ```yaml
  query_params:
    api_key: "test-*"
    version: "2"
  ```

#### `matcher.body` (optional)
- **Type:** `object`
- **Description:** Match against request body content

##### `matcher.body.json_path`
- **Type:** `string`
- **Description:** JSONPath expression to extract value

##### `matcher.body.operator`
- **Type:** `string`
- **Values:** `==`, `!=`, `>`, `<`, `>=`, `<=`, `contains`

##### `matcher.body.value`
- **Type:** `string | number | bool`
- **Description:** Value to compare against

**Example:**
```yaml
body:
  json_path: "$.amount"
  operator: ">"
  value: 1000
```

### `action` (required)

Failure to inject when rule matches.

## Action Types

### `delay`

Add latency before responding.

```yaml
action:
  type: delay
  duration: 5s
```

**Or with random delay:**
```yaml
action:
  type: delay
  duration_min: 100ms
  duration_max: 500ms
```

#### Fields:
- `duration`: Fixed delay (e.g., `5s`, `500ms`)
- `duration_min`: Minimum random delay
- `duration_max`: Maximum random delay

### `error`

Return HTTP error response.

```yaml
action:
  type: error
  status_code: 503
  body: '{"error": "service unavailable"}'
  headers:
    Content-Type: "application/json"
    Retry-After: "30"
```

#### Fields:
- `status_code` (required): HTTP status code (400-599)
- `body` (optional): Response body string
- `headers` (optional): Response headers map

### `abort`

Close connection abruptly.

```yaml
action:
  type: abort
  timing: mid_body
```

#### Fields:
- `timing` (optional): When to abort
  - `before_response`: Before sending any response
  - `after_headers`: After sending headers
  - `mid_body`: While streaming body (default)

### `throttle`

Limit bandwidth for response.

```yaml
action:
  type: throttle
  bytes_per_second: 1024
```

#### Fields:
- `bytes_per_second` (required): Bandwidth limit in bytes/sec

### `corrupt`

Return malformed response.

```yaml
action:
  type: corrupt
  strategy: invalid_json
```

#### Fields:
- `strategy` (required): Corruption method
  - `truncate`: Cut response mid-stream
  - `invalid_json`: Break JSON syntax
  - `random_bytes`: Inject random data

### `timeout`

Hold connection open without responding.

```yaml
action:
  type: timeout
  duration: 30s
```

#### Fields:
- `duration` (required): How long to hold connection before closing

### `random`

Randomly select from multiple actions.

```yaml
action:
  type: random
  choices:
    - type: error
      status_code: 500
    - type: delay
      duration: 3s
    - type: abort
```

#### Fields:
- `choices` (required): List of action objects (any valid action type)

## Duration Format

Durations use Go's duration syntax:
- `500ms` - 500 milliseconds
- `5s` - 5 seconds
- `1m` - 1 minute
- `1h30m` - 1 hour 30 minutes

## Pattern Matching

Patterns support `*` wildcard:
- `/api/*` - matches `/api/users`, `/api/orders`, etc.
- `/api/*/details` - matches `/api/users/details`, `/api/orders/details`
- `Bearer *` - matches any Bearer token

## Rule Evaluation

1. Rules are evaluated in the order defined
2. First rule where matcher succeeds is used
3. Probability determines if action executes
4. If probability check fails, request proceeds normally
5. Only one rule can match per request

## Examples

### Minimal Configuration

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

### Production Chaos Testing

```yaml
version: v1

defaults:
  enabled: true
  probability: 0.1

rules:
  - name: payment-failures
    matcher:
      methods: [POST]
      paths: ["/api/payments/*"]
    action:
      type: error
      status_code: 503

  - name: slow-database
    matcher:
      paths: ["/api/users/*", "/api/orders/*"]
    action:
      type: delay
      duration_min: 1s
      duration_max: 5s
```

## Validation

Use `malice validate -f config.yaml` to check configuration syntax and structure before deployment.
