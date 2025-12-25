package runner

import (
	"context"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/log"
	"github.com/johanforsgren/malice/internal/metrics"
)

var logger = log.With(log.ComponentRunner)

type Runner struct {
	collector *metrics.Collector
	rng       *rand.Rand
}

func New(collector *metrics.Collector) *Runner {
	return &Runner{
		collector: collector,
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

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

type ActionResult struct {
	StatusCode    int
	Body          []byte
	Headers       http.Header
	ShouldAbort   bool
	AbortTiming   string
	ThrottleRate  int64
	CorruptChance float64
}

func (r *Runner) ExecuteHTTP(ctx context.Context, action *config.Action, ruleName string, w http.ResponseWriter) *ActionResult {
	result := &ActionResult{
		Headers: make(http.Header),
	}

	switch action.Type {
	case "delay":
		r.executeDelayHTTP(ctx, action, ruleName)
	case "error":
		r.executeErrorHTTP(action, ruleName, result)
	case "abort":
		r.executeAbortHTTP(action, ruleName, result)
	case "throttle":
		r.executeThrottleHTTP(action, ruleName, result)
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

type ThrottledReader struct {
	reader   io.Reader
	rate     int64
	lastRead time.Time
}

func NewThrottledReader(r io.Reader, bytesPerSecond int64) *ThrottledReader {
	return &ThrottledReader{
		reader:   r,
		rate:     bytesPerSecond,
		lastRead: time.Now(),
	}
}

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
