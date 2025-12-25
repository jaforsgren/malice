package config

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid minimal config",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:        "test",
						Probability: 1.0,
						Matcher: Matcher{
							Paths: []string{"/api"},
						},
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing version",
			cfg: &Config{
				Rules: []Rule{
					{Name: "test"},
				},
			},
			wantErr: true,
			errMsg:  "version field is required",
		},
		{
			name: "wrong version",
			cfg: &Config{
				Version: "v2",
				Rules: []Rule{
					{Name: "test"},
				},
			},
			wantErr: true,
			errMsg:  "unsupported version",
		},
		{
			name: "no rules",
			cfg: &Config{
				Version: "v1",
				Rules:   []Rule{},
			},
			wantErr: true,
			errMsg:  "at least one rule is required",
		},
		{
			name: "invalid probability negative",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:        "test",
						Probability: -0.1,
						Matcher: Matcher{
							Paths: []string{"/api"},
						},
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "probability must be between 0 and 1",
		},
		{
			name: "invalid probability over 1",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:        "test",
						Probability: 1.5,
						Matcher: Matcher{
							Paths: []string{"/api"},
						},
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "probability must be between 0 and 1",
		},
		{
			name: "duplicate rule names",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:        "duplicate",
						Probability: 1.0,
						Matcher: Matcher{
							Paths: []string{"/api"},
						},
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
					{
						Name:        "duplicate",
						Probability: 1.0,
						Matcher: Matcher{
							Paths: []string{"/api2"},
						},
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "duplicate rule name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.cfg)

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
		})
	}
}

func TestValidateRule(t *testing.T) {
	tests := []struct {
		name    string
		rule    *Rule
		wantErr bool
		errMsg  string
	}{
		{
			name: "missing rule name",
			rule: &Rule{
				Probability: 1.0,
				Matcher: Matcher{
					Paths: []string{"/api"},
				},
				Action: Action{
					Type:     "delay",
					Duration: "1s",
				},
			},
			wantErr: true,
			errMsg:  "rule name is required",
		},
		{
			name: "empty matcher",
			rule: &Rule{
				Name:        "test",
				Probability: 1.0,
				Matcher:     Matcher{},
				Action: Action{
					Type:     "delay",
					Duration: "1s",
				},
			},
			wantErr: true,
			errMsg:  "at least one matcher field is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRule(tt.rule, 0)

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
		})
	}
}

func TestValidateMatcher(t *testing.T) {
	tests := []struct {
		name    string
		matcher *Matcher
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid paths",
			matcher: &Matcher{
				Paths: []string{"/api", "/api/*"},
			},
			wantErr: false,
		},
		{
			name: "valid methods",
			matcher: &Matcher{
				Methods: []string{"GET", "POST"},
			},
			wantErr: false,
		},
		{
			name: "invalid HTTP method",
			matcher: &Matcher{
				Methods: []string{"INVALID"},
			},
			wantErr: true,
			errMsg:  "invalid HTTP method",
		},
		{
			name: "empty path",
			matcher: &Matcher{
				Paths: []string{""},
			},
			wantErr: true,
			errMsg:  "path cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMatcher(tt.matcher)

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
		})
	}
}

func TestValidateAction(t *testing.T) {
	tests := []struct {
		name    string
		action  *Action
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid delay with duration",
			action: &Action{
				Type:     "delay",
				Duration: "5s",
			},
			wantErr: false,
		},
		{
			name: "valid delay with range",
			action: &Action{
				Type:        "delay",
				DurationMin: "100ms",
				DurationMax: "500ms",
			},
			wantErr: false,
		},
		{
			name: "delay with both duration and range",
			action: &Action{
				Type:        "delay",
				Duration:    "5s",
				DurationMin: "100ms",
				DurationMax: "500ms",
			},
			wantErr: true,
			errMsg:  "cannot have both",
		},
		{
			name: "delay with no duration",
			action: &Action{
				Type: "delay",
			},
			wantErr: true,
			errMsg:  "requires either 'duration' or 'duration_min'",
		},
		{
			name: "delay with invalid duration format",
			action: &Action{
				Type:     "delay",
				Duration: "invalid",
			},
			wantErr: true,
			errMsg:  "invalid duration",
		},
		{
			name: "delay with min >= max",
			action: &Action{
				Type:        "delay",
				DurationMin: "500ms",
				DurationMax: "100ms",
			},
			wantErr: true,
			errMsg:  "duration_min must be less than duration_max",
		},
		{
			name: "valid error action",
			action: &Action{
				Type:       "error",
				StatusCode: 503,
			},
			wantErr: false,
		},
		{
			name: "error with missing status code",
			action: &Action{
				Type: "error",
			},
			wantErr: true,
			errMsg:  "requires 'status_code'",
		},
		{
			name: "error with invalid status code",
			action: &Action{
				Type:       "error",
				StatusCode: 999,
			},
			wantErr: true,
			errMsg:  "status_code must be between 100 and 599",
		},
		{
			name: "valid abort action",
			action: &Action{
				Type:   "abort",
				Timing: "mid_body",
			},
			wantErr: false,
		},
		{
			name: "abort with invalid timing",
			action: &Action{
				Type:   "abort",
				Timing: "invalid",
			},
			wantErr: true,
			errMsg:  "invalid abort timing",
		},
		{
			name: "valid throttle action",
			action: &Action{
				Type:           "throttle",
				BytesPerSecond: 1024,
			},
			wantErr: false,
		},
		{
			name: "throttle with missing bytes_per_second",
			action: &Action{
				Type: "throttle",
			},
			wantErr: true,
			errMsg:  "requires 'bytes_per_second'",
		},
		{
			name: "valid corrupt action",
			action: &Action{
				Type:     "corrupt",
				Strategy: "truncate",
			},
			wantErr: false,
		},
		{
			name: "corrupt with missing strategy",
			action: &Action{
				Type: "corrupt",
			},
			wantErr: true,
			errMsg:  "requires 'strategy'",
		},
		{
			name: "corrupt with invalid strategy",
			action: &Action{
				Type:     "corrupt",
				Strategy: "invalid",
			},
			wantErr: true,
			errMsg:  "invalid corrupt strategy",
		},
		{
			name: "valid timeout action",
			action: &Action{
				Type:     "timeout",
				Duration: "30s",
			},
			wantErr: false,
		},
		{
			name: "timeout with missing duration",
			action: &Action{
				Type: "timeout",
			},
			wantErr: true,
			errMsg:  "requires 'duration'",
		},
		{
			name: "valid random action",
			action: &Action{
				Type: "random",
				Choices: []Action{
					{
						Type:       "error",
						StatusCode: 500,
					},
					{
						Type:     "delay",
						Duration: "1s",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "random with no choices",
			action: &Action{
				Type:    "random",
				Choices: []Action{},
			},
			wantErr: true,
			errMsg:  "requires at least one choice",
		},
		{
			name: "unknown action type",
			action: &Action{
				Type: "unknown",
			},
			wantErr: true,
			errMsg:  "unknown action type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAction(tt.action)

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
		})
	}
}

func TestValidateWithWarnings(t *testing.T) {
	cfg := &Config{
		Version: "v1",
		Rules: []Rule{
			{
				Name:        "high-prob",
				Probability: 0.9,
				Matcher: Matcher{
					Paths: []string{"/api"},
				},
				Action: Action{
					Type:     "delay",
					Duration: "1s",
				},
			},
			{
				Name:        "medium-prob",
				Probability: 0.6,
				Matcher: Matcher{
					Paths: []string{"/api"},
				},
				Action: Action{
					Type:     "delay",
					Duration: "1s",
				},
			},
			{
				Name:        "destructive",
				Probability: 0.1,
				Matcher: Matcher{
					Paths: []string{"/api"},
				},
				Action: Action{
					Type: "abort",
				},
			},
		},
	}

	warnings, err := ValidateWithWarnings(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 3 {
		t.Errorf("got %d warnings, want 3", len(warnings))
	}

	hasHighProbWarning := false
	hasMediumProbWarning := false
	hasDestructiveWarning := false

	for _, w := range warnings {
		if strings.Contains(w, "high-prob") && strings.Contains(w, ">80%") {
			hasHighProbWarning = true
		}
		if strings.Contains(w, "medium-prob") && strings.Contains(w, ">50%") {
			hasMediumProbWarning = true
		}
		if strings.Contains(w, "destructive") && strings.Contains(w, "abort") {
			hasDestructiveWarning = true
		}
	}

	if !hasHighProbWarning {
		t.Error("missing high probability warning")
	}
	if !hasMediumProbWarning {
		t.Error("missing medium probability warning")
	}
	if !hasDestructiveWarning {
		t.Error("missing destructive action warning")
	}
}

func TestHasDestructiveActions(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		want bool
	}{
		{
			name: "no destructive actions",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:    "safe",
						Enabled: true,
						Action: Action{
							Type:     "delay",
							Duration: "1s",
						},
					},
				},
			},
			want: false,
		},
		{
			name: "has abort action",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:    "dangerous",
						Enabled: true,
						Action: Action{
							Type: "abort",
						},
					},
				},
			},
			want: true,
		},
		{
			name: "has corrupt action",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:    "dangerous",
						Enabled: true,
						Action: Action{
							Type:     "corrupt",
							Strategy: "truncate",
						},
					},
				},
			},
			want: true,
		},
		{
			name: "destructive but disabled",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:    "dangerous",
						Enabled: false,
						Action: Action{
							Type: "abort",
						},
					},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasDestructiveActions(tt.cfg)
			if got != tt.want {
				t.Errorf("HasDestructiveActions() = %v, want %v", got, tt.want)
			}
		})
	}
}
