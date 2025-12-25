package metrics

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestSnapshotFormatTable(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal: map[string]int64{
			"GET":  10,
			"POST": 5,
		},
		RequestsCurrent: 2,
		RulesLoaded:     5,
		RulesEnabled:    3,
		RulesMatchedTotal: map[string]int64{
			"slow-api":    8,
			"server-fail": 4,
		},
		InjectionsTotal: map[string]int64{
			"slow-api:delay":    6,
			"server-fail:error": 3,
		},
		InjectionsDroppedTotal: map[string]int64{
			"slow-api": 2,
		},
		InjectionsActive: map[string]int64{
			"delay": 1,
		},
		ErrorsTotal: map[string]int64{
			"proxy:timeout": 1,
		},
		ScenarioInfo: &ScenarioInfo{
			Name:       "test-scenario",
			ConfigFile: "/tmp/test.yaml",
			Version:    "v1",
			StartedAt:  time.Now().Add(-5 * time.Minute),
		},
		ScenarioStartTime: time.Now().Add(-5 * time.Minute).Unix(),
	}

	output := snapshot.FormatTable()

	if !strings.Contains(output, "MALICE STATUS") {
		t.Error("output missing header")
	}

	if !strings.Contains(output, "test-scenario") {
		t.Error("output missing scenario name")
	}

	if !strings.Contains(output, "Total:      15") {
		t.Error("output missing total requests")
	}

	if !strings.Contains(output, "Current:    2") {
		t.Error("output missing current requests")
	}

	if !strings.Contains(output, "Loaded:     5") {
		t.Error("output missing rules loaded")
	}

	if !strings.Contains(output, "Enabled:    3") {
		t.Error("output missing rules enabled")
	}

	if !strings.Contains(output, "Matched:    12") {
		t.Error("output missing matched count")
	}

	if !strings.Contains(output, "BY RULE") {
		t.Error("output missing BY RULE section")
	}

	if !strings.Contains(output, "slow-api") {
		t.Error("output missing slow-api rule")
	}

	if !strings.Contains(output, "BY ACTION TYPE") {
		t.Error("output missing BY ACTION TYPE section")
	}

	if !strings.Contains(output, "delay") {
		t.Error("output missing delay action")
	}

	if !strings.Contains(output, "error") {
		t.Error("output missing error action")
	}

	if !strings.Contains(output, "ERRORS") {
		t.Error("output missing ERRORS section")
	}
}

func TestSnapshotFormatTableNoScenario(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal:   map[string]int64{},
		RequestsCurrent: 0,
		RulesLoaded:     0,
		RulesEnabled:    0,
	}

	output := snapshot.FormatTable()

	if !strings.Contains(output, "No active scenario") {
		t.Error("output should indicate no active scenario")
	}
}

func TestSnapshotFormatTableNoErrors(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal:   map[string]int64{"GET": 1},
		RequestsCurrent: 0,
		RulesLoaded:     1,
		RulesEnabled:    1,
		ErrorsTotal:     map[string]int64{},
	}

	output := snapshot.FormatTable()

	if strings.Contains(output, "ERRORS") {
		t.Error("output should not contain ERRORS section when no errors")
	}
}

func TestSnapshotFormatJSON(t *testing.T) {
	now := time.Now()
	snapshot := &Snapshot{
		RequestsTotal: map[string]int64{
			"GET":  10,
			"POST": 5,
		},
		RequestsCurrent:    2,
		RulesEvaluatedTotal: 100,
		RulesLoaded:        5,
		RulesEnabled:       3,
		RulesMatchedTotal: map[string]int64{
			"slow-api": 8,
		},
		InjectionsTotal: map[string]int64{
			"slow-api:delay": 6,
		},
		InjectionsDroppedTotal: map[string]int64{
			"slow-api": 2,
		},
		InjectionsActive: map[string]int64{
			"delay": 1,
		},
		ScenarioInfo: &ScenarioInfo{
			Name:       "test-scenario",
			ConfigFile: "/tmp/test.yaml",
			Version:    "v1",
			StartedAt:  now,
		},
		ScenarioStartTime: now.Unix(),
	}

	output, err := snapshot.FormatJSON()
	if err != nil {
		t.Fatalf("FormatJSON() error = %v", err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(output), &data); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	scenario, ok := data["scenario"].(map[string]interface{})
	if !ok {
		t.Fatal("missing scenario in JSON output")
	}

	if scenario["name"] != "test-scenario" {
		t.Errorf("scenario name = %v, want test-scenario", scenario["name"])
	}

	requests, ok := data["requests"].(map[string]interface{})
	if !ok {
		t.Fatal("missing requests in JSON output")
	}

	if requests["total"].(float64) != 15 {
		t.Errorf("requests total = %v, want 15", requests["total"])
	}

	if requests["current"].(float64) != 2 {
		t.Errorf("requests current = %v, want 2", requests["current"])
	}

	rules, ok := data["rules"].(map[string]interface{})
	if !ok {
		t.Fatal("missing rules in JSON output")
	}

	if rules["loaded"].(float64) != 5 {
		t.Errorf("rules loaded = %v, want 5", rules["loaded"])
	}

	if rules["enabled"].(float64) != 3 {
		t.Errorf("rules enabled = %v, want 3", rules["enabled"])
	}

	if rules["matched"].(float64) != 8 {
		t.Errorf("rules matched = %v, want 8", rules["matched"])
	}

	injections, ok := data["injections"].(map[string]interface{})
	if !ok {
		t.Fatal("missing injections in JSON output")
	}

	if injections["total"].(float64) != 6 {
		t.Errorf("injections total = %v, want 6", injections["total"])
	}

	if injections["dropped"].(float64) != 2 {
		t.Errorf("injections dropped = %v, want 2", injections["dropped"])
	}

	if injections["active"].(float64) != 1 {
		t.Errorf("injections active = %v, want 1", injections["active"])
	}

	rates, ok := data["rates"].(map[string]interface{})
	if !ok {
		t.Fatal("missing rates in JSON output")
	}

	if rates["match_rate"] == nil {
		t.Error("missing match_rate")
	}

	if rates["injection_rate"] == nil {
		t.Error("missing injection_rate")
	}

	if rates["drop_rate"] == nil {
		t.Error("missing drop_rate")
	}
}

func TestSnapshotFormatJSONWithErrors(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal:   map[string]int64{"GET": 10},
		RequestsCurrent: 0,
		RulesLoaded:     1,
		RulesEnabled:    1,
		ErrorsTotal: map[string]int64{
			"proxy:timeout": 2,
			"proxy:reset":   1,
		},
	}

	output, err := snapshot.FormatJSON()
	if err != nil {
		t.Fatalf("FormatJSON() error = %v", err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(output), &data); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	errors, ok := data["errors"].(map[string]interface{})
	if !ok {
		t.Fatal("missing errors in JSON output")
	}

	if errors["total"].(float64) != 3 {
		t.Errorf("errors total = %v, want 3", errors["total"])
	}

	byComponent, ok := errors["by_component"].(map[string]interface{})
	if !ok {
		t.Fatal("missing by_component in errors")
	}

	if byComponent["proxy"].(float64) != 3 {
		t.Errorf("proxy errors = %v, want 3", byComponent["proxy"])
	}
}

func TestSnapshotFormatYAML(t *testing.T) {
	now := time.Now()
	snapshot := &Snapshot{
		RequestsTotal: map[string]int64{
			"GET": 10,
		},
		RequestsCurrent:    1,
		RulesEvaluatedTotal: 50,
		RulesLoaded:        3,
		RulesEnabled:       2,
		RulesMatchedTotal: map[string]int64{
			"rule1": 5,
		},
		InjectionsTotal: map[string]int64{
			"rule1:delay": 4,
		},
		InjectionsActive: map[string]int64{
			"delay": 1,
		},
		ScenarioInfo: &ScenarioInfo{
			Name:       "yaml-test",
			ConfigFile: "/tmp/yaml.yaml",
			Version:    "v1",
			StartedAt:  now,
		},
		ScenarioStartTime: now.Unix(),
	}

	output, err := snapshot.FormatYAML()
	if err != nil {
		t.Fatalf("FormatYAML() error = %v", err)
	}

	var data map[string]interface{}
	if err := yaml.Unmarshal([]byte(output), &data); err != nil {
		t.Fatalf("invalid YAML output: %v", err)
	}

	scenario, ok := data["scenario"].(map[string]interface{})
	if !ok {
		t.Fatal("missing scenario in YAML output")
	}

	if scenario["name"] != "yaml-test" {
		t.Errorf("scenario name = %v, want yaml-test", scenario["name"])
	}

	requests, ok := data["requests"].(map[string]interface{})
	if !ok {
		t.Fatal("missing requests in YAML output")
	}

	if requests["total"].(int) != 10 {
		t.Errorf("requests total = %v, want 10", requests["total"])
	}
}

func TestSnapshotFormatInvalid(t *testing.T) {
	snapshot := &Snapshot{}

	_, err := snapshot.Format("invalid")
	if err == nil {
		t.Error("Format() with invalid format should return error")
	}

	if !strings.Contains(err.Error(), "unknown format") {
		t.Errorf("error message = %v, want 'unknown format'", err.Error())
	}
}

func TestSnapshotFormatValidFormats(t *testing.T) {
	snapshot := &Snapshot{
		RequestsTotal:   map[string]int64{"GET": 1},
		RequestsCurrent: 0,
		RulesLoaded:     1,
		RulesEnabled:    1,
	}

	tests := []struct {
		format OutputFormat
		name   string
	}{
		{FormatTable, "table"},
		{FormatJSON, "json"},
		{FormatYAML, "yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := snapshot.Format(tt.format)
			if err != nil {
				t.Errorf("Format(%s) error = %v", tt.format, err)
			}

			if output == "" {
				t.Errorf("Format(%s) returned empty string", tt.format)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{0, "0s"},
		{5 * time.Second, "5s"},
		{30 * time.Second, "30s"},
		{59 * time.Second, "59s"},
		{1 * time.Minute, "1m 0s"},
		{1*time.Minute + 30*time.Second, "1m 30s"},
		{5*time.Minute + 45*time.Second, "5m 45s"},
		{59 * time.Minute, "59m 0s"},
		{1 * time.Hour, "1h 0m"},
		{1*time.Hour + 30*time.Minute, "1h 30m"},
		{2*time.Hour + 15*time.Minute, "2h 15m"},
		{24 * time.Hour, "24h 0m"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := formatDuration(tt.duration)
			if got != tt.expected {
				t.Errorf("formatDuration(%v) = %s, want %s", tt.duration, got, tt.expected)
			}
		})
	}
}

func TestRound(t *testing.T) {
	tests := []struct {
		value     float64
		precision int
		expected  float64
	}{
		{1.2345, 0, 1.0},
		{1.2345, 1, 1.2},
		{1.2345, 2, 1.23},
		{1.2345, 3, 1.235},
		{1.2345, 4, 1.2345},
		{0.0, 3, 0.0},
		{0.6666666, 2, 0.67},
		{0.3333333, 3, 0.333},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := round(tt.value, tt.precision)
			if got != tt.expected {
				t.Errorf("round(%f, %d) = %f, want %f", tt.value, tt.precision, got, tt.expected)
			}
		})
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int64{
		"zebra": 1,
		"apple": 2,
		"mango": 3,
	}

	keys := sortedKeys(m)

	expected := []string{"apple", "mango", "zebra"}

	if len(keys) != len(expected) {
		t.Fatalf("sortedKeys() length = %d, want %d", len(keys), len(expected))
	}

	for i, key := range keys {
		if key != expected[i] {
			t.Errorf("sortedKeys()[%d] = %s, want %s", i, key, expected[i])
		}
	}
}
