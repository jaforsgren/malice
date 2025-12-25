package log

import (
	"time"

	"github.com/rs/zerolog"
)

// Example functions demonstrating logging patterns
// These are for documentation and testing purposes

func ExampleRuleMatched(logger zerolog.Logger, requestID, method, path, remoteAddr, ruleName string, probability, randomValue float64) {
	logger.Info().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("remote_addr", remoteAddr).
		Str("rule_name", ruleName).
		Bool("rule_matched", true).
		Float64("probability", probability).
		Float64("random_value", randomValue).
		Bool("injected", true).
		Str("action_type", "delay").
		Int64("delay_ms", 5000).
		Msg("rule matched")
}

func ExampleProbabilityDrop(logger zerolog.Logger, requestID, method, path, remoteAddr, ruleName string, probability, randomValue float64) {
	logger.Debug().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("remote_addr", remoteAddr).
		Str("rule_name", ruleName).
		Bool("rule_matched", true).
		Float64("probability", probability).
		Float64("random_value", randomValue).
		Bool("injected", false).
		Str("reason", "random_value exceeds probability").
		Msg("probability check failed")
}

func ExampleDelayInjected(logger zerolog.Logger, requestID, method, path, ruleName string, delayMS int64, started, completed time.Time) {
	logger.Info().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("rule_name", ruleName).
		Str("action_type", "delay").
		Int64("delay_ms", delayMS).
		Time("delay_started_at", started).
		Time("delay_completed_at", completed).
		Int64("duration_ms", completed.Sub(started).Milliseconds()).
		Msg("delay injected")
}

func ExampleErrorResponseInjected(logger zerolog.Logger, requestID, method, path, remoteAddr, ruleName string, statusCode int, body string, headers map[string]string) {
	logger.Info().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("remote_addr", remoteAddr).
		Str("rule_name", ruleName).
		Str("action_type", "error").
		Int("status_code", statusCode).
		Str("response_body", body).
		Interface("response_headers", headers).
		Msg("error response injected")
}

func ExampleConnectionAborted(logger zerolog.Logger, requestID, method, path, remoteAddr, ruleName, timing string, bytesSent, totalBytes int64) {
	percentComplete := float64(bytesSent) / float64(totalBytes) * 100

	logger.Info().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("remote_addr", remoteAddr).
		Str("rule_name", ruleName).
		Str("action_type", "abort").
		Str("abort_timing", timing).
		Int64("bytes_sent", bytesSent).
		Int64("total_bytes", totalBytes).
		Float64("percent_complete", percentComplete).
		Msg("connection aborted")
}

func ExampleNoRuleMatched(logger zerolog.Logger, requestID, method, path, remoteAddr string, rulesEvaluated int, evaluationDuration time.Duration) {
	logger.Debug().
		Str("request_id", requestID).
		Str("method", method).
		Str("path", path).
		Str("remote_addr", remoteAddr).
		Int("rules_evaluated", rulesEvaluated).
		Int64("evaluation_duration_us", evaluationDuration.Microseconds()).
		Msg("no rule matched")
}

func ExampleScenarioStarted(logger zerolog.Logger, scenarioName, configFile string, rulesLoaded, rulesEnabled int, defaultProbability float64) {
	logger.Info().
		Str("scenario_name", scenarioName).
		Str("config_file", configFile).
		Int("rules_loaded", rulesLoaded).
		Int("rules_enabled", rulesEnabled).
		Float64("default_probability", defaultProbability).
		Msg("scenario started")
}

func ExampleScenarioStopped(logger zerolog.Logger, scenarioName string, duration time.Duration, totalRequests, rulesMatched, failuresInjected int) {
	injectionRate := float64(failuresInjected) / float64(totalRequests)

	logger.Info().
		Str("scenario_name", scenarioName).
		Int64("duration_seconds", int64(duration.Seconds())).
		Int("total_requests", totalRequests).
		Int("rules_matched", rulesMatched).
		Int("failures_injected", failuresInjected).
		Float64("injection_rate", injectionRate).
		Msg("scenario stopped")
}

func ExampleConfigError(logger zerolog.Logger, configFile string, err error, line int, context string) {
	logger.Error().
		Err(err).
		Str("config_file", configFile).
		Int("line", line).
		Str("context", context).
		Msg("invalid configuration")
}

func ExampleMatcherTrace(logger zerolog.Logger, requestID, ruleName string, methodMatch, pathMatch, headerMatch bool, bodyMatch *bool) {
	evt := logger.Trace().
		Str("request_id", requestID).
		Str("rule_name", ruleName).
		Bool("method_match", methodMatch).
		Bool("path_match", pathMatch).
		Bool("header_match", headerMatch)

	if bodyMatch != nil {
		evt.Bool("body_match", *bodyMatch)
	} else {
		evt.Interface("body_match", nil)
	}

	overallMatch := methodMatch && pathMatch && headerMatch && (bodyMatch == nil || *bodyMatch)
	evt.Bool("overall_match", overallMatch).
		Msg("evaluating matcher")
}
