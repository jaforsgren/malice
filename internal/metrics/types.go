package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

type Counter struct {
	value int64
}

func (c *Counter) Inc() {
	atomic.AddInt64(&c.value, 1)
}

func (c *Counter) Add(delta int64) {
	atomic.AddInt64(&c.value, delta)
}

func (c *Counter) Get() int64 {
	return atomic.LoadInt64(&c.value)
}

func (c *Counter) Reset() {
	atomic.StoreInt64(&c.value, 0)
}

type Gauge struct {
	value int64
}

func (g *Gauge) Set(value int64) {
	atomic.StoreInt64(&g.value, value)
}

func (g *Gauge) Inc() {
	atomic.AddInt64(&g.value, 1)
}

func (g *Gauge) Dec() {
	atomic.AddInt64(&g.value, -1)
}

func (g *Gauge) Add(delta int64) {
	atomic.AddInt64(&g.value, delta)
}

func (g *Gauge) Get() int64 {
	return atomic.LoadInt64(&g.value)
}

func (g *Gauge) Reset() {
	atomic.StoreInt64(&g.value, 0)
}

type LabeledCounter struct {
	mu     sync.RWMutex
	values map[string]*Counter
}

func NewLabeledCounter() *LabeledCounter {
	return &LabeledCounter{
		values: make(map[string]*Counter),
	}
}

func (lc *LabeledCounter) Inc(label string) {
	lc.mu.RLock()
	counter, exists := lc.values[label]
	lc.mu.RUnlock()

	if !exists {
		lc.mu.Lock()
		if counter, exists = lc.values[label]; !exists {
			counter = &Counter{}
			lc.values[label] = counter
		}
		lc.mu.Unlock()
	}

	counter.Inc()
}

func (lc *LabeledCounter) Add(label string, delta int64) {
	lc.mu.RLock()
	counter, exists := lc.values[label]
	lc.mu.RUnlock()

	if !exists {
		lc.mu.Lock()
		if counter, exists = lc.values[label]; !exists {
			counter = &Counter{}
			lc.values[label] = counter
		}
		lc.mu.Unlock()
	}

	counter.Add(delta)
}

func (lc *LabeledCounter) Get(label string) int64 {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	if counter, exists := lc.values[label]; exists {
		return counter.Get()
	}
	return 0
}

func (lc *LabeledCounter) GetAll() map[string]int64 {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	result := make(map[string]int64)
	for label, counter := range lc.values {
		result[label] = counter.Get()
	}
	return result
}

func (lc *LabeledCounter) Reset() {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	lc.values = make(map[string]*Counter)
}

type LabeledGauge struct {
	mu     sync.RWMutex
	values map[string]*Gauge
}

func NewLabeledGauge() *LabeledGauge {
	return &LabeledGauge{
		values: make(map[string]*Gauge),
	}
}

func (lg *LabeledGauge) Set(label string, value int64) {
	lg.mu.RLock()
	gauge, exists := lg.values[label]
	lg.mu.RUnlock()

	if !exists {
		lg.mu.Lock()
		if gauge, exists = lg.values[label]; !exists {
			gauge = &Gauge{}
			lg.values[label] = gauge
		}
		lg.mu.Unlock()
	}

	gauge.Set(value)
}

func (lg *LabeledGauge) Inc(label string) {
	lg.mu.RLock()
	gauge, exists := lg.values[label]
	lg.mu.RUnlock()

	if !exists {
		lg.mu.Lock()
		if gauge, exists = lg.values[label]; !exists {
			gauge = &Gauge{}
			lg.values[label] = gauge
		}
		lg.mu.Unlock()
	}

	gauge.Inc()
}

func (lg *LabeledGauge) Dec(label string) {
	lg.mu.RLock()
	gauge, exists := lg.values[label]
	lg.mu.RUnlock()

	if exists {
		gauge.Dec()
	}
}

func (lg *LabeledGauge) Get(label string) int64 {
	lg.mu.RLock()
	defer lg.mu.RUnlock()

	if gauge, exists := lg.values[label]; exists {
		return gauge.Get()
	}
	return 0
}

func (lg *LabeledGauge) GetAll() map[string]int64 {
	lg.mu.RLock()
	defer lg.mu.RUnlock()

	result := make(map[string]int64)
	for label, gauge := range lg.values {
		result[label] = gauge.Get()
	}
	return result
}

func (lg *LabeledGauge) Reset() {
	lg.mu.Lock()
	defer lg.mu.Unlock()
	lg.values = make(map[string]*Gauge)
}

type ScenarioInfo struct {
	Name       string
	ConfigFile string
	Version    string
	StartedAt  time.Time
}

// MetricsCollector records injection statistics
type MetricsCollector interface {
	// Request tracking
	RecordRequest(method string)
	CompleteRequest()

	// Rule evaluation tracking
	RecordRuleEvaluation()
	RecordRuleMatch(ruleName string)

	// Injection tracking
	RecordInjection(ruleName, actionType string)
	CompleteInjection(actionType string)
	RecordInjectionDropped(ruleName string)

	// Action-specific metrics
	RecordDelay(ruleName string, durationMS int64)
	RecordError(ruleName string, statusCode int)
	RecordAbort(ruleName, timing string)
	RecordThrottle(ruleName string, bytes int64)
	RecordInternalError(component, errorType string)

	// Scenario management
	SetScenarioInfo(info ScenarioInfo)
	GetScenarioInfo() *ScenarioInfo

	// Snapshot and reset
	GetSnapshot() *Snapshot
	Reset()
}
