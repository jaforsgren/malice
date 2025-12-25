package matcher

import (
	"testing"

	"github.com/johanforsgren/malice/internal/config"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name          string
		rules         []config.Rule
		request       *Request
		seed          int64
		wantMatched   bool
		wantInjected  bool
		wantRuleName  string
		wantRandValue float64
	}{
		{
			name: "no rules returns nil",
			rules: []config.Rule{},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			wantMatched: false,
		},
		{
			name: "exact path match with probability 1.0",
			rules: []config.Rule{
				{
					Name:        "test-rule",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/users"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "test-rule",
		},
		{
			name: "wildcard path match",
			rules: []config.Rule{
				{
					Name:        "api-wildcard",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users/123",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "api-wildcard",
		},
		{
			name: "method filter match",
			rules: []config.Rule{
				{
					Name:        "post-only",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Methods: []string{"POST", "PUT"},
						Paths:   []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "POST",
				Path:   "/api/users",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "post-only",
		},
		{
			name: "method filter no match",
			rules: []config.Rule{
				{
					Name:        "post-only",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Methods: []string{"POST", "PUT"},
						Paths:   []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:        42,
			wantMatched: false,
		},
		{
			name: "header match",
			rules: []config.Rule{
				{
					Name:        "json-requests",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
						Headers: map[string]string{
							"Content-Type": "application/json",
						},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "POST",
				Path:   "/api/users",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "json-requests",
		},
		{
			name: "header no match",
			rules: []config.Rule{
				{
					Name:        "json-requests",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
						Headers: map[string]string{
							"Content-Type": "application/json",
						},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "POST",
				Path:   "/api/users",
				Headers: map[string]string{
					"Content-Type": "text/html",
				},
			},
			seed:        42,
			wantMatched: false,
		},
		{
			name: "query param match",
			rules: []config.Rule{
				{
					Name:        "test-keys",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
						QueryParams: map[string]string{
							"api_key": "test-*",
						},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
				QueryParams: map[string]string{
					"api_key": "test-123",
				},
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "test-keys",
		},
		{
			name: "probability 0.5 with seed that injects",
			rules: []config.Rule{
				{
					Name:        "fifty-percent",
					Enabled:     true,
					Probability: 0.5,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "fifty-percent",
		},
		{
			name: "probability 0.5 with seed that drops",
			rules: []config.Rule{
				{
					Name:        "fifty-percent",
					Enabled:     true,
					Probability: 0.5,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:         100,
			wantMatched:  true,
			wantInjected: false,
			wantRuleName: "fifty-percent",
		},
		{
			name: "first rule wins",
			rules: []config.Rule{
				{
					Name:        "first",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
				{
					Name:        "second",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "error",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "first",
		},
		{
			name: "disabled rule skipped",
			rules: []config.Rule{
				{
					Name:        "disabled",
					Enabled:     false,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
				{
					Name:        "enabled",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "error",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/api/users",
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "enabled",
		},
		{
			name: "path no match returns nil",
			rules: []config.Rule{
				{
					Name:        "api-only",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Action: config.Action{
						Type: "delay",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "GET",
				Path:   "/public/data",
			},
			seed:        42,
			wantMatched: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewWithSeed(tt.rules, tt.seed)
			result := m.Match(tt.request)

			if !tt.wantMatched {
				if result != nil {
					t.Errorf("expected nil result, got %+v", result)
				}
				return
			}

			if result == nil {
				t.Fatal("expected match result, got nil")
			}

			if result.Matched != tt.wantMatched {
				t.Errorf("Matched = %v, want %v", result.Matched, tt.wantMatched)
			}

			if result.Injected != tt.wantInjected {
				t.Errorf("Injected = %v, want %v", result.Injected, tt.wantInjected)
			}

			if result.RuleName != tt.wantRuleName {
				t.Errorf("RuleName = %q, want %q", result.RuleName, tt.wantRuleName)
			}

			if result.Injected && result.RandValue >= tt.rules[0].Probability {
				t.Errorf("Injected=true but RandValue=%f >= Probability=%f",
					result.RandValue, tt.rules[0].Probability)
			}

			if !result.Injected && result.RandValue < tt.rules[0].Probability {
				t.Errorf("Injected=false but RandValue=%f < Probability=%f",
					result.RandValue, tt.rules[0].Probability)
			}
		})
	}
}

func TestEnabledRulesCount(t *testing.T) {
	rules := []config.Rule{
		{Name: "rule1", Enabled: true},
		{Name: "rule2", Enabled: false},
		{Name: "rule3", Enabled: true},
		{Name: "rule4", Enabled: true},
	}

	m := New(rules)
	got := m.EnabledRulesCount()
	want := 3

	if got != want {
		t.Errorf("EnabledRulesCount() = %d, want %d", got, want)
	}
}

func TestMatchComplexScenarios(t *testing.T) {
	tests := []struct {
		name         string
		rules        []config.Rule
		request      *Request
		seed         int64
		wantMatched  bool
		wantInjected bool
		wantRuleName string
	}{
		{
			name: "multiple matchers all must match",
			rules: []config.Rule{
				{
					Name:        "complex",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Methods: []string{"POST"},
						Paths:   []string{"/api/orders"},
						Headers: map[string]string{
							"Content-Type": "application/json",
						},
						QueryParams: map[string]string{
							"version": "2",
						},
					},
					Action: config.Action{
						Type: "error",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "POST",
				Path:   "/api/orders",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
				QueryParams: map[string]string{
					"version": "2",
				},
			},
			seed:         42,
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "complex",
		},
		{
			name: "multiple matchers missing header",
			rules: []config.Rule{
				{
					Name:        "complex",
					Enabled:     true,
					Probability: 1.0,
					Matcher: config.Matcher{
						Methods: []string{"POST"},
						Paths:   []string{"/api/orders"},
						Headers: map[string]string{
							"Content-Type": "application/json",
						},
						QueryParams: map[string]string{
							"version": "2",
						},
					},
					Action: config.Action{
						Type: "error",
					},
				},
			},
			request: &Request{
				ID:     "req_123",
				Method: "POST",
				Path:   "/api/orders",
				Headers: map[string]string{
					"Content-Type": "text/html",
				},
				QueryParams: map[string]string{
					"version": "2",
				},
			},
			seed:        42,
			wantMatched: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewWithSeed(tt.rules, tt.seed)
			result := m.Match(tt.request)

			if !tt.wantMatched {
				if result != nil {
					t.Errorf("expected nil result, got %+v", result)
				}
				return
			}

			if result == nil {
				t.Fatal("expected match result, got nil")
			}

			if result.Injected != tt.wantInjected {
				t.Errorf("Injected = %v, want %v", result.Injected, tt.wantInjected)
			}

			if result.RuleName != tt.wantRuleName {
				t.Errorf("RuleName = %q, want %q", result.RuleName, tt.wantRuleName)
			}
		})
	}
}
