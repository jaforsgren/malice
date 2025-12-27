package config

import (
	"fmt"
	"strings"
	"time"
)

const (
	SupportedVersion = "v1"

	// HTTP status code validation ranges
	MinHTTPStatusCode = 100
	MaxHTTPStatusCode = 599

	// Exit code validation ranges
	MinExitCode = 1
	MaxExitCode = 255

	// Probability thresholds for warnings
	HighProbabilityThreshold   = 0.8
	MediumProbabilityThreshold = 0.5
)

var validHTTPMethods = map[string]bool{
	"GET":     true,
	"POST":    true,
	"PUT":     true,
	"DELETE":  true,
	"PATCH":   true,
	"HEAD":    true,
	"OPTIONS": true,
}

var validActionTypes = map[string]bool{
	"pass":     true,
	"delay":    true,
	"error":    true,
	"abort":    true,
	"drop":     true,
	"throttle": true,
	"corrupt":  true,
	"kill":     true,
	"timeout":  true,
	"random":   true,
}

var validAbortTimings = map[string]bool{
	"before_response": true,
	"after_headers":   true,
	"mid_body":        true,
}

var validCorruptStrategies = map[string]bool{
	"truncate":       true,
	"invalid_json":   true,
	"random_bytes":   true,
	"flip_bits":      true,
	"insert_garbage": true,
}

var validBodyOperators = map[string]bool{
	"==":       true,
	"!=":       true,
	">":        true,
	"<":        true,
	">=":       true,
	"<=":       true,
	"contains": true,
}

func validateDuration(fieldName, value string) error {
	if _, err := time.ParseDuration(value); err != nil {
		return fmt.Errorf("invalid %s %q: %w", fieldName, value, err)
	}
	return nil
}

// Validate performs comprehensive validation of a Config.
// It checks version compatibility, default values, and all rule configurations.
// Returns an error if any validation fails.
func Validate(cfg *Config) error {
	if err := validateVersion(cfg); err != nil {
		return err
	}

	if err := validateDefaults(cfg); err != nil {
		return err
	}

	if err := validateRules(cfg); err != nil {
		return err
	}

	return nil
}

func validateVersion(cfg *Config) error {
	if cfg.Version == "" {
		return fmt.Errorf("version field is required")
	}

	if cfg.Version != SupportedVersion {
		return fmt.Errorf("unsupported version %q, only %q is supported", cfg.Version, SupportedVersion)
	}

	return nil
}

func validateDefaults(cfg *Config) error {
	if cfg.Defaults.Probability < 0 || cfg.Defaults.Probability > 1 {
		return fmt.Errorf("defaults.probability must be between 0 and 1, got %f", cfg.Defaults.Probability)
	}

	return nil
}

func validateRules(cfg *Config) error {
	if len(cfg.Rules) == 0 {
		return fmt.Errorf("at least one rule is required")
	}

	ruleNames := make(map[string]bool)

	for i, rule := range cfg.Rules {
		if err := validateRule(&rule, i); err != nil {
			return fmt.Errorf("rule %d (%s): %w", i, rule.Name, err)
		}

		if rule.Name != "" {
			if ruleNames[rule.Name] {
				return fmt.Errorf("duplicate rule name %q", rule.Name)
			}
			ruleNames[rule.Name] = true
		}
	}

	return nil
}

func validateRule(rule *Rule, index int) error {
	if rule.Name == "" {
		return fmt.Errorf("rule name is required")
	}

	if rule.Probability < 0 || rule.Probability > 1 {
		return fmt.Errorf("probability must be between 0 and 1, got %f", rule.Probability)
	}

	if err := validateMatcher(&rule.Matcher); err != nil {
		return fmt.Errorf("matcher: %w", err)
	}

	if err := validateAction(&rule.Action); err != nil {
		return fmt.Errorf("action: %w", err)
	}

	return nil
}

func validateMatcher(m *Matcher) error {
	hasAnyMatcher := len(m.Methods) > 0 ||
		len(m.Paths) > 0 ||
		len(m.Headers) > 0 ||
		len(m.QueryParams) > 0 ||
		m.Body != nil

	if !hasAnyMatcher {
		return fmt.Errorf("at least one matcher field is required (methods, paths, headers, query_params, or body)")
	}

	for _, method := range m.Methods {
		if !validHTTPMethods[method] {
			return fmt.Errorf("invalid HTTP method %q", method)
		}
	}

	for _, path := range m.Paths {
		if path == "" {
			return fmt.Errorf("path cannot be empty")
		}
	}

	if m.Body != nil {
		if err := validateBodyMatcher(m.Body); err != nil {
			return fmt.Errorf("body matcher: %w", err)
		}
	}

	return nil
}

func validateBodyMatcher(bm *BodyMatcher) error {
	if bm.JSONPath == "" {
		return fmt.Errorf("json_path is required")
	}

	if bm.Operator == "" {
		return fmt.Errorf("operator is required")
	}

	if !validBodyOperators[bm.Operator] {
		return fmt.Errorf("invalid operator %q", bm.Operator)
	}

	if bm.Value == nil {
		return fmt.Errorf("value is required")
	}

	return nil
}

func validateAction(a *Action) error {
	if a.Type == "" {
		return fmt.Errorf("action type is required")
	}

	if !validActionTypes[a.Type] {
		return fmt.Errorf("unknown action type %q", a.Type)
	}

	switch a.Type {
	case "pass":
		return nil // Pass action has no parameters to validate
	case "delay":
		return validateDelayAction(a)
	case "error":
		return validateErrorAction(a)
	case "abort", "drop":
		return validateAbortAction(a)
	case "throttle":
		return validateThrottleAction(a)
	case "corrupt":
		return validateCorruptAction(a)
	case "kill":
		return validateKillAction(a)
	case "timeout":
		return validateTimeoutAction(a)
	case "random":
		return validateRandomAction(a)
	}

	return nil
}

func validateDelayAction(a *Action) error {
	hasDuration := a.Duration != ""
	hasRange := a.DurationMin != "" || a.DurationMax != ""

	if !hasDuration && !hasRange {
		return fmt.Errorf("delay action requires either 'duration' or 'duration_min' and 'duration_max'")
	}

	if hasDuration && hasRange {
		return fmt.Errorf("delay action cannot have both 'duration' and 'duration_min/duration_max'")
	}

	if hasDuration {
		if err := validateDuration("duration", a.Duration); err != nil {
			return err
		}
	}

	if hasRange {
		if a.DurationMin == "" || a.DurationMax == "" {
			return fmt.Errorf("both 'duration_min' and 'duration_max' are required for range")
		}

		if err := validateDuration("duration_min", a.DurationMin); err != nil {
			return err
		}

		if err := validateDuration("duration_max", a.DurationMax); err != nil {
			return err
		}

		min, _ := time.ParseDuration(a.DurationMin)
		max, _ := time.ParseDuration(a.DurationMax)

		if min >= max {
			return fmt.Errorf("duration_min must be less than duration_max")
		}
	}

	return nil
}

func validateErrorAction(a *Action) error {
	if a.StatusCode == 0 {
		return fmt.Errorf("error action requires 'status_code'")
	}

	if a.StatusCode < MinHTTPStatusCode || a.StatusCode > MaxHTTPStatusCode {
		return fmt.Errorf("status_code must be between %d and %d, got %d", MinHTTPStatusCode, MaxHTTPStatusCode, a.StatusCode)
	}

	return nil
}

func validateAbortAction(a *Action) error {
	if a.Timing != "" && !validAbortTimings[a.Timing] {
		return fmt.Errorf("invalid abort timing %q, must be one of: before_response, after_headers, mid_body", a.Timing)
	}

	return nil
}

func validateThrottleAction(a *Action) error {
	if a.BytesPerSecond <= 0 {
		return fmt.Errorf("throttle action requires 'bytes_per_second' > 0")
	}

	return nil
}

func validateCorruptAction(a *Action) error {
	mode := a.Mode
	if mode == "" {
		mode = a.Strategy
	}

	if mode == "" {
		mode = "truncate"
	}

	if !validCorruptStrategies[mode] {
		return fmt.Errorf("invalid corrupt mode/strategy %q, must be one of: truncate, flip_bits, insert_garbage, invalid_json, random_bytes", mode)
	}

	if (mode == "flip_bits" || mode == "insert_garbage") && a.Rate < 0 {
		return fmt.Errorf("rate must be >= 0 for mode %q", mode)
	}

	if a.Rate > 1.0 {
		return fmt.Errorf("rate must be <= 1.0, got %f", a.Rate)
	}

	return nil
}

func validateKillAction(a *Action) error {
	if a.ExitCode != 0 && (a.ExitCode < MinExitCode || a.ExitCode > MaxExitCode) {
		return fmt.Errorf("exit_code must be between %d and %d, got %d", MinExitCode, MaxExitCode, a.ExitCode)
	}

	if a.GracePeriod != "" {
		if err := validateDuration("grace_period", a.GracePeriod); err != nil {
			return err
		}
	}

	return nil
}

func validateTimeoutAction(a *Action) error {
	if a.Duration == "" {
		return fmt.Errorf("timeout action requires 'duration'")
	}

	if err := validateDuration("duration", a.Duration); err != nil {
		return err
	}

	return nil
}

func validateRandomAction(a *Action) error {
	if len(a.Choices) == 0 {
		return fmt.Errorf("random action requires at least one choice")
	}

	for i, choice := range a.Choices {
		if err := validateAction(&choice); err != nil {
			return fmt.Errorf("choice %d: %w", i, err)
		}
	}

	return nil
}

// ValidateWithWarnings validates the Config and returns non-critical warnings.
// Warnings include high probability values and destructive action types.
// Returns warnings slice and an error if validation fails.
func ValidateWithWarnings(cfg *Config) ([]string, error) {
	if err := Validate(cfg); err != nil {
		return nil, err
	}

	var warnings []string

	for _, rule := range cfg.Rules {
		if rule.Probability > HighProbabilityThreshold {
			warnings = append(warnings, fmt.Sprintf(
				"Rule %q has high probability %.2f (>%.0f%%) - this will inject failures frequently",
				rule.Name, rule.Probability, HighProbabilityThreshold*100,
			))
		}

		if rule.Probability > MediumProbabilityThreshold && rule.Probability <= HighProbabilityThreshold {
			warnings = append(warnings, fmt.Sprintf(
				"Rule %q has probability %.2f (>%.0f%%) - consider if this is intentional",
				rule.Name, rule.Probability, MediumProbabilityThreshold*100,
			))
		}

		if isDestructiveAction(rule.Action.Type) {
			warnings = append(warnings, fmt.Sprintf(
				"Rule %q uses destructive action type %q",
				rule.Name, rule.Action.Type,
			))
		}
	}

	return warnings, nil
}

func isDestructiveAction(actionType string) bool {
	destructive := map[string]bool{
		"abort":   true,
		"corrupt": true,
	}
	return destructive[actionType]
}

// HasDestructiveActions checks if any enabled rules use destructive actions.
// Destructive actions include abort and corrupt types.
// Returns true if any destructive actions are found.
func HasDestructiveActions(cfg *Config) bool {
	for _, rule := range cfg.Rules {
		if !rule.Enabled {
			continue
		}
		if isDestructiveAction(rule.Action.Type) {
			return true
		}
		if rule.Action.Type == "random" {
			for _, choice := range rule.Action.Choices {
				if isDestructiveAction(choice.Type) {
					return true
				}
			}
		}
	}
	return false
}

// Summary generates a human-readable summary of the Config.
// Includes version, rule counts, default probability, and action type distribution.
// Returns a formatted string suitable for display.
func Summary(cfg *Config) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Version: %s\n", cfg.Version))
	sb.WriteString(fmt.Sprintf("Rules: %d total", len(cfg.Rules)))

	enabled := 0
	for _, rule := range cfg.Rules {
		if rule.Enabled {
			enabled++
		}
	}
	sb.WriteString(fmt.Sprintf(", %d enabled\n", enabled))

	if cfg.Defaults.Probability > 0 {
		sb.WriteString(fmt.Sprintf("Default probability: %.2f\n", cfg.Defaults.Probability))
	}

	actionCounts := make(map[string]int)
	for _, rule := range cfg.Rules {
		if rule.Enabled {
			actionCounts[rule.Action.Type]++
		}
	}

	sb.WriteString("Action types: ")
	first := true
	for actionType, count := range actionCounts {
		if !first {
			sb.WriteString(", ")
		}
		sb.WriteString(fmt.Sprintf("%s (%d)", actionType, count))
		first = false
	}
	sb.WriteString("\n")

	return sb.String()
}
