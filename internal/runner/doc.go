// Package runner executes failure injection actions.
//
// It implements chaos engineering techniques including
// delays, error responses, connection drops, throttling, corruption,
// and process termination.
//
// # Supported Actions
//
//   - delay: Pause before returning
//   - error: Return HTTP error response
//   - drop: Abort connection
//   - throttle: Limit bandwidth
//   - corrupt: Modify response data
//   - abort: Close connection at specific timing
//   - timeout: Simulate timeout
//   - kill: Terminate process
//
// # Basic Usage
//
//	runner := runner.New(metricsCollector)
//
//	err := runner.Execute(ctx, &config.Action{
//		Type: "delay",
//		Duration: "5s",
//	}, "slow-api-rule")
//
// Actions are executed with proper metrics recording and logging.
// All actions respect context cancellation.
package runner
