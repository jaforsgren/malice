package metrics

import (
	"strconv"
	"sync"
	"time"
)

const (
	// LabelSeparator is used to separate label components in metric labels
	LabelSeparator = ":"
)

// Collector aggregates metrics for failure injection events.
// All methods are safe for concurrent use.
type Collector struct {
	RequestsTotal          *LabeledCounter
	RequestsCurrent        *Gauge
	RulesEvaluatedTotal    *Counter
	RulesMatchedTotal      *LabeledCounter
	InjectionsTotal        *LabeledCounter
	InjectionsDroppedTotal *LabeledCounter
	InjectionsActive       *LabeledGauge
	DelayDurationTotal     *LabeledCounter
	ErrorsInjectedTotal    *LabeledCounter
	ConnectionsAborted     *LabeledCounter
	BytesThrottled         *LabeledCounter
	ErrorsTotal            *LabeledCounter
	RulesLoaded            *Gauge
	RulesEnabled           *Gauge
	ScenarioStartTime      *Gauge
	ScenarioMeta           *ScenarioInfo
	LastTriggerTime        map[string]time.Time
	mu                     sync.RWMutex
}

// New creates a Collector with all counters and gauges initialized.
func New() *Collector {
	return &Collector{
		RequestsTotal:          NewLabeledCounter(),
		RequestsCurrent:        &Gauge{},
		RulesEvaluatedTotal:    &Counter{},
		RulesMatchedTotal:      NewLabeledCounter(),
		InjectionsTotal:        NewLabeledCounter(),
		InjectionsDroppedTotal: NewLabeledCounter(),
		InjectionsActive:       NewLabeledGauge(),
		DelayDurationTotal:     NewLabeledCounter(),
		ErrorsInjectedTotal:    NewLabeledCounter(),
		ConnectionsAborted:     NewLabeledCounter(),
		BytesThrottled:         NewLabeledCounter(),
		ErrorsTotal:            NewLabeledCounter(),
		RulesLoaded:            &Gauge{},
		RulesEnabled:           &Gauge{},
		ScenarioStartTime:      &Gauge{},
		LastTriggerTime:        make(map[string]time.Time),
	}
}

func (c *Collector) RecordRequest(method string) {
	c.RequestsTotal.Inc(method)
	c.RequestsCurrent.Inc()
}

func (c *Collector) CompleteRequest() {
	c.RequestsCurrent.Dec()
}

func (c *Collector) RecordRuleEvaluation() {
	c.RulesEvaluatedTotal.Inc()
}

func (c *Collector) RecordRuleMatch(ruleName string) {
	c.RulesMatchedTotal.Inc(ruleName)
}

func (c *Collector) RecordInjection(ruleName, actionType string) {
	label := ruleName + LabelSeparator + actionType
	c.InjectionsTotal.Inc(label)
	c.InjectionsActive.Inc(actionType)

	c.mu.Lock()
	c.LastTriggerTime[ruleName] = time.Now()
	c.mu.Unlock()
}

func (c *Collector) CompleteInjection(actionType string) {
	c.InjectionsActive.Dec(actionType)
}

func (c *Collector) RecordInjectionDropped(ruleName string) {
	c.InjectionsDroppedTotal.Inc(ruleName)
}

func (c *Collector) RecordDelay(ruleName string, durationMS int64) {
	c.DelayDurationTotal.Add(ruleName, durationMS)
}

func (c *Collector) RecordError(ruleName string, statusCode int) {
	label := ruleName + ":status_code=" + strconv.Itoa(statusCode)
	c.ErrorsInjectedTotal.Inc(label)
}

func (c *Collector) RecordAbort(ruleName, timing string) {
	label := ruleName + ":timing=" + timing
	c.ConnectionsAborted.Inc(label)
}

func (c *Collector) RecordThrottle(ruleName string, bytes int64) {
	c.BytesThrottled.Add(ruleName, bytes)
}

func (c *Collector) RecordInternalError(component, errorType string) {
	label := component + LabelSeparator + errorType
	c.ErrorsTotal.Inc(label)
}

func (c *Collector) SetScenarioInfo(info ScenarioInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ScenarioMeta = &info
	c.ScenarioStartTime.Set(info.StartedAt.Unix())
}

func (c *Collector) GetScenarioInfo() *ScenarioInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ScenarioMeta
}

func (c *Collector) Reset() {
	c.RequestsTotal.Reset()
	c.RequestsCurrent.Reset()
	c.RulesEvaluatedTotal.Reset()
	c.RulesMatchedTotal.Reset()
	c.InjectionsTotal.Reset()
	c.InjectionsDroppedTotal.Reset()
	c.InjectionsActive.Reset()
	c.DelayDurationTotal.Reset()
	c.ErrorsInjectedTotal.Reset()
	c.ConnectionsAborted.Reset()
	c.BytesThrottled.Reset()
	c.ErrorsTotal.Reset()
	c.RulesLoaded.Reset()
	c.RulesEnabled.Reset()
	c.ScenarioStartTime.Reset()
	c.mu.Lock()
	c.ScenarioMeta = nil
	c.LastTriggerTime = make(map[string]time.Time)
	c.mu.Unlock()
}

func (c *Collector) GetSnapshot() *Snapshot {
	c.mu.RLock()
	lastTrigger := make(map[string]time.Time)
	for k, v := range c.LastTriggerTime {
		lastTrigger[k] = v
	}
	c.mu.RUnlock()

	return &Snapshot{
		RequestsTotal:          c.RequestsTotal.GetAll(),
		RequestsCurrent:        c.RequestsCurrent.Get(),
		RulesEvaluatedTotal:    c.RulesEvaluatedTotal.Get(),
		RulesMatchedTotal:      c.RulesMatchedTotal.GetAll(),
		InjectionsTotal:        c.InjectionsTotal.GetAll(),
		InjectionsDroppedTotal: c.InjectionsDroppedTotal.GetAll(),
		InjectionsActive:       c.InjectionsActive.GetAll(),
		DelayDurationTotal:     c.DelayDurationTotal.GetAll(),
		ErrorsInjectedTotal:    c.ErrorsInjectedTotal.GetAll(),
		ConnectionsAborted:     c.ConnectionsAborted.GetAll(),
		BytesThrottled:         c.BytesThrottled.GetAll(),
		ErrorsTotal:            c.ErrorsTotal.GetAll(),
		RulesLoaded:            c.RulesLoaded.Get(),
		RulesEnabled:           c.RulesEnabled.Get(),
		ScenarioStartTime:      c.ScenarioStartTime.Get(),
		ScenarioInfo:           c.GetScenarioInfo(),
		LastTriggerTime:        lastTrigger,
	}
}

// Snapshot is a point-in-time view of all metrics.
// It provides thread-safe read access to metrics data.
type Snapshot struct {
	RequestsTotal          map[string]int64
	RequestsCurrent        int64
	RulesEvaluatedTotal    int64
	RulesMatchedTotal      map[string]int64
	InjectionsTotal        map[string]int64
	InjectionsDroppedTotal map[string]int64
	InjectionsActive       map[string]int64
	DelayDurationTotal     map[string]int64
	ErrorsInjectedTotal    map[string]int64
	ConnectionsAborted     map[string]int64
	BytesThrottled         map[string]int64
	ErrorsTotal            map[string]int64
	RulesLoaded            int64
	RulesEnabled           int64
	ScenarioStartTime      int64
	ScenarioInfo           *ScenarioInfo
	LastTriggerTime        map[string]time.Time
}

func (s *Snapshot) TotalRequests() int64 {
	total := int64(0)
	for _, count := range s.RequestsTotal {
		total += count
	}
	return total
}

func (s *Snapshot) TotalMatches() int64 {
	total := int64(0)
	for _, count := range s.RulesMatchedTotal {
		total += count
	}
	return total
}

func (s *Snapshot) TotalInjections() int64 {
	total := int64(0)
	for _, count := range s.InjectionsTotal {
		total += count
	}
	return total
}

func (s *Snapshot) TotalDropped() int64 {
	total := int64(0)
	for _, count := range s.InjectionsDroppedTotal {
		total += count
	}
	return total
}

func (s *Snapshot) TotalActiveInjections() int64 {
	total := int64(0)
	for _, count := range s.InjectionsActive {
		total += count
	}
	return total
}

func (s *Snapshot) TotalErrors() int64 {
	total := int64(0)
	for _, count := range s.ErrorsTotal {
		total += count
	}
	return total
}

func (s *Snapshot) MatchRate() float64 {
	total := s.TotalRequests()
	if total == 0 {
		return 0
	}
	return float64(s.TotalMatches()) / float64(total)
}

func (s *Snapshot) InjectionRate() float64 {
	total := s.TotalRequests()
	if total == 0 {
		return 0
	}
	return float64(s.TotalInjections()) / float64(total)
}

func (s *Snapshot) DropRate() float64 {
	matched := s.TotalMatches()
	if matched == 0 {
		return 0
	}
	return float64(s.TotalDropped()) / float64(matched)
}

func (s *Snapshot) Uptime() time.Duration {
	if s.ScenarioStartTime == 0 {
		return 0
	}
	startTime := time.Unix(s.ScenarioStartTime, 0)
	return time.Since(startTime)
}
