package runner

import (
	"context"
	"io"
	"math/rand"
	"net/http"
	"os"
	"syscall"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/log"
	"github.com/johanforsgren/malice/internal/metrics"
)

var logger = log.With(log.ComponentRunner)

// Runner executes failure injection actions with metrics collection.
// It handles various action types including delays, errors, throttling, and corruption.
type Runner struct {
	collector *metrics.Collector
	rng       *rand.Rand
}

// New creates a Runner with the given metrics collector.
// The runner uses a random source for probabilistic actions.
func New(collector *metrics.Collector) *Runner {
	return &Runner{
		collector: collector,
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Execute runs a failure injection action.
// Returns an error if the action execution fails.
// Context can be used for cancellation and timeouts.
func (r *Runner) Execute(ctx context.Context, action *config.Action, ruleName string) error {
	logger.Debug().
		Str("rule", ruleName).
		Str("action_type", action.Type).
		Msg("executing action")

	switch action.Type {
	case "delay":
		return r.executeDelay(ctx, action, ruleName)
	case "error":
		return r.executeError(action, ruleName)
	case "abort":
		return r.executeAbort(action, ruleName)
	case "throttle":
		return r.executeThrottle(action, ruleName)
	case "corrupt":
		return r.executeCorrupt(action, ruleName)
	case "timeout":
		return r.executeTimeout(ctx, action, ruleName)
	case "random":
		return r.executeRandom(ctx, action, ruleName)
	default:
		logger.Warn().
			Str("rule", ruleName).
			Str("action_type", action.Type).
			Msg("unknown action type")
		return nil
	}
}

// ActionResult contains the outcome of an HTTP-specific action execution.
// It carries information about errors, aborts, throttling, and corruption.
type ActionResult struct {
	StatusCode    int
	Body          []byte
	Headers       http.Header
	ShouldAbort   bool
	AbortTiming   string
	ThrottleRate  int64
	ShouldCorrupt bool
	CorruptMode   string
	CorruptRate   float64
}

// ExecuteHTTP runs HTTP-specific failure injections.
// Returns an ActionResult describing what should be done with the HTTP response.
// The ResponseWriter may be used to write headers or error responses.
func (r *Runner) ExecuteHTTP(ctx context.Context, action *config.Action, ruleName string, w http.ResponseWriter) *ActionResult {
	result := &ActionResult{
		Headers: make(http.Header),
	}

	switch action.Type {
	case "pass":
		r.executePassHTTP(action, ruleName)
	case "delay":
		r.executeDelayHTTP(ctx, action, ruleName)
	case "error":
		r.executeErrorHTTP(action, ruleName, result)
	case "abort", "drop":
		r.executeAbortHTTP(action, ruleName, result)
	case "throttle":
		r.executeThrottleHTTP(action, ruleName, result)
	case "corrupt":
		r.executeCorruptHTTP(action, ruleName, result)
	case "kill":
		r.executeKillHTTP(action, ruleName)
	case "random":
		r.executeRandomHTTP(ctx, action, ruleName, w, result)
	default:
		logger.Warn().
			Str("rule", ruleName).
			Str("action_type", action.Type).
			Msg("unknown action type")
	}

	return result
}

func (r *Runner) executeDelay(ctx context.Context, action *config.Action, ruleName string) error {
	duration, err := time.ParseDuration(action.Duration)
	if err != nil {
		logger.Error().
			Err(err).
			Str("rule", ruleName).
			Str("duration", action.Duration).
			Msg("failed to parse delay duration")
		return err
	}

	logger.Info().
		Str("rule", ruleName).
		Str("duration", duration.String()).
		Msg("injecting delay")

	r.collector.RecordInjection(ruleName, "delay")
	r.collector.RecordDelay(ruleName, int64(duration.Milliseconds()))

	select {
	case <-time.After(duration):
		logger.Debug().
			Str("rule", ruleName).
			Str("duration", duration.String()).
			Msg("delay completed")
	case <-ctx.Done():
		logger.Debug().
			Str("rule", ruleName).
			Msg("delay cancelled")
		return ctx.Err()
	}

	r.collector.CompleteInjection("delay")
	return nil
}

func (r *Runner) executePassHTTP(action *config.Action, ruleName string) {
	logger.Info().
		Str("rule", ruleName).
		Msg("pass action - request continues unchanged")

	r.collector.RecordInjection(ruleName, "pass")
}

func (r *Runner) executeDelayHTTP(ctx context.Context, action *config.Action, ruleName string) {
	r.executeDelay(ctx, action, ruleName)
}

func (r *Runner) executeError(action *config.Action, ruleName string) error {
	logger.Info().
		Str("rule", ruleName).
		Int("status_code", action.StatusCode).
		Msg("injecting error")

	r.collector.RecordInjection(ruleName, "error")
	r.collector.RecordError(ruleName, action.StatusCode)

	return nil
}

func (r *Runner) executeErrorHTTP(action *config.Action, ruleName string, result *ActionResult) {
	r.executeError(action, ruleName)

	result.StatusCode = action.StatusCode
	if action.Body != "" {
		result.Body = []byte(action.Body)
	}
}

func (r *Runner) executeAbort(action *config.Action, ruleName string) error {
	timing := action.Timing
	if timing == "" {
		timing = "before_response"
	}

	logger.Info().
		Str("rule", ruleName).
		Str("timing", timing).
		Msg("injecting abort")

	r.collector.RecordInjection(ruleName, "abort")
	r.collector.RecordAbort(ruleName, timing)

	return nil
}

func (r *Runner) executeAbortHTTP(action *config.Action, ruleName string, result *ActionResult) {
	r.executeAbort(action, ruleName)

	timing := action.Timing
	if timing == "" {
		timing = "before_response"
	}

	result.ShouldAbort = true
	result.AbortTiming = timing
}

func (r *Runner) executeThrottle(action *config.Action, ruleName string) error {
	logger.Info().
		Str("rule", ruleName).
		Int64("bytes_per_second", action.BytesPerSecond).
		Msg("injecting throttle")

	r.collector.RecordInjection(ruleName, "throttle")

	return nil
}

func (r *Runner) executeThrottleHTTP(action *config.Action, ruleName string, result *ActionResult) {
	r.executeThrottle(action, ruleName)

	result.ThrottleRate = action.BytesPerSecond
}

func (r *Runner) executeCorruptHTTP(action *config.Action, ruleName string, result *ActionResult) {
	mode := action.Mode
	if mode == "" {
		mode = "truncate"
	}

	rate := action.Rate
	if rate == 0 && mode != "truncate" {
		rate = 0.01
	}

	logger.Info().
		Str("rule", ruleName).
		Str("mode", mode).
		Float64("rate", rate).
		Msg("injecting corruption")

	r.collector.RecordInjection(ruleName, "corrupt")

	result.ShouldCorrupt = true
	result.CorruptMode = mode
	result.CorruptRate = rate
}

func (r *Runner) executeCorrupt(action *config.Action, ruleName string) error {
	strategy := action.Strategy
	if strategy == "" {
		strategy = "truncate"
	}

	logger.Info().
		Str("rule", ruleName).
		Str("strategy", strategy).
		Msg("injecting corruption")

	r.collector.RecordInjection(ruleName, "corrupt")

	return nil
}

func (r *Runner) executeTimeout(ctx context.Context, action *config.Action, ruleName string) error {
	duration, err := time.ParseDuration(action.Duration)
	if err != nil {
		logger.Error().
			Err(err).
			Str("rule", ruleName).
			Str("duration", action.Duration).
			Msg("failed to parse timeout duration")
		return err
	}

	logger.Info().
		Str("rule", ruleName).
		Str("duration", duration.String()).
		Msg("injecting timeout")

	r.collector.RecordInjection(ruleName, "timeout")

	select {
	case <-time.After(duration):
		logger.Debug().
			Str("rule", ruleName).
			Msg("timeout completed - would cancel context here")
	case <-ctx.Done():
		logger.Debug().
			Str("rule", ruleName).
			Msg("timeout cancelled")
		return ctx.Err()
	}

	return nil
}

func (r *Runner) executeRandom(ctx context.Context, action *config.Action, ruleName string) error {
	if len(action.Choices) == 0 {
		logger.Warn().
			Str("rule", ruleName).
			Msg("random action has no choices")
		return nil
	}

	choice := action.Choices[r.rng.Intn(len(action.Choices))]

	logger.Debug().
		Str("rule", ruleName).
		Str("chosen_action", choice.Type).
		Msg("random action selected")

	return r.Execute(ctx, &choice, ruleName)
}

func (r *Runner) executeRandomHTTP(ctx context.Context, action *config.Action, ruleName string, w http.ResponseWriter, result *ActionResult) {
	if len(action.Choices) == 0 {
		logger.Warn().
			Str("rule", ruleName).
			Msg("random action has no choices")
		return
	}

	choice := action.Choices[r.rng.Intn(len(action.Choices))]

	logger.Debug().
		Str("rule", ruleName).
		Str("chosen_action", choice.Type).
		Msg("random action selected")

	chosenResult := r.ExecuteHTTP(ctx, &choice, ruleName, w)
	*result = *chosenResult
}

// ThrottledReader wraps an io.Reader to limit read throughput.
// It enforces a maximum bytes-per-second rate for bandwidth throttling.
type ThrottledReader struct {
	reader   io.Reader
	rate     int64
	lastRead time.Time
}

// NewThrottledReader creates a reader that limits throughput to bytesPerSecond.
// If bytesPerSecond is 0 or negative, no throttling is applied.
func NewThrottledReader(r io.Reader, bytesPerSecond int64) *ThrottledReader {
	return &ThrottledReader{
		reader:   r,
		rate:     bytesPerSecond,
		lastRead: time.Now(),
	}
}

// Read implements io.Reader with rate limiting.
// It delays reads to maintain the configured bytes-per-second rate.
//
// Throttling algorithm:
//  1. Calculate elapsed time since last read
//  2. Determine max bytes allowed based on rate and elapsed time
//  3. Limit read size to max allowed bytes (minimum 1 byte)
//  4. Perform the actual read
//  5. Calculate required delay: bytesRead / bytesPerSecond
//  6. Sleep for the delay duration to enforce the rate limit
//
// Example: With rate=1024 bytes/sec and reading 512 bytes:
//   - delay = 512 / 1024 * 1s = 0.5s
//   - This ensures average throughput stays at 1024 bytes/sec
func (tr *ThrottledReader) Read(p []byte) (int, error) {
	if tr.rate <= 0 {
		return tr.reader.Read(p)
	}

	now := time.Now()
	elapsed := now.Sub(tr.lastRead)

	maxBytes := int64(float64(tr.rate) * elapsed.Seconds())
	if maxBytes < 1 {
		maxBytes = 1
	}

	readSize := len(p)
	if int64(readSize) > maxBytes {
		readSize = int(maxBytes)
	}

	n, err := tr.reader.Read(p[:readSize])
	tr.lastRead = now

	if n > 0 {
		delay := time.Duration(float64(n) / float64(tr.rate) * float64(time.Second))
		if delay > 0 {
			time.Sleep(delay)
		}
	}

	return n, err
}

func (r *Runner) executeKillHTTP(action *config.Action, ruleName string) {
	exitCode := action.ExitCode
	if exitCode < 1 || exitCode > 255 {
		exitCode = 1
	}

	gracePeriod := 5 * time.Second
	if action.GracePeriod != "" {
		if parsed, err := time.ParseDuration(action.GracePeriod); err == nil {
			gracePeriod = parsed
		}
	}

	logger.Fatal().
		Str("rule", ruleName).
		Int("exit_code", exitCode).
		Dur("grace_period", gracePeriod).
		Msg("kill action triggered - terminating process")

	r.collector.RecordInjection(ruleName, "kill")

	go func() {
		time.Sleep(gracePeriod)
		logger.Fatal().
			Int("exit_code", exitCode).
			Msg("grace period expired - hard exit")
		os.Exit(exitCode)
	}()

	syscall.Kill(os.Getpid(), syscall.SIGTERM)
}
