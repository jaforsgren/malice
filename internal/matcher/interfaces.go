package matcher

// RequestMatcher evaluates rules against HTTP requests
type RequestMatcher interface {
	// Match evaluates request against all enabled rules.
	// Returns first matching rule or nil if no match.
	// The returned MatchResult includes Injected field which indicates
	// whether probability check passed.
	Match(req *Request) *MatchResult

	// EnabledRulesCount returns count of enabled rules
	EnabledRulesCount() int
}
