package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		wantErr  bool
		errMsg   string
		validate func(*testing.T, *Config)
	}{
		{
			name:    "minimal valid config",
			file:    "testdata/valid/minimal.yaml",
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.Version != "v1" {
					t.Errorf("version = %q, want v1", cfg.Version)
				}
				if len(cfg.Rules) != 1 {
					t.Errorf("rules count = %d, want 1", len(cfg.Rules))
				}
				if cfg.Rules[0].Name != "test-rule" {
					t.Errorf("rule name = %q, want test-rule", cfg.Rules[0].Name)
				}
				if cfg.Rules[0].Probability != 1.0 {
					t.Errorf("probability = %f, want 1.0 (default)", cfg.Rules[0].Probability)
				}
			},
		},
		{
			name:    "config with defaults",
			file:    "testdata/valid/with-defaults.yaml",
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.Defaults.Probability != 0.5 {
					t.Errorf("defaults.probability = %f, want 0.5", cfg.Defaults.Probability)
				}
				if cfg.Rules[0].Probability != 0.5 {
					t.Errorf("rule inherited probability = %f, want 0.5", cfg.Rules[0].Probability)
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
			errMsg:  "failed to parse yaml",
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

func TestApplyDefaults(t *testing.T) {
	tests := []struct {
		name   string
		cfg    *Config
		expect func(*testing.T, *Config)
	}{
		{
			name: "applies default probability 1.0 when not set",
			cfg: &Config{
				Version: "v1",
				Rules: []Rule{
					{
						Name:        "test",
						Probability: 0,
					},
				},
			},
			expect: func(t *testing.T, cfg *Config) {
				if cfg.Defaults.Probability != 1.0 {
					t.Errorf("defaults.probability = %f, want 1.0", cfg.Defaults.Probability)
				}
				if cfg.Rules[0].Probability != 1.0 {
					t.Errorf("rule probability = %f, want 1.0", cfg.Rules[0].Probability)
				}
			},
		},
		{
			name: "inherits custom default probability",
			cfg: &Config{
				Version: "v1",
				Defaults: Defaults{
					Probability: 0.3,
				},
				Rules: []Rule{
					{
						Name:        "test",
						Probability: 0,
					},
				},
			},
			expect: func(t *testing.T, cfg *Config) {
				if cfg.Rules[0].Probability != 0.3 {
					t.Errorf("rule probability = %f, want 0.3", cfg.Rules[0].Probability)
				}
			},
		},
		{
			name: "does not override explicit rule probability",
			cfg: &Config{
				Version: "v1",
				Defaults: Defaults{
					Probability: 0.5,
				},
				Rules: []Rule{
					{
						Name:        "test",
						Probability: 0.8,
					},
				},
			},
			expect: func(t *testing.T, cfg *Config) {
				if cfg.Rules[0].Probability != 0.8 {
					t.Errorf("rule probability = %f, want 0.8 (explicit)", cfg.Rules[0].Probability)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			applyDefaults(tt.cfg)
			tt.expect(t, tt.cfg)
		})
	}
}
