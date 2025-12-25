# Testing Approach - Setup Phase

## Overview

This document defines the testing strategy for malice's setup phase, focusing on CLI parsing, configuration loading, and validation. The goal is high confidence in the foundation without premature complexity.

## Guiding Principles

1. **Table-driven tests** - Test many cases with minimal code
2. **Real files** - Use actual YAML files, not mocks
3. **No mocks** - Unless testing external dependencies (which we don't have yet)
4. **Fast tests** - All setup tests should complete in milliseconds
5. **Isolated tests** - No test state pollution
6. **Clear failures** - Test names explain what broke

## What to Test

### 1. CLI Flag Parsing

Test all commands and their flags.

**Location:** `internal/cli/root_test.go`

#### Test Cases

##### Root Command
```go
func TestRootCommand(t *testing.T) {
    tests := []struct {
        name     string
        args     []string
        wantErr  bool
        errMsg   string
    }{
        {
            name:    "no args shows help",
            args:    []string{},
            wantErr: false,
        },
        {
            name:    "help flag",
            args:    []string{"--help"},
            wantErr: false,
        },
        {
            name:    "invalid command",
            args:    []string{"invalid"},
            wantErr: true,
            errMsg:  "unknown command",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

##### Start Command
- Valid file path
- Missing required --file flag
- Invalid file path
- Valid flags combination
- Background mode flag
- Custom scenario name

##### Stop Command
- Stop by ID
- Stop by name
- Stop all
- No flags provided (error)
- Conflicting flags (--id and --all)

##### Status Command
- Default output (table)
- JSON output
- YAML output
- Invalid output format
- Watch mode flag

##### Validate Command
- Valid file
- Missing required --file flag
- Strict mode flag
- Invalid file path

##### Inject Commands
- Each inject subcommand (process, network, disk, resource)
- Required vs optional flags
- Flag type validation (duration, int, string)
- Dry-run flag on all inject commands

#### What NOT to Test
- Cobra's internal flag parsing logic
- Help text formatting
- Shell completion generation

### 2. Configuration Loading

Test YAML parsing and structure validation.

**Location:** `internal/config/loader_test.go`

#### Test Cases

Use real YAML files in `testdata/` directory:

```
internal/config/testdata/
├── valid/
│   ├── minimal.yaml           # Smallest valid config
│   ├── full.yaml              # All features
│   ├── defaults.yaml          # Using defaults
│   └── multiple-rules.yaml    # Many rules
├── invalid/
│   ├── empty.yaml             # Empty file
│   ├── wrong-version.yaml     # version: v2
│   ├── missing-version.yaml   # No version field
│   ├── invalid-yaml.yaml      # Syntax errors
│   ├── missing-rules.yaml     # No rules array
│   └── bad-types.yaml         # Wrong field types
└── edge-cases/
    ├── disabled-rules.yaml    # All rules disabled
    ├── zero-probability.yaml  # probability: 0.0
    └── unicode.yaml           # Unicode in strings
```

##### Table-Driven Tests
```go
func TestLoadConfig(t *testing.T) {
    tests := []struct {
        name      string
        file      string
        wantErr   bool
        errMsg    string
        validate  func(*testing.T, *Config)
    }{
        {
            name:    "minimal valid config",
            file:    "testdata/valid/minimal.yaml",
            wantErr: false,
            validate: func(t *testing.T, cfg *Config) {
                if cfg.Version != "v1" {
                    t.Errorf("version = %q, want v1", cfg.Version)
                }
                if len(cfg.Rules) == 0 {
                    t.Error("expected at least one rule")
                }
            },
        },
        {
            name:    "file not found",
            file:    "testdata/nonexistent.yaml",
            wantErr: true,
            errMsg:  "no such file",
        },
        {
            name:    "invalid yaml syntax",
            file:    "testdata/invalid/invalid-yaml.yaml",
            wantErr: true,
            errMsg:  "yaml",
        },
        {
            name:    "wrong version",
            file:    "testdata/invalid/wrong-version.yaml",
            wantErr: true,
            errMsg:  "unsupported version",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            cfg, err := Load(tt.file)

            if tt.wantErr {
                if err == nil {
                    t.Fatal("expected error, got nil")
                }
                if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
                    t.Errorf("error = %q, want substring %q", err.Error(), tt.errMsg)
                }
                return
            }

            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }

            if tt.validate != nil {
                tt.validate(t, cfg)
            }
        })
    }
}
```

#### What NOT to Test
- YAML library internals
- File system behavior
- OS-specific path handling (use filepath.Join)

### 3. Configuration Validation

Test business logic validation rules.

**Location:** `internal/config/validator_test.go`

#### Test Cases

##### Version Validation
- Valid version (v1)
- Invalid version (v2, v0)
- Missing version

##### Rule Validation
- Valid rule with all fields
- Missing required fields (name, matcher, action)
- Invalid probability (< 0, > 1)
- Empty rule name
- Duplicate rule names

##### Matcher Validation
- Valid HTTP methods
- Invalid HTTP methods
- Empty matcher (should error)
- Valid path patterns
- Invalid path patterns
- Header matching edge cases
- Query param matching
- Body matching with JSONPath

##### Action Validation
- Each action type (delay, error, abort, etc.)
- Required fields per action type
- Invalid duration format
- Invalid status codes (< 100, > 599)
- Conflicting fields (duration + duration_min/max)

##### Table-Driven Example
```go
func TestValidateRule(t *testing.T) {
    tests := []struct {
        name    string
        rule    Rule
        wantErr bool
        errMsg  string
    }{
        {
            name: "valid rule",
            rule: Rule{
                Name:        "test-rule",
                Enabled:     true,
                Probability: 0.5,
                Matcher: Matcher{
                    Paths: []string{"/api/*"},
                },
                Action: Action{
                    Type:     "delay",
                    Duration: "5s",
                },
            },
            wantErr: false,
        },
        {
            name: "missing rule name",
            rule: Rule{
                Matcher: Matcher{Paths: []string{"/api"}},
                Action:  Action{Type: "delay"},
            },
            wantErr: true,
            errMsg:  "rule name required",
        },
        {
            name: "invalid probability negative",
            rule: Rule{
                Name:        "test",
                Probability: -0.1,
                Matcher:     Matcher{Paths: []string{"/api"}},
                Action:      Action{Type: "delay"},
            },
            wantErr: true,
            errMsg:  "probability must be between 0 and 1",
        },
        {
            name: "invalid probability over 1",
            rule: Rule{
                Name:        "test",
                Probability: 1.5,
                Matcher:     Matcher{Paths: []string{"/api"}},
                Action:      Action{Type: "delay"},
            },
            wantErr: true,
            errMsg:  "probability must be between 0 and 1",
        },
        {
            name: "empty matcher",
            rule: Rule{
                Name:    "test",
                Matcher: Matcher{},
                Action:  Action{Type: "delay"},
            },
            wantErr: true,
            errMsg:  "matcher cannot be empty",
        },
        {
            name: "invalid action type",
            rule: Rule{
                Name:    "test",
                Matcher: Matcher{Paths: []string{"/api"}},
                Action:  Action{Type: "invalid"},
            },
            wantErr: true,
            errMsg:  "unknown action type",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateRule(&tt.rule)

            if tt.wantErr {
                if err == nil {
                    t.Fatal("expected error, got nil")
                }
                if !strings.Contains(err.Error(), tt.errMsg) {
                    t.Errorf("error = %q, want substring %q", err.Error(), tt.errMsg)
                }
                return
            }

            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
        })
    }
}
```

#### What NOT to Test
- Regular expression engine
- JSON path library internals
- Duration parsing (that's in the stdlib)

### 4. Version Command

Simple test to verify version output.

**Location:** `internal/version/version_test.go`

```go
func TestGet(t *testing.T) {
    // Save and restore
    oldVersion := Version
    defer func() { Version = oldVersion }()

    Version = "1.2.3"

    got := Get()
    want := "1.2.3"

    if got != want {
        t.Errorf("Get() = %q, want %q", got, want)
    }
}

func TestGetFull(t *testing.T) {
    // Save and restore
    oldVersion := Version
    oldCommit := GitCommit
    oldDate := BuildDate
    defer func() {
        Version = oldVersion
        GitCommit = oldCommit
        BuildDate = oldDate
    }()

    Version = "1.2.3"
    GitCommit = "abc123"
    BuildDate = "2025-12-21"

    got := GetFull()
    want := "1.2.3 (abc123) built on 2025-12-21"

    if got != want {
        t.Errorf("GetFull() = %q, want %q", got, want)
    }
}
```

### 5. Matcher Logic (when implemented)

**Location:** `internal/matcher/matcher_test.go`

Test matching rules against requests without actual HTTP.

```go
type TestRequest struct {
    Method      string
    Path        string
    Headers     map[string]string
    QueryParams map[string]string
}

func TestMatchPath(t *testing.T) {
    tests := []struct {
        name      string
        pattern   string
        path      string
        wantMatch bool
    }{
        {
            name:      "exact match",
            pattern:   "/api/users",
            path:      "/api/users",
            wantMatch: true,
        },
        {
            name:      "wildcard match",
            pattern:   "/api/*",
            path:      "/api/users",
            wantMatch: true,
        },
        {
            name:      "wildcard no match",
            pattern:   "/api/*",
            path:      "/public/data",
            wantMatch: false,
        },
        {
            name:      "deep wildcard",
            pattern:   "/api/*/details",
            path:      "/api/users/details",
            wantMatch: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := matchPath(tt.pattern, tt.path)
            if got != tt.wantMatch {
                t.Errorf("matchPath(%q, %q) = %v, want %v",
                    tt.pattern, tt.path, got, tt.wantMatch)
            }
        })
    }
}
```

## What NOT to Test at This Stage

### 1. Actual Failure Injection
- Don't test HTTP interception
- Don't test network manipulation
- Don't test process signals
- Don't test disk I/O changes

**Why:** These require integration tests with real systems or complex mocking. Test these in Phase 2 with proper integration test suites.

### 2. Concurrency/Race Conditions
- Don't test metrics under concurrent load
- Don't test parallel request handling

**Why:** No concurrent code exists yet. Add race tests when implementing concurrent request processing.

### 3. Performance/Benchmarks
- Don't benchmark config loading
- Don't benchmark rule matching

**Why:** Premature optimization. Benchmark after identifying bottlenecks.

### 4. External Integrations
- No Prometheus scraping tests
- No log aggregation tests
- No systemd integration tests

**Why:** These are deployment concerns, not library concerns.

### 5. UI/TUI Rendering
- Don't test table formatting pixel-perfect
- Don't test ANSI color codes

**Why:** Brittle tests for presentation layer. Manual verification is sufficient.

### 6. Error Message Exact Wording
- Test error presence, not exact wording
- Use `strings.Contains()` not `==` for error messages

**Why:** Error messages change. Test behavior, not presentation.

## Test Structure

```
malice/
├── internal/
│   ├── cli/
│   │   ├── root.go
│   │   └── root_test.go
│   ├── config/
│   │   ├── loader.go
│   │   ├── loader_test.go
│   │   ├── validator.go
│   │   ├── validator_test.go
│   │   └── testdata/
│   │       ├── valid/
│   │       ├── invalid/
│   │       └── edge-cases/
│   ├── matcher/
│   │   ├── matcher.go
│   │   └── matcher_test.go
│   └── version/
│       ├── version.go
│       └── version_test.go
└── examples/  # Also used as testdata
    ├── simple.yaml
    ├── http-failures.yaml
    └── advanced.yaml
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific package
go test ./internal/config

# Run specific test
go test -run TestLoadConfig ./internal/config

# Verbose output
go test -v ./...
```

## Coverage Targets

- **CLI parsing:** 80%+ (skip help text generation)
- **Config loading:** 90%+ (core business logic)
- **Validation:** 95%+ (critical for safety)
- **Matcher logic:** 85%+ (when implemented)

Don't aim for 100% - skip error handling for truly exceptional cases.

## Test Helpers

### Config Builder
```go
// internal/config/testutil.go
package config

func NewTestConfig() *Config {
    return &Config{
        Version: "v1",
        Defaults: Defaults{
            Enabled:     true,
            Probability: 1.0,
        },
        Rules: []Rule{},
    }
}

func (c *Config) WithRule(r Rule) *Config {
    c.Rules = append(c.Rules, r)
    return c
}
```

### Temporary Files
```go
func TestConfigWithTempFile(t *testing.T) {
    tmpfile, err := os.CreateTemp("", "malice-test-*.yaml")
    if err != nil {
        t.Fatal(err)
    }
    defer os.Remove(tmpfile.Name())

    content := `version: v1
rules:
  - name: test
    matcher:
      paths: ["/api"]
    action:
      type: delay
      duration: 1s
`
    if _, err := tmpfile.Write([]byte(content)); err != nil {
        t.Fatal(err)
    }
    tmpfile.Close()

    cfg, err := Load(tmpfile.Name())
    if err != nil {
        t.Fatalf("Load() error = %v", err)
    }

    // Assertions...
}
```

## Continuous Integration

Ensure tests run on:
- Multiple Go versions (1.22, 1.23)
- Multiple platforms (Linux, macOS, Windows)
- With race detector enabled
- With coverage reporting

## Summary

**Test extensively:**
- CLI flag parsing (table-driven)
- Config loading from real YAML files
- Validation business logic
- Matcher pattern matching

**Don't test:**
- Actual failure injection (yet)
- Concurrency (not implemented)
- Performance (premature)
- External integrations
- Presentation formatting

**Use:**
- Table-driven tests
- Real files in testdata/
- No mocks (nothing external yet)
- Clear test names
- Coverage as a guide, not a goal
