package matcher

import (
	"math/rand"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentMatcher)

// Matcher evaluates HTTP requests against configured rules.
// It uses probabilistic matching to determine if a rule should trigger.
type Matcher struct {
	rules  []config.Rule
	rng    *rand.Rand
	source rand.Source
}

// New creates a Matcher with a random seed for probability calculations.
// The random seed is based on the current time.
func New(rules []config.Rule) *Matcher {
	source := rand.NewSource(time.Now().UnixNano())
	return &Matcher{
		rules:  rules,
		source: source,
		rng:    rand.New(source),
	}
}

// NewWithSeed creates a Matcher with a deterministic seed for testing.
// Useful for reproducible probability calculations in tests.
func NewWithSeed(rules []config.Rule, seed int64) *Matcher {
	source := rand.NewSource(seed)
	return &Matcher{
		rules:  rules,
		source: source,
		rng:    rand.New(source),
	}
}

// Match evaluates the request against all enabled rules.
// Returns the first matching rule along with the matched action.
// Returns nil if no rules match.
func (m *Matcher) Match(req *Request) *MatchResult {
	reqLogger := logger
	if req.ID != "" {
		reqLogger = logger.With().Str("request_id", req.ID).Logger()
	}

	for i := range m.rules {
		rule := &m.rules[i]

		if !rule.Enabled {
			if logger.Trace().Enabled() {
				reqLogger.Trace().
					Str("rule_name", rule.Name).
					Msg("rule disabled")
			}
			continue
		}

		matched := m.matchRule(rule, req)

		if logger.Trace().Enabled() {
			reqLogger.Trace().
				Str("rule_name", rule.Name).
				Bool("method_match", matchMethod(req.Method, rule.Matcher.Methods)).
				Bool("path_match", matchPath(rule.Matcher.Paths, req.Path)).
				Bool("header_match", matchHeaders(rule.Matcher.Headers, req.Headers)).
				Bool("query_match", matchQueryParams(rule.Matcher.QueryParams, req.QueryParams)).
				Bool("overall_match", matched).
				Msg("evaluating matcher")
		}

		if !matched {
			continue
		}

		randValue := m.rng.Float64()
		shouldInject := randValue < rule.Probability

		if shouldInject {
			reqLogger.Info().
				Str("method", req.Method).
				Str("path", req.Path).
				Str("remote_addr", req.RemoteAddr).
				Str("rule_name", rule.Name).
				Bool("rule_matched", true).
				Float64("probability", rule.Probability).
				Float64("random_value", randValue).
				Bool("injected", true).
				Str("action_type", rule.Action.Type).
				Msg("rule matched")

			return &MatchResult{
				Matched:   true,
				RuleName:  rule.Name,
				Rule:      rule,
				Injected:  true,
				RandValue: randValue,
			}
		} else {
			reqLogger.Debug().
				Str("method", req.Method).
				Str("path", req.Path).
				Str("remote_addr", req.RemoteAddr).
				Str("rule_name", rule.Name).
				Bool("rule_matched", true).
				Float64("probability", rule.Probability).
				Float64("random_value", randValue).
				Bool("injected", false).
				Str("reason", "random_value exceeds probability").
				Msg("probability check failed")

			return &MatchResult{
				Matched:   true,
				RuleName:  rule.Name,
				Rule:      rule,
				Injected:  false,
				Reason:    "random_value exceeds probability",
				RandValue: randValue,
			}
		}
	}

	reqLogger.Debug().
		Str("method", req.Method).
		Str("path", req.Path).
		Str("remote_addr", req.RemoteAddr).
		Int("rules_evaluated", len(m.rules)).
		Msg("no rule matched")

	return nil
}

func (m *Matcher) matchRule(rule *config.Rule, req *Request) bool {
	if !matchMethod(req.Method, rule.Matcher.Methods) {
		return false
	}

	if !matchPath(rule.Matcher.Paths, req.Path) {
		return false
	}

	if !matchHeaders(rule.Matcher.Headers, req.Headers) {
		return false
	}

	if !matchQueryParams(rule.Matcher.QueryParams, req.QueryParams) {
		return false
	}

	if !matchBodyHash(rule.Matcher.BodyHashSHA256, req.Body) {
		return false
	}

	if rule.Matcher.Body != nil {
		return false
	}

	return true
}

// EnabledRulesCount returns the number of enabled rules in the matcher.
func (m *Matcher) EnabledRulesCount() int {
	count := 0
	for _, rule := range m.rules {
		if rule.Enabled {
			count++
		}
	}
	return count
}
