// Package metrics provides thread-safe statistics collection and reporting.
//
// It tracks injection activity, request counts, rule matches, and errors
// with high concurrency performance using atomic operations.
//
// # Metrics Types
//
//   - Counter: Monotonic counter (requests, injections)
//   - Gauge: Current value (active connections)
//   - LabeledCounter: Counter per label (injections per rule)
//   - LabeledGauge: Gauge per label (active per action type)
//
// # Basic Usage
//
//	collector := metrics.New()
//
//	collector.RecordRequest("GET")
//	collector.RecordRuleEvaluation()
//	collector.RecordInjection("slow-api", "delay")
//
//	snapshot := collector.GetSnapshot()
//	output, _ := snapshot.Format(metrics.FormatTable)
//	fmt.Print(output)
//
// # Output Formats
//
//   - Table: Human-readable text table
//   - JSON: Structured JSON for parsing
//   - YAML: Structured YAML
//
// All operations are thread-safe and use lock-free atomic operations
// where possible for high performance.
package metrics
