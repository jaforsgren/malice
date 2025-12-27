package config

// ConfigLoader loads and validates malice configurations
type ConfigLoader interface {
	// Load reads configuration from file path.
	// Returns error if file cannot be read, YAML is invalid,
	// or required fields are missing.
	Load(path string) (*Config, error)

	// Validate performs comprehensive validation on configuration.
	// Returns error if validation fails critically.
	Validate(cfg *Config) error

	// ValidateWithWarnings performs validation and returns warnings separately.
	// Warnings indicate potential issues but don't prevent use.
	ValidateWithWarnings(cfg *Config) ([]string, error)
}
