// Package log provides structured logging for malice.
//
// It configures zerolog with request ID tracking, component-based
// namespacing, and consistent formatting.
//
// # Log Levels
//
//   - Debug: Detailed diagnostics
//   - Info: Normal operations
//   - Warn: Unexpected but handled conditions
//   - Error: Errors that affect operation
//
// # Basic Usage
//
//	// In package init or main
//	log.Init(log.LevelInfo)
//
//	// In each package
//	var logger = log.With(log.ComponentProxy)
//
//	// In functions
//	logger.Info().
//		Str("method", "GET").
//		Str("path", "/api/users").
//		Msg("request matched")
//
// # Log Format
//
// All logs include:
//   - Timestamp (ISO8601)
//   - Level
//   - Component name
//   - Message
//   - Additional structured fields
package log
