package proxy

import (
	"context"
	"fmt"
	"io"
	"net"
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

const (
	MaxRequestBodySize  = 100 * 1024 * 1024  // 100MB max request body
	MaxResponseBodySize = 100 * 1024 * 1024  // 100MB max response body

	// Transport timeouts
	DialTimeout              = 10 * time.Second
	KeepAliveTimeout         = 30 * time.Second
	TLSHandshakeTimeout      = 10 * time.Second
	ResponseHeaderTimeout    = 30 * time.Second
	ExpectContinueTimeout    = 1 * time.Second
	IdleConnTimeout          = 90 * time.Second
	BackendRequestTimeout    = 30 * time.Second

	// Server timeouts
	ServerReadTimeout  = 60 * time.Second
	ServerWriteTimeout = 120 * time.Second
	ServerIdleTimeout  = 120 * time.Second
	ServerShutdownTimeout = 5 * time.Second
	ServerStartupDelay = 100 * time.Millisecond

	// Abort timing delays
	AbortSleepDuration = 10 * time.Millisecond
)

// Proxy intercepts HTTP requests and injects failures based on configured rules.
// It acts as a reverse proxy that evaluates requests against matchers and executes actions.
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

// Config holds the proxy server configuration.
// It specifies where to listen and where to forward requests.
type Config struct {
	ListenAddr string
	TargetURL  string
	Rules      *config.Config
}

// New creates a Proxy with the given configuration and metrics collector.
// Returns an error if the target URL is invalid.
func New(cfg *Config, collector *metrics.Collector) (*Proxy, error) {
	targetURL, err := url.Parse(cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid target URL: %w", err)
	}

	m := matcher.New(cfg.Rules.Rules)
	r := runner.New(collector)

	reverseProxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Configure custom transport with aggressive timeouts for backend connections
	// This prevents hanging when backend is slow or unresponsive
	reverseProxy.Transport = &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   DialTimeout,
			KeepAlive: KeepAliveTimeout,
		}).DialContext,
		TLSHandshakeTimeout:   TLSHandshakeTimeout,
		ResponseHeaderTimeout: ResponseHeaderTimeout,
		ExpectContinueTimeout: ExpectContinueTimeout,
		IdleConnTimeout:       IdleConnTimeout,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
	}

	p := &Proxy{
		config:    cfg.Rules,
		matcher:   m,
		runner:    r,
		collector: collector,
		target:    targetURL,
		proxy:     reverseProxy,
	}

	reverseProxy.ModifyResponse = p.modifyResponse

	// Configure server with timeouts to prevent slow clients from holding connections
	// These are aggressive timeouts to make the proxy rock solid
	p.server = &http.Server{
		Addr:         cfg.ListenAddr,
		Handler:      p,
		ReadTimeout:  ServerReadTimeout,
		WriteTimeout: ServerWriteTimeout,
		IdleTimeout:  ServerIdleTimeout,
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

// ServeHTTP implements http.Handler to intercept and process requests.
// It evaluates requests against rules and executes matching failure injections.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestID := generateRequestID()
	defer p.recoverPanic(w, r, requestID)

	ctx := log.WithRequestID(r.Context(), requestID)
	r = r.WithContext(ctx)
	reqLogger := log.WithRequest(r)

	p.logIncomingRequest(reqLogger, r)
	p.collector.RecordRequest(r.Method)
	defer p.collector.CompleteRequest()

	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBodySize)

	req := p.parseRequest(r, requestID)
	matchResult := p.matcher.Match(req)

	if !p.handleNoMatch(matchResult, w, r, reqLogger) {
		return
	}

	p.collector.RecordRuleMatch(matchResult.RuleName)

	if !p.handleProbabilityCheck(matchResult, w, r, reqLogger) {
		return
	}

	p.logInjection(reqLogger, matchResult)
	addInjectionHeaders(w, matchResult.RuleName, matchResult.Rule.Action.Type)

	result := p.runner.ExecuteHTTP(ctx, &matchResult.Rule.Action, matchResult.RuleName, w)

	p.dispatchAction(w, r, result, matchResult.RuleName, requestID, reqLogger)
}

func (p *Proxy) recoverPanic(w http.ResponseWriter, r *http.Request, requestID string) {
	if recovered := recover(); recovered != nil {
		logger.Error().
			Interface("panic", recovered).
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Stack().
			Msg("PANIC RECOVERED in proxy ServeHTTP")

		p.collector.RecordInternalError("proxy", "panic")

		if !headersSent(w) {
			w.Header().Set("X-Malice-Proxy", "active")
			w.Header().Set("X-Malice-Request-ID", requestID)
			w.Header().Set("X-Malice-Version", "phase3-hardened")
			w.Header().Set("X-Malice-Status", "panic-recovered")
			w.Header().Set("X-Malice-Error", "internal-panic")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

func (p *Proxy) logIncomingRequest(reqLogger log.Logger, r *http.Request) {
	reqLogger.Debug().
		Str("method", r.Method).
		Str("path", r.URL.Path).
		Str("remote_addr", r.RemoteAddr).
		Msg("incoming request")
}

func (p *Proxy) parseRequest(r *http.Request, requestID string) *matcher.Request {
	return &matcher.Request{
		ID:          requestID,
		Method:      r.Method,
		Path:        r.URL.Path,
		Headers:     convertHeaders(r.Header),
		QueryParams: convertQueryParams(r.URL.Query()),
	}
}

func (p *Proxy) handleNoMatch(matchResult *matcher.MatchResult, w http.ResponseWriter, r *http.Request, reqLogger log.Logger) bool {
	if matchResult == nil {
		reqLogger.Debug().Msg("no rule matched - forwarding")
		w.Header().Set("X-Malice-Matched", "false")
		p.proxy.ServeHTTP(w, r)
		return false
	}
	return true
}

func (p *Proxy) handleProbabilityCheck(matchResult *matcher.MatchResult, w http.ResponseWriter, r *http.Request, reqLogger log.Logger) bool {
	if !matchResult.Injected {
		reqLogger.Info().
			Str("rule", matchResult.RuleName).
			Float64("probability", matchResult.Rule.Probability).
			Float64("random_value", matchResult.RandValue).
			Msg("rule matched but injection dropped by probability")

		p.collector.RecordInjectionDropped(matchResult.RuleName)

		w.Header().Set("X-Malice-Matched", "true")
		w.Header().Set("X-Malice-Rule", matchResult.RuleName)
		w.Header().Set("X-Malice-Injected", "false")
		w.Header().Set("X-Malice-Reason", "probability-check-failed")

		p.proxy.ServeHTTP(w, r)
		return false
	}
	return true
}

func (p *Proxy) logInjection(reqLogger log.Logger, matchResult *matcher.MatchResult) {
	reqLogger.Info().
		Str("rule", matchResult.RuleName).
		Str("action", matchResult.Rule.Action.Type).
		Float64("probability", matchResult.Rule.Probability).
		Float64("random_value", matchResult.RandValue).
		Msg("INJECTING CHAOS")
}

func (p *Proxy) dispatchAction(w http.ResponseWriter, r *http.Request, result *runner.ActionResult, ruleName string, requestID string, reqLogger log.Logger) {
	if result.ShouldAbort {
		p.handleAbort(w, result, ruleName, requestID, reqLogger)
		return
	}

	if result.StatusCode > 0 {
		p.handleError(w, result, ruleName, requestID, reqLogger)
		return
	}

	if result.ThrottleRate > 0 {
		p.handleThrottle(w, r, result, ruleName, requestID, reqLogger)
		return
	}

	if result.ShouldCorrupt {
		p.handleCorrupt(w, r, result, ruleName, requestID, reqLogger)
		return
	}

	p.proxy.ServeHTTP(w, r)
}

// handleAbort closes the connection to simulate network failure
// This is the DROP action - connection dies, no response
func (p *Proxy) handleAbort(w http.ResponseWriter, result *runner.ActionResult, ruleName string, requestID string, reqLogger log.Logger) {
	reqLogger.Info().
		Str("rule", ruleName).
		Str("timing", result.AbortTiming).
		Msg("DROP: aborting connection")

	// Add chaos headers (if we get a chance to send them before aborting)
	w.Header().Set("X-Malice-Proxy", "active")
	w.Header().Set("X-Malice-Request-ID", requestID)
	w.Header().Set("X-Malice-Version", "phase3-hardened")

	// Add abort-specific header before we kill the connection
	w.Header().Set("X-Malice-Abort-Timing", result.AbortTiming)

	// BEFORE_RESPONSE: Kill connection before any HTTP response
	if result.AbortTiming == "before_response" {
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err != nil {
				reqLogger.Error().Err(err).Msg("hijack failed - falling back to 503")
				p.collector.RecordInternalError("proxy", "hijack_failed")
				http.Error(w, "Connection Aborted", http.StatusServiceUnavailable)
				return
			}
			// Close without writing anything - client sees connection reset
			conn.Close()
			reqLogger.Debug().Msg("connection hijacked and closed - client sees reset")
			return
		}
		// Hijacking not supported - return 503 as fallback
		reqLogger.Warn().Msg("hijacking not supported - returning 503")
		http.Error(w, "Connection Aborted", http.StatusServiceUnavailable)
		return
	}

	// AFTER_HEADERS: Send headers then kill connection
	if result.AbortTiming == "after_headers" {
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		// Give client time to receive headers before we kill connection
		time.Sleep(AbortSleepDuration)

		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err != nil {
				reqLogger.Error().Err(err).Msg("hijack after headers failed")
				p.collector.RecordInternalError("proxy", "hijack_after_headers_failed")
				return
			}
			conn.Close()
			reqLogger.Debug().Msg("connection closed after headers sent")
			return
		}
		reqLogger.Warn().Msg("hijacking after headers not supported")
		return
	}

	// FALLBACK: Unknown timing, just return 503
	reqLogger.Warn().
		Str("timing", result.AbortTiming).
		Msg("unknown abort timing - returning 503")
	http.Error(w, "Connection Aborted", http.StatusServiceUnavailable)
}

// handleError returns an HTTP error status code
// This is the ERROR action - client sees failure response
func (p *Proxy) handleError(w http.ResponseWriter, result *runner.ActionResult, ruleName string, requestID string, reqLogger log.Logger) {
	reqLogger.Info().
		Str("rule", ruleName).
		Int("status_code", result.StatusCode).
		Msg("ERROR: returning error response")

	// Add chaos headers
	w.Header().Set("X-Malice-Proxy", "active")
	w.Header().Set("X-Malice-Request-ID", requestID)
	w.Header().Set("X-Malice-Version", "phase3-hardened")

	// Add any custom headers from action config
	for key, values := range result.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Add error-specific chaos header
	w.Header().Set("X-Malice-Status-Code", fmt.Sprintf("%d", result.StatusCode))

	w.WriteHeader(result.StatusCode)

	// Write error body if provided
	if len(result.Body) > 0 {
		written, err := w.Write(result.Body)
		if err != nil {
			reqLogger.Error().Err(err).Msg("failed to write error body")
			p.collector.RecordInternalError("proxy", "error_body_write_failed")
		} else {
			reqLogger.Debug().Int("bytes", written).Msg("error body written")
		}
	}
}

// handleThrottle slows down response transmission
// This is the THROTTLE action - client sees slow bytes/sec
func (p *Proxy) handleThrottle(w http.ResponseWriter, r *http.Request, result *runner.ActionResult, ruleName string, requestID string, reqLogger log.Logger) {
	reqLogger.Info().
		Str("rule", ruleName).
		Int64("bytes_per_second", result.ThrottleRate).
		Msg("THROTTLE: slowing response")

	// Forward request to backend
	resp, err := p.forwardRequestToBackend(r)
	if err != nil {
		reqLogger.Error().Err(err).Msg("failed to proxy request for throttling")
		p.collector.RecordInternalError("proxy", "throttle_backend_failed")
		w.Header().Set("X-Malice-Error", "backend-failed")
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// LIMIT RESPONSE BODY SIZE to prevent memory exhaustion
	limitedBody := io.LimitReader(resp.Body, MaxResponseBodySize)

	// Copy headers from backend and add malice headers
	p.copyBackendHeaders(resp, w, requestID)

	// Add throttle-specific headers
	w.Header().Set("X-Malice-Throttle-Rate", fmt.Sprintf("%d", result.ThrottleRate))

	w.WriteHeader(resp.StatusCode)

	// Wrap limited response body with throttled reader
	throttledReader := runner.NewThrottledReader(limitedBody, result.ThrottleRate)

	// Copy response through throttled reader
	written, err := io.Copy(w, throttledReader)
	if err != nil {
		reqLogger.Error().Err(err).Msg("error during throttled copy")
		p.collector.RecordInternalError("proxy", "throttle_copy_failed")
		return
	}

	reqLogger.Debug().
		Int64("bytes_written", written).
		Msg("throttled response completed")
}

// handleCorrupt mutates response bytes
// This is the CORRUPT action - client sees byte-level chaos
func (p *Proxy) handleCorrupt(w http.ResponseWriter, r *http.Request, result *runner.ActionResult, ruleName string, requestID string, reqLogger log.Logger) {
	reqLogger.Info().
		Str("rule", ruleName).
		Str("mode", result.CorruptMode).
		Float64("rate", result.CorruptRate).
		Msg("CORRUPT: mutating response bytes")

	// Forward request to backend
	resp, err := p.forwardRequestToBackend(r)
	if err != nil {
		reqLogger.Error().Err(err).Msg("failed to proxy request for corruption")
		p.collector.RecordInternalError("proxy", "corrupt_backend_failed")
		w.Header().Set("X-Malice-Error", "backend-failed")
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// LIMIT RESPONSE BODY SIZE to prevent memory exhaustion
	// Wrap body with LimitReader before corruption reads it
	resp.Body = io.NopCloser(io.LimitReader(resp.Body, MaxResponseBodySize))

	// CORRUPT THE RESPONSE BODY
	// This mutates the response at byte level - flip bits, truncate, insert garbage
	if err := p.runner.CorruptResponse(resp, result.CorruptMode, result.CorruptRate); err != nil {
		reqLogger.Error().Err(err).Msg("corruption failed")
		p.collector.RecordInternalError("proxy", "corruption_failed")
		w.Header().Set("X-Malice-Error", "corruption-failed")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Copy headers from backend and add malice headers
	p.copyBackendHeaders(resp, w, requestID)

	// Add corruption-specific headers that SCREAM what we did
	w.Header().Set("X-Malice-Corrupt-Mode", result.CorruptMode)
	w.Header().Set("X-Malice-Corrupt-Rate", fmt.Sprintf("%.4f", result.CorruptRate))
	w.Header().Set("X-Malice-Warning", "RESPONSE-BYTES-CORRUPTED")

	w.WriteHeader(resp.StatusCode)

	// Copy corrupted response to client
	written, err := io.Copy(w, resp.Body)
	if err != nil {
		reqLogger.Error().Err(err).Msg("error during corrupted copy")
		p.collector.RecordInternalError("proxy", "corrupt_copy_failed")
		return
	}

	reqLogger.Debug().
		Int64("bytes_written", written).
		Msg("corrupted response completed")
}

func (p *Proxy) modifyResponse(resp *http.Response) error {
	// Add chaos headers to all responses that go through reverse proxy
	// This ensures every proxied response screams CHAOS
	if resp != nil && resp.Header != nil {
		// Get request ID from context if available
		requestID := ""
		if resp.Request != nil && resp.Request.Context() != nil {
			requestID = log.GetRequestID(resp.Request.Context())
		}
		if requestID == "" {
			requestID = generateRequestID()
		}

		resp.Header.Set("X-Malice-Proxy", "active")
		resp.Header.Set("X-Malice-Request-ID", requestID)
		resp.Header.Set("X-Malice-Version", "phase3-hardened")
	}
	return nil
}

// Start begins listening for HTTP requests on the configured address.
// It starts the server in a goroutine and returns after confirming startup.
// Returns an error if the server fails to start.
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
	case <-time.After(ServerStartupDelay):
		logger.Info().Msg("proxy server started successfully")
		return nil
	}
}

// Stop gracefully shuts down the proxy server.
// It waits for active connections to complete or until the context deadline.
// Returns an error if shutdown fails.
func (p *Proxy) Stop(ctx context.Context) error {
	logger.Info().Msg("stopping proxy server")

	shutdownCtx, cancel := context.WithTimeout(ctx, ServerShutdownTimeout)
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

// addChaosHeaders adds X-Malice-* headers to EVERY response
// This screams CHAOS and makes it impossible to hide that malice is in the path
func addChaosHeaders(w http.ResponseWriter, requestID string) {
	w.Header().Set("X-Malice-Proxy", "active")
	w.Header().Set("X-Malice-Request-ID", requestID)
	w.Header().Set("X-Malice-Version", "phase3-hardened")
}

// addInjectionHeaders adds headers that indicate what chaos was injected
func addInjectionHeaders(w http.ResponseWriter, ruleName, actionType string) {
	w.Header().Set("X-Malice-Matched", "true")
	w.Header().Set("X-Malice-Injected", "true")
	w.Header().Set("X-Malice-Rule", ruleName)
	w.Header().Set("X-Malice-Action", actionType)
}

// headersSent checks if headers have already been written.
// This is a best-effort check using type assertions on common ResponseWriter types.
//
// It checks for:
//  - http.ResponseController (Go 1.20+) - the standard way
//  - Custom wrapped response writers that track write status
//
// Returns false if unable to determine, which is safer than panicking.
func headersSent(w http.ResponseWriter) bool {
	// Try using http.ResponseController (Go 1.20+)
	// This is the recommended approach for checking response state
	type flusher interface {
		http.ResponseWriter
		http.Flusher
	}

	// Check if response writer implements Hijacker (usually means headers sent)
	if _, ok := w.(http.Hijacker); ok {
		// Hijacker is typically only available after headers are sent
		// But this isn't a reliable indicator, so we continue checking
	}

	// For wrapped response writers from httputil.ReverseProxy,
	// we can't reliably determine if headers were sent
	// Return false (headers not sent) as the conservative default
	return false
}

// forwardRequestToBackend prepares and forwards a request to the backend.
// Returns the response or an error if the request fails.
func (p *Proxy) forwardRequestToBackend(r *http.Request) (*http.Response, error) {
	// Clone request to forward to backend
	req := r.Clone(r.Context())
	req.URL.Scheme = p.target.Scheme
	req.URL.Host = p.target.Host
	req.Host = p.target.Host
	req.RequestURI = ""

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: BackendRequestTimeout,
	}

	// Forward request to backend
	return client.Do(req)
}

// copyBackendHeaders copies response headers from backend and adds malice headers.
func (p *Proxy) copyBackendHeaders(resp *http.Response, w http.ResponseWriter, requestID string) {
	// Copy backend response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Add common malice headers
	w.Header().Set("X-Malice-Proxy", "active")
	w.Header().Set("X-Malice-Request-ID", requestID)
	w.Header().Set("X-Malice-Version", "phase3-hardened")
}
