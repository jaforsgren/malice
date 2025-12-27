// Package matcher implements request matching against configured rules.
//
// It evaluates HTTP requests against rule matchers and selects which
// rule to apply based on match order and probability.
//
// # Supported Matching
//
// Matcher supports:
//   - Method matching (GET, POST, etc.)
//   - Path patterns with wildcards (*, /api/*)
//   - Header matching
//   - Query parameter matching
//   - Probability-based selection
//
// # Basic Usage
//
//	matcher := matcher.New(cfg.Rules)
//
//	req := &matcher.Request{
//		Method: "GET",
//		Path: "/api/users",
//		Headers: map[string]string{"Accept": "application/json"},
//	}
//
//	result := matcher.Match(req)
//	if result != nil {
//		// Rule matched, execute action
//	}
//
// # Pattern Matching
//
// Patterns support * wildcards:
//   - "/api/*" matches "/api/users", "/api/posts"
//   - "*.example.com" matches "www.example.com", "api.example.com"
//   - "*" matches everything
package matcher
