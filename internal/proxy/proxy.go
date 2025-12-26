package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/log"
	"github.com/johanforsgren/malice/internal/matcher"
	"github.com/johanforsgren/malice/internal/metrics"
	"github.com/johanforsgren/malice/internal/runner"
)

var logger = log.With(log.ComponentProxy)

type Proxy struct {
	config    *config.Config
	matcher   *matcher.Matcher
	runner    *runner.Runner
	collector *metrics.Collector
	target    *url.URL
	proxy     *httputil.ReverseProxy
	server    *http.Server
	mu        sync.RWMutex
}

type Config struct {
	ListenAddr string
	TargetURL  string
	Rules      *config.Config
}

func New(cfg *Config, collector *metrics.Collector) (*Proxy, error) {
	targetURL, err := url.Parse(cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid target URL: %w", err)
	}

	m := matcher.New(cfg.Rules.Rules)
	r := runner.New(collector)

	reverseProxy := httputil.NewSingleHostReverseProxy(targetURL)

	p := &Proxy{
		config:    cfg.Rules,
		matcher:   m,
		runner:    r,
		collector: collector,
		target:    targetURL,
		proxy:     reverseProxy,
	}

	reverseProxy.ModifyResponse = p.modifyResponse

	p.server = &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: p,
	}

	collector.RulesLoaded.Set(int64(len(cfg.Rules.Rules)))

	enabledCount := int64(0)
	for _, rule := range cfg.Rules.Rules {
		if rule.Enabled {
			enabledCount++
		}
	}
	collector.RulesEnabled.Set(enabledCount)

	return p, nil
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestID := generateRequestID()
	ctx := log.WithRequestID(r.Context(), requestID)
	r = r.WithContext(ctx)

	reqLogger := log.WithRequest(r)

	reqLogger.Debug().
		Str("method", r.Method).
		Str("path", r.URL.Path).
		Str("remote_addr", r.RemoteAddr).
		Msg("incoming request")

	p.collector.RecordRequest(r.Method)
	defer p.collector.CompleteRequest()

	req := &matcher.Request{
		ID:          requestID,
		Method:      r.Method,
		Path:        r.URL.Path,
		Headers:     convertHeaders(r.Header),
		QueryParams: convertQueryParams(r.URL.Query()),
	}

	matchResult := p.matcher.Match(req)

	if matchResult == nil {
		reqLogger.Debug().Msg("no rule matched")
		p.proxy.ServeHTTP(w, r)
		return
	}

	p.collector.RecordRuleMatch(matchResult.RuleName)

	if !matchResult.Injected {
		reqLogger.Info().
			Str("rule", matchResult.RuleName).
			Msg("rule matched but injection dropped by probability")
		p.collector.RecordInjectionDropped(matchResult.RuleName)
		p.proxy.ServeHTTP(w, r)
		return
	}

	reqLogger.Info().
		Str("rule", matchResult.RuleName).
		Str("action", matchResult.Rule.Action.Type).
		Msg("injecting failure")

	result := p.runner.ExecuteHTTP(ctx, &matchResult.Rule.Action, matchResult.RuleName, w)

	if result.ShouldAbort {
		p.handleAbort(w, result, reqLogger)
		return
	}

	if result.StatusCode > 0 {
		p.handleError(w, result, reqLogger)
		return
	}

	if result.ThrottleRate > 0 {
		p.handleThrottle(w, r, result, reqLogger)
		return
	}

	if result.ShouldCorrupt {
		p.handleCorrupt(w, r, result, reqLogger)
		return
	}

	p.proxy.ServeHTTP(w, r)
}

func (p *Proxy) handleAbort(w http.ResponseWriter, result *runner.ActionResult, reqLogger log.Logger) {
	reqLogger.Info().
		Str("timing", result.AbortTiming).
		Msg("aborting connection")

	if result.AbortTiming == "before_response" {
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err != nil {
				reqLogger.Error().Err(err).Msg("failed to hijack connection")
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			conn.Close()
			return
		}
	}

	if result.AbortTiming == "after_headers" {
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err != nil {
				reqLogger.Error().Err(err).Msg("failed to hijack connection")
				return
			}
			conn.Close()
			return
		}
	}

	w.WriteHeader(http.StatusServiceUnavailable)
}

func (p *Proxy) handleError(w http.ResponseWriter, result *runner.ActionResult, reqLogger log.Logger) {
	reqLogger.Info().
		Int("status_code", result.StatusCode).
		Msg("returning error response")

	for key, values := range result.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(result.StatusCode)

	if len(result.Body) > 0 {
		w.Write(result.Body)
	}
}

func (p *Proxy) handleThrottle(w http.ResponseWriter, r *http.Request, result *runner.ActionResult, reqLogger log.Logger) {
	reqLogger.Info().
		Int64("bytes_per_second", result.ThrottleRate).
		Msg("throttling response")

	req := r.Clone(r.Context())
	req.URL.Scheme = p.target.Scheme
	req.URL.Host = p.target.Host
	req.Host = p.target.Host
	req.RequestURI = ""

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		reqLogger.Error().Err(err).Msg("failed to proxy request")
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	throttledReader := runner.NewThrottledReader(resp.Body, result.ThrottleRate)

	written, err := io.Copy(w, throttledReader)
	if err != nil {
		reqLogger.Error().Err(err).Msg("error during throttled copy")
		p.collector.RecordInternalError("proxy", "throttle_error")
		return
	}

	reqLogger.Debug().
		Int64("bytes_written", written).
		Msg("throttled response completed")
}

func (p *Proxy) handleCorrupt(w http.ResponseWriter, r *http.Request, result *runner.ActionResult, reqLogger log.Logger) {
	reqLogger.Info().
		Str("mode", result.CorruptMode).
		Float64("rate", result.CorruptRate).
		Msg("corrupting response")

	req := r.Clone(r.Context())
	req.URL.Scheme = p.target.Scheme
	req.URL.Host = p.target.Host
	req.Host = p.target.Host
	req.RequestURI = ""

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		reqLogger.Error().Err(err).Msg("failed to proxy request for corruption")
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if err := p.runner.CorruptResponse(resp, result.CorruptMode, result.CorruptRate); err != nil {
		reqLogger.Error().Err(err).Msg("failed to corrupt response")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	written, err := io.Copy(w, resp.Body)
	if err != nil {
		reqLogger.Error().Err(err).Msg("error during corrupted copy")
		p.collector.RecordInternalError("proxy", "corrupt_error")
		return
	}

	reqLogger.Debug().
		Int64("bytes_written", written).
		Msg("corrupted response completed")
}

func (p *Proxy) modifyResponse(resp *http.Response) error {
	return nil
}

func (p *Proxy) Start(ctx context.Context) error {
	logger.Info().
		Str("listen_addr", p.server.Addr).
		Str("target_url", p.target.String()).
		Int("rules", len(p.config.Rules)).
		Msg("starting proxy server")

	errChan := make(chan error, 1)

	go func() {
		if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		return fmt.Errorf("failed to start server: %w", err)
	case <-time.After(100 * time.Millisecond):
		logger.Info().Msg("proxy server started successfully")
		return nil
	}
}

func (p *Proxy) Stop(ctx context.Context) error {
	logger.Info().Msg("stopping proxy server")

	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := p.server.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("error during shutdown")
		return err
	}

	logger.Info().Msg("proxy server stopped")
	return nil
}

func generateRequestID() string {
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

func convertHeaders(h http.Header) map[string]string {
	result := make(map[string]string)
	for key, values := range h {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result
}

func convertQueryParams(q url.Values) map[string]string {
	result := make(map[string]string)
	for key, values := range q {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result
}
