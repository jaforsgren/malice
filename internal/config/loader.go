package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/johanforsgren/malice/internal/log"
)

var logger = log.With(log.ComponentConfig)

// Load reads and parses a YAML configuration file from the given path.
// It applies default values to rules and returns a validated Config.
// Returns an error if the file cannot be read or parsed.
func Load(path string) (*Config, error) {
	logger.Debug().
		Str("config_file", path).
		Msg("loading configuration")

	data, err := os.ReadFile(path)
	if err != nil {
		logger.Error().
			Err(err).
			Str("config_file", path).
			Str("context", "reading file").
			Msg("failed to read config")
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		logger.Error().
			Err(err).
			Str("config_file", path).
			Str("context", "parsing yaml").
			Msg("invalid configuration")
		return nil, fmt.Errorf("failed to parse yaml: %w", err)
	}

	applyDefaults(&cfg)

	logger.Info().
		Str("config_file", path).
		Str("version", cfg.Version).
		Int("rules_loaded", len(cfg.Rules)).
		Msg("configuration loaded")

	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Defaults.Probability == 0 {
		cfg.Defaults.Probability = 1.0
	}

	for i := range cfg.Rules {
		rule := &cfg.Rules[i]

		if rule.Probability == 0 {
			rule.Probability = cfg.Defaults.Probability
		}

		rule.Enabled = true
	}
}
