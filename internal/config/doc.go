// Package config provides configuration loading and validation for malice.
//
// It supports YAML-based rule definitions with comprehensive validation
// of matchers, actions, and probability settings.
//
// # Basic Usage
//
//	cfg, err := config.Load("scenario.yaml")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	warnings, err := config.ValidateWithWarnings(cfg)
//	if err != nil {
//		log.Fatal(err)
//	}
//
// # Configuration Structure
//
// A config file defines:
//   - Version (currently only "v1")
//   - Default values for all rules
//   - List of failure injection rules
//
// Each rule contains:
//   - Matcher (which requests to affect)
//   - Action (what failure to inject)
//   - Probability (0.0-1.0, how often to apply)
//
// See docs/config-schema-v1.md for full reference.
package config
