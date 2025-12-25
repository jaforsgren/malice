package runner

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/metrics"
)

func TestExecuteDelay(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:     "delay",
		Duration: "100ms",
	}

	start := time.Now()
	err := runner.Execute(context.Background(), action, "test-rule")
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	if elapsed < 100*time.Millisecond {
		t.Errorf("delay too short: %v", elapsed)
	}

	if elapsed > 150*time.Millisecond {
		t.Errorf("delay too long: %v", elapsed)
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:delay"] != 1 {
		t.Errorf("delay injection not recorded")
	}

	if snapshot.DelayDurationTotal["test-rule"] != 100 {
		t.Errorf("delay duration = %d, want 100", snapshot.DelayDurationTotal["test-rule"])
	}
}

func TestExecuteDelayCancel(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:     "delay",
		Duration: "1s",
	}

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := runner.Execute(ctx, action, "test-rule")
	elapsed := time.Since(start)

	if err != context.Canceled {
		t.Errorf("Execute() error = %v, want context.Canceled", err)
	}

	if elapsed > 100*time.Millisecond {
		t.Errorf("delay not cancelled quickly enough: %v", elapsed)
	}
}

func TestExecuteError(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:       "error",
		StatusCode: 500,
	}

	err := runner.Execute(context.Background(), action, "test-rule")

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:error"] != 1 {
		t.Errorf("error injection not recorded")
	}

	if snapshot.ErrorsInjectedTotal["test-rule:status_code=500"] != 1 {
		t.Errorf("error status code not recorded")
	}
}

func TestExecuteErrorHTTP(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:       "error",
		StatusCode: 503,
		Body:       "Service Unavailable",
	}

	result := runner.ExecuteHTTP(context.Background(), action, "test-rule", nil)

	if result.StatusCode != 503 {
		t.Errorf("status code = %d, want 503", result.StatusCode)
	}

	if string(result.Body) != "Service Unavailable" {
		t.Errorf("body = %s, want 'Service Unavailable'", result.Body)
	}
}

func TestExecuteAbort(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	tests := []struct {
		name    string
		action  *config.Action
		wantTiming string
	}{
		{
			name: "before_response",
			action: &config.Action{
				Type:   "abort",
				Timing: "before_response",
			},
			wantTiming: "before_response",
		},
		{
			name: "default timing",
			action: &config.Action{
				Type: "abort",
			},
			wantTiming: "before_response",
		},
		{
			name: "after_headers",
			action: &config.Action{
				Type:   "abort",
				Timing: "after_headers",
			},
			wantTiming: "after_headers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := runner.ExecuteHTTP(context.Background(), tt.action, "test-rule", nil)

			if !result.ShouldAbort {
				t.Error("ShouldAbort = false, want true")
			}

			if result.AbortTiming != tt.wantTiming {
				t.Errorf("AbortTiming = %s, want %s", result.AbortTiming, tt.wantTiming)
			}
		})
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:abort"] != 3 {
		t.Errorf("abort injections = %d, want 3", snapshot.InjectionsTotal["test-rule:abort"])
	}
}

func TestExecuteThrottle(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:           "throttle",
		BytesPerSecond: 1024,
	}

	result := runner.ExecuteHTTP(context.Background(), action, "test-rule", nil)

	if result.ThrottleRate != 1024 {
		t.Errorf("ThrottleRate = %d, want 1024", result.ThrottleRate)
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:throttle"] != 1 {
		t.Errorf("throttle injection not recorded")
	}
}

func TestExecuteRandom(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type: "random",
		Choices: []config.Action{
			{
				Type:       "error",
				StatusCode: 500,
			},
			{
				Type:     "delay",
				Duration: "10ms",
			},
		},
	}

	executedActions := make(map[string]int)

	for i := 0; i < 20; i++ {
		collector.Reset()
		err := runner.Execute(context.Background(), action, "test-rule")
		if err != nil {
			t.Errorf("Execute() error = %v", err)
		}

		snapshot := collector.GetSnapshot()
		for label := range snapshot.InjectionsTotal {
			if label == "test-rule:error" {
				executedActions["error"]++
			} else if label == "test-rule:delay" {
				executedActions["delay"]++
			}
		}
	}

	if executedActions["error"] == 0 {
		t.Error("random never picked error action")
	}

	if executedActions["delay"] == 0 {
		t.Error("random never picked delay action")
	}

	total := executedActions["error"] + executedActions["delay"]
	if total != 20 {
		t.Errorf("total executions = %d, want 20", total)
	}
}

func TestExecuteRandomHTTP(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type: "random",
		Choices: []config.Action{
			{
				Type:       "error",
				StatusCode: 500,
			},
			{
				Type:   "abort",
				Timing: "before_response",
			},
		},
	}

	gotError := false
	gotAbort := false

	for i := 0; i < 20; i++ {
		result := runner.ExecuteHTTP(context.Background(), action, "test-rule", nil)

		if result.StatusCode == 500 {
			gotError = true
		}

		if result.ShouldAbort {
			gotAbort = true
		}

		if gotError && gotAbort {
			break
		}
	}

	if !gotError {
		t.Error("random never picked error action")
	}

	if !gotAbort {
		t.Error("random never picked abort action")
	}
}

func TestExecuteRandomNoChoices(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:    "random",
		Choices: []config.Action{},
	}

	err := runner.Execute(context.Background(), action, "test-rule")

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	snapshot := collector.GetSnapshot()

	if len(snapshot.InjectionsTotal) > 0 {
		t.Error("should not record any injections for empty choices")
	}
}

func TestExecuteUnknownAction(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type: "unknown",
	}

	err := runner.Execute(context.Background(), action, "test-rule")

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	snapshot := collector.GetSnapshot()

	if len(snapshot.InjectionsTotal) > 0 {
		t.Error("should not record injections for unknown action type")
	}
}

func TestThrottledReader(t *testing.T) {
	data := bytes.Repeat([]byte("a"), 1000)
	reader := bytes.NewReader(data)

	throttled := NewThrottledReader(reader, 100)

	start := time.Now()
	buf := make([]byte, 1000)
	n, err := io.ReadFull(throttled, buf)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("ReadFull() error = %v", err)
	}

	if n != 1000 {
		t.Errorf("read %d bytes, want 1000", n)
	}

	minDuration := 9 * time.Second
	if elapsed < minDuration {
		t.Errorf("throttle too fast: %v (expected at least %v)", elapsed, minDuration)
	}

	if !bytes.Equal(buf, data) {
		t.Error("throttled data does not match original")
	}
}

func TestThrottledReaderNoThrottle(t *testing.T) {
	data := bytes.Repeat([]byte("b"), 100)
	reader := bytes.NewReader(data)

	throttled := NewThrottledReader(reader, 0)

	start := time.Now()
	buf := make([]byte, 100)
	n, err := io.ReadFull(throttled, buf)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("ReadFull() error = %v", err)
	}

	if n != 100 {
		t.Errorf("read %d bytes, want 100", n)
	}

	if elapsed > 100*time.Millisecond {
		t.Errorf("unthrottled read too slow: %v", elapsed)
	}
}

func TestExecuteTimeout(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:     "timeout",
		Duration: "100ms",
	}

	start := time.Now()
	err := runner.Execute(context.Background(), action, "test-rule")
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	if elapsed < 100*time.Millisecond {
		t.Errorf("timeout too short: %v", elapsed)
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:timeout"] != 1 {
		t.Errorf("timeout injection not recorded")
	}
}

func TestExecuteCorrupt(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	action := &config.Action{
		Type:     "corrupt",
		Strategy: "invalid_json",
	}

	err := runner.Execute(context.Background(), action, "test-rule")

	if err != nil {
		t.Errorf("Execute() error = %v", err)
	}

	snapshot := collector.GetSnapshot()

	if snapshot.InjectionsTotal["test-rule:corrupt"] != 1 {
		t.Errorf("corrupt injection not recorded")
	}
}

func TestNew(t *testing.T) {
	collector := metrics.New()
	runner := New(collector)

	if runner == nil {
		t.Fatal("New() returned nil")
	}

	if runner.collector != collector {
		t.Error("collector not set correctly")
	}

	if runner.rng == nil {
		t.Error("rng not initialized")
	}
}
