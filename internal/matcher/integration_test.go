package matcher

import (
	"testing"

	"github.com/johanforsgren/malice/internal/config"
)

func TestMatchWithRealConfig(t *testing.T) {
	cfg, err := config.Load("../../examples/simple.yaml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	m := NewWithSeed(cfg.Rules, 42)

	tests := []struct {
		name         string
		request      *Request
		wantMatched  bool
		wantInjected bool
		wantRuleName string
	}{
		{
			name: "matches slow-api rule",
			request: &Request{
				ID:     "req_001",
				Method: "GET",
				Path:   "/api/users",
			},
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "slow-api",
		},
		{
			name: "slow-api rule matches first (order matters)",
			request: &Request{
				ID:     "req_002",
				Method: "POST",
				Path:   "/api/payments/process",
			},
			wantMatched:  true,
			wantInjected: true,
			wantRuleName: "slow-api",
		},
		{
			name: "no match for non-api path",
			request: &Request{
				ID:     "req_003",
				Method: "GET",
				Path:   "/health",
			},
			wantMatched: false,
		},
		{
			name: "slow-api rule probability check may fail",
			request: &Request{
				ID:     "req_004",
				Method: "GET",
				Path:   "/api/payments/process",
			},
			wantMatched:  true,
			wantInjected: false,
			wantRuleName: "slow-api",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.Match(tt.request)

			if !tt.wantMatched {
				if result != nil {
					t.Errorf("expected no match, got rule %q", result.RuleName)
				}
				return
			}

			if result == nil {
				t.Fatal("expected match, got nil")
			}

			if result.RuleName != tt.wantRuleName {
				t.Errorf("RuleName = %q, want %q", result.RuleName, tt.wantRuleName)
			}

			if result.Injected != tt.wantInjected {
				t.Errorf("Injected = %v, want %v", result.Injected, tt.wantInjected)
			}
		})
	}
}

func TestMatchWithAdvancedConfig(t *testing.T) {
	cfg, err := config.Load("../../examples/advanced.yaml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	err = config.Validate(cfg)
	if err != nil {
		t.Fatalf("config validation failed: %v", err)
	}

	m := NewWithSeed(cfg.Rules, 42)

	tests := []struct {
		name         string
		request      *Request
		wantMatched  bool
		wantRuleName string
	}{
		{
			name: "body matcher not yet implemented - falls through to peak-hour-latency",
			request: &Request{
				ID:     "req_001",
				Method: "POST",
				Path:   "/api/transactions",
				Headers: map[string]string{
					"Content-Type": "application/json",
				},
			},
			wantMatched:  true,
			wantRuleName: "peak-hour-latency",
		},
		{
			name: "test key needs headers - falls through to peak-hour",
			request: &Request{
				ID:     "req_002",
				Method: "GET",
				Path:   "/api/users",
				QueryParams: map[string]string{
					"api_key": "test-abc123",
				},
			},
			wantMatched:  true,
			wantRuleName: "peak-hour-latency",
		},
		{
			name: "prod key matches peak-hour-latency",
			request: &Request{
				ID:     "req_003",
				Method: "GET",
				Path:   "/api/users",
				QueryParams: map[string]string{
					"api_key": "prod-xyz789",
				},
			},
			wantMatched:  true,
			wantRuleName: "peak-hour-latency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.Match(tt.request)

			if !tt.wantMatched {
				if result != nil {
					t.Errorf("expected no match, got rule %q", result.RuleName)
				}
				return
			}

			if result == nil {
				t.Fatal("expected match, got nil")
			}

			if result.RuleName != tt.wantRuleName {
				t.Errorf("RuleName = %q, want %q", result.RuleName, tt.wantRuleName)
			}
		})
	}
}

func TestEnabledRulesCountWithRealConfig(t *testing.T) {
	cfg, err := config.Load("../../examples/simple.yaml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	m := New(cfg.Rules)

	got := m.EnabledRulesCount()
	want := 2

	if got != want {
		t.Errorf("EnabledRulesCount() = %d, want %d", got, want)
	}
}
