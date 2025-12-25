package metrics

import (
	"testing"
	"time"
)

func TestCollectorRecordRequest(t *testing.T) {
	c := New()

	c.RecordRequest("GET")
	c.RecordRequest("GET")
	c.RecordRequest("POST")

	snapshot := c.GetSnapshot()

	if got := snapshot.RequestsTotal["GET"]; got != 2 {
		t.Errorf("GET requests = %d, want 2", got)
	}

	if got := snapshot.RequestsTotal["POST"]; got != 1 {
		t.Errorf("POST requests = %d, want 1", got)
	}

	if got := snapshot.RequestsCurrent; got != 3 {
		t.Errorf("current requests = %d, want 3", got)
	}
}

func TestCollectorCompleteRequest(t *testing.T) {
	c := New()

	c.RecordRequest("GET")
	c.RecordRequest("POST")
	c.CompleteRequest()

	snapshot := c.GetSnapshot()

	if got := snapshot.RequestsCurrent; got != 1 {
		t.Errorf("current requests after completion = %d, want 1", got)
	}

	c.CompleteRequest()
	snapshot = c.GetSnapshot()

	if got := snapshot.RequestsCurrent; got != 0 {
		t.Errorf("current requests after all completed = %d, want 0", got)
	}
}

func TestCollectorRecordRuleEvaluation(t *testing.T) {
	c := New()

	c.RecordRuleEvaluation()
	c.RecordRuleEvaluation()
	c.RecordRuleEvaluation()

	snapshot := c.GetSnapshot()

	if got := snapshot.RulesEvaluatedTotal; got != 3 {
		t.Errorf("rules evaluated = %d, want 3", got)
	}
}

func TestCollectorRecordRuleMatch(t *testing.T) {
	c := New()

	c.RecordRuleMatch("rule1")
	c.RecordRuleMatch("rule1")
	c.RecordRuleMatch("rule2")

	snapshot := c.GetSnapshot()

	if got := snapshot.RulesMatchedTotal["rule1"]; got != 2 {
		t.Errorf("rule1 matches = %d, want 2", got)
	}

	if got := snapshot.RulesMatchedTotal["rule2"]; got != 1 {
		t.Errorf("rule2 matches = %d, want 1", got)
	}
}

func TestCollectorRecordInjection(t *testing.T) {
	c := New()

	c.RecordInjection("rule1", "delay")
	c.RecordInjection("rule1", "error")
	c.RecordInjection("rule2", "delay")

	snapshot := c.GetSnapshot()

	if got := snapshot.InjectionsTotal["rule1:delay"]; got != 1 {
		t.Errorf("rule1:delay = %d, want 1", got)
	}

	if got := snapshot.InjectionsTotal["rule1:error"]; got != 1 {
		t.Errorf("rule1:error = %d, want 1", got)
	}

	if got := snapshot.InjectionsActive["delay"]; got != 2 {
		t.Errorf("active delay injections = %d, want 2", got)
	}

	if got := snapshot.InjectionsActive["error"]; got != 1 {
		t.Errorf("active error injections = %d, want 1", got)
	}
}

func TestCollectorCompleteInjection(t *testing.T) {
	c := New()

	c.RecordInjection("rule1", "delay")
	c.RecordInjection("rule1", "delay")
	c.CompleteInjection("delay")

	snapshot := c.GetSnapshot()

	if got := snapshot.InjectionsActive["delay"]; got != 1 {
		t.Errorf("active delay after completion = %d, want 1", got)
	}

	c.CompleteInjection("delay")
	snapshot = c.GetSnapshot()

	if got := snapshot.InjectionsActive["delay"]; got != 0 {
		t.Errorf("active delay after all completed = %d, want 0", got)
	}
}

func TestCollectorRecordInjectionDropped(t *testing.T) {
	c := New()

	c.RecordInjectionDropped("rule1")
	c.RecordInjectionDropped("rule1")
	c.RecordInjectionDropped("rule2")

	snapshot := c.GetSnapshot()

	if got := snapshot.InjectionsDroppedTotal["rule1"]; got != 2 {
		t.Errorf("rule1 dropped = %d, want 2", got)
	}

	if got := snapshot.InjectionsDroppedTotal["rule2"]; got != 1 {
		t.Errorf("rule2 dropped = %d, want 1", got)
	}
}

func TestCollectorRecordDelay(t *testing.T) {
	c := New()

	c.RecordDelay("rule1", 100)
	c.RecordDelay("rule1", 200)
	c.RecordDelay("rule2", 50)

	snapshot := c.GetSnapshot()

	if got := snapshot.DelayDurationTotal["rule1"]; got != 300 {
		t.Errorf("rule1 delay total = %d, want 300", got)
	}

	if got := snapshot.DelayDurationTotal["rule2"]; got != 50 {
		t.Errorf("rule2 delay total = %d, want 50", got)
	}
}

func TestCollectorRecordError(t *testing.T) {
	c := New()

	c.RecordError("rule1", 500)
	c.RecordError("rule1", 503)
	c.RecordError("rule2", 500)

	snapshot := c.GetSnapshot()

	if got := snapshot.ErrorsInjectedTotal["rule1:status_code=500"]; got != 1 {
		t.Errorf("rule1 status 500 = %d, want 1", got)
	}

	if got := snapshot.ErrorsInjectedTotal["rule1:status_code=503"]; got != 1 {
		t.Errorf("rule1 status 503 = %d, want 1", got)
	}
}

func TestCollectorRecordAbort(t *testing.T) {
	c := New()

	c.RecordAbort("rule1", "before_response")
	c.RecordAbort("rule1", "before_response")
	c.RecordAbort("rule2", "after_headers")

	snapshot := c.GetSnapshot()

	if got := snapshot.ConnectionsAborted["rule1:timing=before_response"]; got != 2 {
		t.Errorf("rule1 before_response = %d, want 2", got)
	}

	if got := snapshot.ConnectionsAborted["rule2:timing=after_headers"]; got != 1 {
		t.Errorf("rule2 after_headers = %d, want 1", got)
	}
}

func TestCollectorRecordThrottle(t *testing.T) {
	c := New()

	c.RecordThrottle("rule1", 1024)
	c.RecordThrottle("rule1", 2048)
	c.RecordThrottle("rule2", 512)

	snapshot := c.GetSnapshot()

	if got := snapshot.BytesThrottled["rule1"]; got != 3072 {
		t.Errorf("rule1 bytes throttled = %d, want 3072", got)
	}

	if got := snapshot.BytesThrottled["rule2"]; got != 512 {
		t.Errorf("rule2 bytes throttled = %d, want 512", got)
	}
}

func TestCollectorRecordInternalError(t *testing.T) {
	c := New()

	c.RecordInternalError("proxy", "read_timeout")
	c.RecordInternalError("proxy", "read_timeout")
	c.RecordInternalError("matcher", "regex_error")

	snapshot := c.GetSnapshot()

	if got := snapshot.ErrorsTotal["proxy:read_timeout"]; got != 2 {
		t.Errorf("proxy read_timeout = %d, want 2", got)
	}

	if got := snapshot.ErrorsTotal["matcher:regex_error"]; got != 1 {
		t.Errorf("matcher regex_error = %d, want 1", got)
	}
}

func TestCollectorScenarioInfo(t *testing.T) {
	c := New()

	info := ScenarioInfo{
		Name:       "test-scenario",
		ConfigFile: "/tmp/test.yaml",
		Version:    "v1",
		StartedAt:  time.Now(),
	}

	c.SetScenarioInfo(info)

	retrieved := c.GetScenarioInfo()

	if retrieved == nil {
		t.Fatal("scenario info is nil")
	}

	if retrieved.Name != "test-scenario" {
		t.Errorf("name = %s, want test-scenario", retrieved.Name)
	}

	if retrieved.ConfigFile != "/tmp/test.yaml" {
		t.Errorf("config_file = %s, want /tmp/test.yaml", retrieved.ConfigFile)
	}

	if retrieved.Version != "v1" {
		t.Errorf("version = %s, want v1", retrieved.Version)
	}

	snapshot := c.GetSnapshot()

	if snapshot.ScenarioStartTime == 0 {
		t.Error("scenario start time not set in snapshot")
	}
}

func TestCollectorReset(t *testing.T) {
	c := New()

	c.RecordRequest("GET")
	c.RecordRuleMatch("rule1")
	c.RecordInjection("rule1", "delay")
	c.RecordDelay("rule1", 100)
	c.RecordInternalError("proxy", "timeout")

	c.RulesLoaded.Set(5)
	c.RulesEnabled.Set(3)

	info := ScenarioInfo{
		Name:       "test",
		ConfigFile: "/tmp/test.yaml",
		Version:    "v1",
		StartedAt:  time.Now(),
	}
	c.SetScenarioInfo(info)

	c.Reset()

	snapshot := c.GetSnapshot()

	if snapshot.TotalRequests() != 0 {
		t.Errorf("total requests after reset = %d, want 0", snapshot.TotalRequests())
	}

	if snapshot.TotalMatches() != 0 {
		t.Errorf("total matches after reset = %d, want 0", snapshot.TotalMatches())
	}

	if snapshot.TotalInjections() != 0 {
		t.Errorf("total injections after reset = %d, want 0", snapshot.TotalInjections())
	}

	if snapshot.RulesLoaded != 0 {
		t.Errorf("rules loaded after reset = %d, want 0", snapshot.RulesLoaded)
	}

	if snapshot.RulesEnabled != 0 {
		t.Errorf("rules enabled after reset = %d, want 0", snapshot.RulesEnabled)
	}

	if snapshot.ScenarioInfo != nil {
		t.Error("scenario info not nil after reset")
	}

	if snapshot.ScenarioStartTime != 0 {
		t.Error("scenario start time not reset")
	}
}

func TestSnapshotCalculations(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal: map[string]int64{
			"GET":  10,
			"POST": 5,
		},
		RulesMatchedTotal: map[string]int64{
			"rule1": 8,
			"rule2": 4,
		},
		InjectionsTotal: map[string]int64{
			"rule1:delay": 3,
			"rule2:error": 2,
		},
		InjectionsDroppedTotal: map[string]int64{
			"rule1": 2,
			"rule2": 1,
		},
		InjectionsActive: map[string]int64{
			"delay": 1,
			"error": 1,
		},
		ErrorsTotal: map[string]int64{
			"proxy:timeout": 2,
		},
	}

	if got := snapshot.TotalRequests(); got != 15 {
		t.Errorf("TotalRequests() = %d, want 15", got)
	}

	if got := snapshot.TotalMatches(); got != 12 {
		t.Errorf("TotalMatches() = %d, want 12", got)
	}

	if got := snapshot.TotalInjections(); got != 5 {
		t.Errorf("TotalInjections() = %d, want 5", got)
	}

	if got := snapshot.TotalDropped(); got != 3 {
		t.Errorf("TotalDropped() = %d, want 3", got)
	}

	if got := snapshot.TotalActiveInjections(); got != 2 {
		t.Errorf("TotalActiveInjections() = %d, want 2", got)
	}

	if got := snapshot.TotalErrors(); got != 2 {
		t.Errorf("TotalErrors() = %d, want 2", got)
	}

	matchRate := snapshot.MatchRate()
	expectedMatchRate := 12.0 / 15.0
	if matchRate != expectedMatchRate {
		t.Errorf("MatchRate() = %f, want %f", matchRate, expectedMatchRate)
	}

	injectionRate := snapshot.InjectionRate()
	expectedInjectionRate := 5.0 / 15.0
	if injectionRate != expectedInjectionRate {
		t.Errorf("InjectionRate() = %f, want %f", injectionRate, expectedInjectionRate)
	}

	dropRate := snapshot.DropRate()
	expectedDropRate := 3.0 / 12.0
	if dropRate != expectedDropRate {
		t.Errorf("DropRate() = %f, want %f", dropRate, expectedDropRate)
	}
}

func TestSnapshotCalculationsEdgeCases(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal:     map[string]int64{},
		RulesMatchedTotal: map[string]int64{},
	}

	if got := snapshot.MatchRate(); got != 0 {
		t.Errorf("MatchRate() with no requests = %f, want 0", got)
	}

	if got := snapshot.InjectionRate(); got != 0 {
		t.Errorf("InjectionRate() with no requests = %f, want 0", got)
	}

	if got := snapshot.DropRate(); got != 0 {
		t.Errorf("DropRate() with no matches = %f, want 0", got)
	}
}

func TestSnapshotUptime(t *testing.T) {
	snapshot := &Snapshot{
		ScenarioStartTime: 0,
	}

	if got := snapshot.Uptime(); got != 0 {
		t.Errorf("Uptime() with no start time = %v, want 0", got)
	}

	now := time.Now()
	fiveMinutesAgo := now.Add(-5 * time.Minute)

	snapshot.ScenarioStartTime = fiveMinutesAgo.Unix()

	uptime := snapshot.Uptime()

	if uptime < 4*time.Minute || uptime > 6*time.Minute {
		t.Errorf("Uptime() = %v, want approximately 5m", uptime)
	}
}

func TestGlobalCollector(t *testing.T) {
	c1 := Global()
	c2 := Global()

	if c1 != c2 {
		t.Error("Global() should return the same instance")
	}

	c1.RecordRequest("GET")

	snapshot := c2.GetSnapshot()

	if snapshot.TotalRequests() != 1 {
		t.Error("Global collector not shared between calls")
	}
}
