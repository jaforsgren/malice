package proxy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/johanforsgren/malice/internal/config"
	"github.com/johanforsgren/malice/internal/metrics"
)

func TestNew(t *testing.T) {
	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":8080",
		TargetURL:  "http://localhost:9000",
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "test-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:     "delay",
						Duration: "100ms",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if proxy == nil {
		t.Fatal("New() returned nil")
	}

	if proxy.target.String() != "http://localhost:9000" {
		t.Errorf("target URL = %s, want http://localhost:9000", proxy.target.String())
	}

	snapshot := collector.GetSnapshot()
	if snapshot.RulesLoaded != 1 {
		t.Errorf("rules loaded = %d, want 1", snapshot.RulesLoaded)
	}

	if snapshot.RulesEnabled != 1 {
		t.Errorf("rules enabled = %d, want 1", snapshot.RulesEnabled)
	}
}

func TestNewInvalidTarget(t *testing.T) {
	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":8080",
		TargetURL:  "://invalid",
		Rules: &config.Config{
			Version: "v1",
			Rules:   []config.Rule{},
		},
	}

	_, err := New(cfg, collector)
	if err == nil {
		t.Error("New() expected error for invalid URL")
	}
}

func TestProxyNoMatch(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("backend response"))
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "test-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:     "delay",
						Duration: "100ms",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/other/path", nil)
	w := httptest.NewRecorder()

	proxy.ServeHTTP(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status code = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	if string(body) != "backend response" {
		t.Errorf("body = %s, want 'backend response'", body)
	}

	snapshot := collector.GetSnapshot()
	if snapshot.TotalRequests() != 1 {
		t.Errorf("total requests = %d, want 1", snapshot.TotalRequests())
	}

	if snapshot.TotalMatches() != 0 {
		t.Errorf("total matches = %d, want 0", snapshot.TotalMatches())
	}
}

func TestProxyDelayAction(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("backend response"))
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "delay-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:     "delay",
						Duration: "100ms",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	start := time.Now()
	proxy.ServeHTTP(w, req)
	elapsed := time.Since(start)

	if elapsed < 100*time.Millisecond {
		t.Errorf("delay too short: %v", elapsed)
	}

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status code = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	snapshot := collector.GetSnapshot()
	if snapshot.InjectionsTotal["delay-rule:delay"] != 1 {
		t.Error("delay injection not recorded")
	}
}

func TestProxyErrorAction(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend should not be called")
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "error-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:       "error",
						StatusCode: 503,
						Body:       "Service Unavailable",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	proxy.ServeHTTP(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 503 {
		t.Errorf("status code = %d, want 503", resp.StatusCode)
	}

	if string(body) != "Service Unavailable" {
		t.Errorf("body = %s, want 'Service Unavailable'", body)
	}

	snapshot := collector.GetSnapshot()
	if snapshot.InjectionsTotal["error-rule:error"] != 1 {
		t.Error("error injection not recorded")
	}
}

func TestProxyAbortAction(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("backend should not be called for abort")
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "abort-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:   "abort",
						Timing: "before_response",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	proxy.ServeHTTP(w, req)

	snapshot := collector.GetSnapshot()
	if snapshot.InjectionsTotal["abort-rule:abort"] != 1 {
		t.Error("abort injection not recorded")
	}
}

func TestProxyProbabilityDrop(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "prob-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/*"},
					},
					Probability: 0.0,
					Action: config.Action{
						Type:       "error",
						StatusCode: 500,
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	w := httptest.NewRecorder()

	proxy.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status code = %d, want %d (probability should drop)", resp.StatusCode, http.StatusOK)
	}

	snapshot := collector.GetSnapshot()
	if snapshot.TotalMatches() == 0 {
		t.Error("rule should have matched")
	}

	if snapshot.TotalDropped() != 1 {
		t.Errorf("dropped count = %d, want 1", snapshot.TotalDropped())
	}

	if snapshot.TotalInjections() != 0 {
		t.Errorf("injections = %d, want 0", snapshot.TotalInjections())
	}
}

func TestProxyStartStop(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: "127.0.0.1:18888",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules:   []config.Rule{},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()

	if err := proxy.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	resp, err := http.Get("http://127.0.0.1:18888/test")
	if err != nil {
		t.Fatalf("GET request error = %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status code = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	if err := proxy.Stop(ctx); err != nil {
		t.Errorf("Stop() error = %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	_, err = http.Get("http://127.0.0.1:18888/test")
	if err == nil {
		t.Error("expected error after stop, got nil")
	}
}

func TestProxyMultipleRules(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	collector := metrics.New()

	cfg := &Config{
		ListenAddr: ":0",
		TargetURL:  backend.URL,
		Rules: &config.Config{
			Version: "v1",
			Rules: []config.Rule{
				{
					Name:    "error-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/error"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:       "error",
						StatusCode: 500,
					},
				},
				{
					Name:    "delay-rule",
					Enabled: true,
					Matcher: config.Matcher{
						Paths: []string{"/api/slow"},
					},
					Probability: 1.0,
					Action: config.Action{
						Type:     "delay",
						Duration: "50ms",
					},
				},
			},
		},
	}

	proxy, err := New(cfg, collector)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req1 := httptest.NewRequest("GET", "/api/error", nil)
	w1 := httptest.NewRecorder()
	proxy.ServeHTTP(w1, req1)

	if w1.Result().StatusCode != 500 {
		t.Errorf("error rule: status code = %d, want 500", w1.Result().StatusCode)
	}

	req2 := httptest.NewRequest("GET", "/api/slow", nil)
	w2 := httptest.NewRecorder()

	start := time.Now()
	proxy.ServeHTTP(w2, req2)
	elapsed := time.Since(start)

	if elapsed < 50*time.Millisecond {
		t.Errorf("delay rule: delay too short: %v", elapsed)
	}

	snapshot := collector.GetSnapshot()
	if snapshot.TotalInjections() != 2 {
		t.Errorf("total injections = %d, want 2", snapshot.TotalInjections())
	}
}

func TestGenerateRequestID(t *testing.T) {
	id1 := generateRequestID()
	time.Sleep(time.Millisecond)
	id2 := generateRequestID()

	if id1 == "" {
		t.Error("request ID should not be empty")
	}

	if id2 == "" {
		t.Error("request ID should not be empty")
	}

	if id1 == id2 {
		t.Error("request IDs should be unique")
	}

	if !strings.HasPrefix(id1, "req_") {
		t.Errorf("request ID should start with 'req_', got %s", id1)
	}
}
