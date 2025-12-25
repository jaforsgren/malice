# Safety Guardrails - Phase 1

## Overview

Malice is a **failure injection tool** that can cause real damage to systems. Phase 1 implements mandatory safety guardrails to prevent accidental harm while maintaining utility for intentional chaos testing.

## Design Principles

1. **Fail safe** - Default to doing nothing destructive
2. **Explicit opt-in** - Require explicit confirmation for dangerous operations
3. **Visible intent** - Make it clear what will happen before it happens
4. **Easy abort** - Simple way to stop everything immediately
5. **No runtime complexity** - Guardrails must be simple checks, not complex logic

## Mandatory Guardrails

### 1. Dry-Run Mode

**Purpose:** Preview what would happen without executing it.

**Implementation:**
- Add `--dry-run` flag to all `inject` commands
- Add `dry_run: true` config option for scenarios
- Print exactly what would be injected without doing it

**How it prevents damage:**
- Users can verify targeting before execution
- Validates config without side effects
- Catches configuration errors safely

**Example:**
```bash
# Shows what would happen
malice inject process --target myapp --action kill --dry-run

# Output:
# DRY RUN - No actions will be executed
# Would match: PID 1234 (myapp)
# Would send: SIGKILL
# Would affect: 1 process
```

**Code check:**
```go
if dryRun {
    logger.Info().
        Str("target", target).
        Str("action", action).
        Msg("dry run - would inject failure")
    return nil
}
```

**Exit code:** 0 if dry-run succeeds, 1 if validation fails

### 2. Explicit Scenario Opt-In

**Purpose:** Prevent accidental execution of powerful scenarios.

**Implementation:**
- Scenarios must be started with explicit `--name` flag
- Require `--confirm` flag for scenarios with destructive actions
- Show summary of what will be enabled before starting

**How it prevents damage:**
- No accidental scenario execution
- Forces user to acknowledge scope
- Provides last chance to review

**Example:**
```bash
# Without confirmation (fails for destructive scenarios)
malice start -f chaos.yaml --name my-test

# Output:
# ERROR: This scenario contains destructive actions:
#   - kill processes (3 rules)
#   - abort connections (2 rules)
# Add --confirm flag to proceed

# With confirmation
malice start -f chaos.yaml --name my-test --confirm

# Output:
# Starting scenario: my-test
# Config: chaos.yaml
# Rules: 10 loaded, 8 enabled
# Destructive actions: YES
# Press Ctrl+C within 5 seconds to abort...
# [5... 4... 3... 2... 1...]
# Scenario started.
```

**Code check:**
```go
if hasDestructiveActions(cfg) && !confirm {
    return fmt.Errorf("scenario contains destructive actions, use --confirm flag")
}
```

### 3. Environment Variable Gate

**Purpose:** Prevent malice from running in production accidentally.

**Implementation:**
- Check for `MALICE_ENABLED=true` environment variable
- Fail fast if not set (except for safe commands)
- Prominently document this requirement

**How it prevents damage:**
- Accidentally running malice in production fails immediately
- CI/CD pipelines must explicitly enable it
- Production environments protected by default

**Safe commands** (work without `MALICE_ENABLED`):
- `malice --help`
- `malice version`
- `malice validate -f config.yaml`

**Unsafe commands** (require `MALICE_ENABLED=true`):
- `malice start`
- `malice inject`
- `malice stop` (only if something is running)

**Example:**
```bash
# Fails without env var
malice start -f config.yaml

# Output:
# ERROR: MALICE_ENABLED environment variable not set
# Malice is disabled for safety. To enable:
#   export MALICE_ENABLED=true
# Do NOT enable in production environments.

# With env var
export MALICE_ENABLED=true
malice start -f config.yaml
# Proceeds normally
```

**Code check:**
```go
func requireEnabled() error {
    if os.Getenv("MALICE_ENABLED") != "true" {
        return fmt.Errorf(
            "MALICE_ENABLED environment variable not set\n" +
            "Malice is disabled for safety. To enable:\n" +
            "  export MALICE_ENABLED=true\n" +
            "Do NOT enable in production environments.",
        )
    }
    return nil
}
```

### 4. Target Validation

**Purpose:** Ensure targets exist and are reachable before injection.

**Implementation:**
- Validate all targets exist before starting scenario
- Fail if any target cannot be found
- Require explicit target specification (no wildcards by default)

**How it prevents damage:**
- No "spray and pray" - must specify exact targets
- Catches typos before damage occurs
- Validates config against reality

**Example:**
```bash
# Invalid target fails fast
malice inject process --target nonexistent-app --action kill

# Output:
# ERROR: Target validation failed
# Process "nonexistent-app" not found
# Available processes:
#   - myapp (PID 1234)
#   - webapp (PID 5678)

# Wildcards require explicit flag
malice inject process --target "my*" --action kill

# Output:
# ERROR: Wildcard targets not allowed without --allow-wildcards
# This would affect: 12 processes
# Use --allow-wildcards to proceed (not recommended)
```

**Code check:**
```go
func validateTarget(target string) error {
    if strings.Contains(target, "*") && !allowWildcards {
        return fmt.Errorf("wildcard targets require --allow-wildcards flag")
    }

    exists, err := targetExists(target)
    if err != nil {
        return fmt.Errorf("failed to validate target: %w", err)
    }
    if !exists {
        return fmt.Errorf("target %q not found", target)
    }

    return nil
}
```

### 5. Limited Scope in Phase 1

**Purpose:** Reduce blast radius by limiting capabilities.

**Implementation:**
- **Phase 1: HTTP failures only**
- No process injection
- No network manipulation
- No disk operations
- No resource exhaustion

**How it prevents damage:**
- HTTP failures are reversible (stop proxy, traffic resumes)
- Cannot kill processes accidentally
- Cannot corrupt filesystems
- Cannot DOS network interfaces

**Future phases** will add destructive capabilities with additional guardrails.

**Example:**
```bash
# Process injection not available in Phase 1
malice inject process --target myapp --action kill

# Output:
# ERROR: Process injection not implemented in Phase 1
# Phase 1 supports HTTP failures only.
# See docs/roadmap.md for upcoming features.
```

### 6. Configuration Validation

**Purpose:** Catch configuration errors before execution.

**Implementation:**
- Mandatory `malice validate` before `start`
- Fail fast on invalid config
- Detailed error messages with line numbers

**How it prevents damage:**
- Prevents running with broken config
- Catches typos in critical fields
- Validates probability bounds (0.0-1.0)
- Ensures action types are valid

**Example:**
```bash
malice validate -f broken.yaml

# Output:
# ERROR: Invalid configuration
# File: broken.yaml
# Line 15: probability must be between 0 and 1 (got 1.5)
# Line 23: unknown action type "explode"
# Found 2 errors.

# Must fix before starting
malice start -f broken.yaml

# Output:
# ERROR: Configuration validation failed
# Run 'malice validate -f broken.yaml' to see errors
```

**Code check:**
```go
func startScenario(file string) error {
    cfg, err := config.Load(file)
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }

    if err := config.Validate(cfg); err != nil {
        return fmt.Errorf("configuration validation failed: %w", err)
    }

    // Proceed with start...
}
```

### 7. Graceful Shutdown

**Purpose:** Always clean up injected failures.

**Implementation:**
- Trap SIGINT/SIGTERM signals
- Clean up all active injections before exit
- Log cleanup actions
- Exit with appropriate code

**How it prevents damage:**
- Ctrl+C doesn't leave failures running
- System termination removes injections
- No orphaned delay/throttle/abort handlers

**Example:**
```bash
malice start -f config.yaml --name test
# Running...
# User presses Ctrl+C

# Output:
# Received SIGINT, shutting down...
# Stopping active injections: 5
#   - delay on req_abc123 (stopping)
#   - throttle on req_def456 (stopping)
#   - delay on req_ghi789 (stopping)
#   - delay on req_jkl012 (stopping)
#   - abort on req_mno345 (stopping)
# All injections stopped.
# Scenario stopped: test
# Uptime: 2m 30s
# Total requests: 150
# Injections: 15
```

**Code check:**
```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    go func() {
        <-sigChan
        logger.Info().Msg("received shutdown signal")
        cancel()
        cleanup()
    }()

    // Run malice...
}
```

### 8. Status Transparency

**Purpose:** Always know what malice is doing.

**Implementation:**
- `malice status` shows all active injections
- Detailed logging of every action
- Metrics track injection counts
- Clear indication when malice is running

**How it prevents damage:**
- Never lose track of running scenarios
- Can audit what happened
- Easy to verify cleanup worked

**Example:**
```bash
malice status

# Output:
# MALICE STATUS
#
# Scenario: chaos-test
# Status: RUNNING
# Uptime: 5m 23s
#
# Active Injections: 3
#   req_abc123  delay      started 2s ago   (payment-timeout)
#   req_def456  throttle   started 5s ago   (slow-download)
#   req_ghi789  delay      started 1s ago   (database-slow)
#
# Total Stats:
#   Requests:    523
#   Matched:     78 (14.9%)
#   Injected:    23 (4.4%)
```

### 9. Probability Bounds Enforcement

**Purpose:** Prevent 100% failure injection by accident.

**Implementation:**
- Warn if any rule has probability > 0.5
- Require `--high-probability` flag for p > 0.8
- Default probability to 0.1 if not specified

**How it prevents damage:**
- Accidental "always fail" rules caught
- Forces conscious decision for high probability
- Defaults encourage gradual chaos increase

**Example:**
```yaml
rules:
  - name: always-fail
    matcher:
      paths: ["/api/*"]
    probability: 1.0  # 100% failure
    action:
      type: error
      status_code: 500
```

```bash
malice validate -f config.yaml

# Output:
# WARNING: High probability detected
# Rule "always-fail" has probability 1.0 (100%)
# This will fail ALL matching requests.
# Use --allow-high-probability flag if this is intentional.

malice start -f config.yaml --allow-high-probability --confirm
# Proceeds with warning acknowledged
```

### 10. Root Check Warning

**Purpose:** Discourage running as root.

**Implementation:**
- Check if running as root/sudo
- Print warning but don't fail
- Log warning prominently

**How it prevents damage:**
- Encourages least privilege
- Makes it clear when running with elevated permissions
- Doesn't block legitimate use cases (some injection needs root)

**Example:**
```bash
sudo malice start -f config.yaml

# Output:
# WARNING: Running as root
# This is not recommended unless required for your injection type.
# Phase 1 (HTTP failures) does not require root.
# Continue? [y/N]
```

**Code check:**
```go
func checkRoot() {
    if os.Geteuid() == 0 {
        logger.Warn().Msg("running as root - not recommended for HTTP injection")
        fmt.Fprintln(os.Stderr, "WARNING: Running as root is not recommended")
    }
}
```

## Guardrail Summary Table

| Guardrail | Trigger | Prevents | Required Flag/Env | Bypassable |
|-----------|---------|----------|-------------------|------------|
| Dry-run | `--dry-run` | All damage | None | N/A |
| Explicit opt-in | Always | Accidental start | `--confirm` | No |
| Environment gate | Always | Prod execution | `MALICE_ENABLED=true` | No |
| Target validation | Always | Wrong targets | None | No |
| Limited scope | Phase 1 | Process/disk/net | None | No (by design) |
| Config validation | Before start | Invalid config | None | No |
| Graceful shutdown | Ctrl+C | Orphaned failures | None | No |
| Status transparency | Always | Lost state | None | N/A |
| Probability bounds | p > 0.8 | 100% failure | `--allow-high-probability` | Yes |
| Root check | `euid == 0` | Unnecessary privileges | None | Yes (warning only) |

## Implementation Checklist

Phase 1 must include:

- [ ] `--dry-run` flag on all inject commands
- [ ] `--confirm` flag for destructive scenarios
- [ ] `MALICE_ENABLED` environment check
- [ ] Target existence validation
- [ ] HTTP-only limitation (no process/network/disk)
- [ ] Config validation before execution
- [ ] SIGINT/SIGTERM graceful shutdown
- [ ] `malice status` showing active injections
- [ ] High probability warnings (p > 0.8)
- [ ] Root user warning

## Testing Guardrails

Each guardrail must have tests:

```go
func TestDryRunMode(t *testing.T) {
    // Test that dry-run doesn't execute
}

func TestEnvironmentGate(t *testing.T) {
    // Test fails without MALICE_ENABLED
}

func TestTargetValidation(t *testing.T) {
    // Test fails on nonexistent target
}

func TestGracefulShutdown(t *testing.T) {
    // Test cleanup on SIGINT
}
```

## Documentation Requirements

Every guardrail must be documented:
- In user-facing help text
- In README.md
- In error messages
- In example configurations

## Future Enhancements

Phase 2 may add:
- Time-based limits (auto-stop after duration)
- Impact scoring (estimate blast radius)
- Allowlist/blocklist for targets
- Rollback capabilities
- Dry-run replay from logs
- Circuit breaker (auto-stop if error rate exceeds threshold)

## Philosophy

**Malice is a weapon.** Guardrails ensure:
1. Users know when they're holding it
2. Safety is off only when intended
3. Damage is limited to the target
4. Everything can be undone

These guardrails add **zero runtime complexity**—they're all simple checks at startup or pre-execution. They add safety without sacrificing performance.
