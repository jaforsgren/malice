package metrics

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type OutputFormat string

const (
	FormatTable OutputFormat = "table"
	FormatJSON  OutputFormat = "json"
	FormatYAML  OutputFormat = "yaml"
)

func (s *Snapshot) Format(format OutputFormat) (string, error) {
	switch format {
	case FormatTable:
		return s.FormatTable(), nil
	case FormatJSON:
		return s.FormatJSON()
	case FormatYAML:
		return s.FormatYAML()
	default:
		return "", fmt.Errorf("unknown format: %s", format)
	}
}

func (s *Snapshot) FormatTable() string {
	sections := []string{
		s.formatHeader(),
		s.formatRequestsSection(),
		s.formatRulesSection(),
		s.formatInjectionsSection(),
		s.formatByRuleSection(),
		s.formatByActionSection(),
		s.formatErrorsSection(),
	}

	var sb strings.Builder
	for _, section := range sections {
		if section != "" {
			sb.WriteString(section)
		}
	}
	return sb.String()
}

func (s *Snapshot) formatHeader() string {
	var sb strings.Builder
	sb.WriteString("MALICE STATUS\n\n")

	if s.ScenarioInfo != nil {
		sb.WriteString(fmt.Sprintf("Scenario: %s\n", s.ScenarioInfo.Name))
		sb.WriteString(fmt.Sprintf("Config: %s\n", s.ScenarioInfo.ConfigFile))
		sb.WriteString(fmt.Sprintf("Uptime: %s\n\n", formatDuration(s.Uptime())))
	} else {
		sb.WriteString("No active scenario\n\n")
	}

	return sb.String()
}

func (s *Snapshot) formatRequestsSection() string {
	var sb strings.Builder
	sb.WriteString("REQUESTS\n")
	sb.WriteString(fmt.Sprintf("  Total:      %d\n", s.TotalRequests()))
	sb.WriteString(fmt.Sprintf("  Current:    %d\n\n", s.RequestsCurrent))
	return sb.String()
}

func (s *Snapshot) formatRulesSection() string {
	var sb strings.Builder
	sb.WriteString("RULES\n")
	sb.WriteString(fmt.Sprintf("  Loaded:     %d\n", s.RulesLoaded))
	sb.WriteString(fmt.Sprintf("  Enabled:    %d\n", s.RulesEnabled))
	sb.WriteString(fmt.Sprintf("  Matched:    %d (%.1f%%)\n\n", s.TotalMatches(), s.MatchRate()*100))
	return sb.String()
}

func (s *Snapshot) formatInjectionsSection() string {
	var sb strings.Builder
	sb.WriteString("INJECTIONS\n")
	sb.WriteString(fmt.Sprintf("  Total:      %d (%.1f%% of requests)\n", s.TotalInjections(), s.InjectionRate()*100))
	sb.WriteString(fmt.Sprintf("  Dropped:    %d (%.1f%% of matches)\n", s.TotalDropped(), s.DropRate()*100))
	sb.WriteString(fmt.Sprintf("  Active:     %d\n\n", s.TotalActiveInjections()))
	return sb.String()
}

func (s *Snapshot) formatByRuleSection() string {
	if len(s.RulesMatchedTotal) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("BY RULE\n")

	rules := sortedKeys(s.RulesMatchedTotal)
	for _, rule := range rules {
		matched := s.RulesMatchedTotal[rule]
		injected := s.calculateInjectedForRule(rule)
		dropped := s.InjectionsDroppedTotal[rule]
		lastTrigger := s.formatLastTrigger(rule)

		sb.WriteString(fmt.Sprintf("  %-25s matched=%d  injected=%d  dropped=%d  last=%s\n",
			rule, matched, injected, dropped, lastTrigger))
	}
	sb.WriteString("\n")

	return sb.String()
}

func (s *Snapshot) calculateInjectedForRule(rule string) int64 {
	injected := int64(0)
	for label, count := range s.InjectionsTotal {
		if strings.HasPrefix(label, rule+LabelSeparator) {
			injected += count
		}
	}
	return injected
}

func (s *Snapshot) formatLastTrigger(rule string) string {
	if t, ok := s.LastTriggerTime[rule]; ok {
		return formatTimeAgo(t)
	}
	return "never"
}

func (s *Snapshot) formatByActionSection() string {
	actionTypes := s.aggregateActionTypes()
	if len(actionTypes) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("BY ACTION TYPE\n")

	actions := sortedKeys(actionTypes)
	totalInj := s.TotalInjections()

	for _, action := range actions {
		count := actionTypes[action]
		percent := float64(0)
		if totalInj > 0 {
			percent = float64(count) / float64(totalInj) * 100
		}
		sb.WriteString(fmt.Sprintf("  %-10s %d (%.1f%%)\n", action, count, percent))
	}
	sb.WriteString("\n")

	return sb.String()
}

func (s *Snapshot) aggregateActionTypes() map[string]int64 {
	actionTypes := make(map[string]int64)
	for label, count := range s.InjectionsTotal {
		parts := strings.Split(label, LabelSeparator)
		if len(parts) == 2 {
			actionTypes[parts[1]] += count
		}
	}
	return actionTypes
}

func (s *Snapshot) formatErrorsSection() string {
	if s.TotalErrors() == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("ERRORS\n")
	sb.WriteString(fmt.Sprintf("  Total: %d\n", s.TotalErrors()))

	for label, count := range s.ErrorsTotal {
		sb.WriteString(fmt.Sprintf("    %s: %d\n", label, count))
	}
	sb.WriteString("\n")

	return sb.String()
}

func (s *Snapshot) FormatJSON() (string, error) {
	data := s.toOutputData()
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (s *Snapshot) FormatYAML() (string, error) {
	data := s.toOutputData()
	bytes, err := yaml.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (s *Snapshot) toOutputData() map[string]interface{} {
	data := make(map[string]interface{})

	if s.ScenarioInfo != nil {
		data["scenario"] = map[string]interface{}{
			"name":            s.ScenarioInfo.Name,
			"config_file":     s.ScenarioInfo.ConfigFile,
			"version":         s.ScenarioInfo.Version,
			"started_at":      s.ScenarioInfo.StartedAt.Format(time.RFC3339),
			"uptime_seconds":  int64(s.Uptime().Seconds()),
		}
	}

	data["requests"] = map[string]interface{}{
		"total":     s.TotalRequests(),
		"current":   s.RequestsCurrent,
		"by_method": s.RequestsTotal,
	}

	data["rules"] = map[string]interface{}{
		"loaded":    s.RulesLoaded,
		"enabled":   s.RulesEnabled,
		"evaluated": s.RulesEvaluatedTotal,
		"matched":   s.TotalMatches(),
	}

	byRule := make(map[string]map[string]interface{})
	for rule, matched := range s.RulesMatchedTotal {
		lastTrigger := interface{}(nil)
		if t, ok := s.LastTriggerTime[rule]; ok {
			lastTrigger = t.Format(time.RFC3339)
		}
		byRule[rule] = map[string]interface{}{
			"matched":      matched,
			"injected":     int64(0),
			"dropped":      int64(0),
			"last_trigger": lastTrigger,
		}
	}

	for label, count := range s.InjectionsTotal {
		parts := strings.Split(label, LabelSeparator)
		if len(parts) == 2 {
			rule := parts[0]
			if _, ok := byRule[rule]; !ok {
				byRule[rule] = make(map[string]interface{})
				byRule[rule]["matched"] = int64(0)
				byRule[rule]["dropped"] = int64(0)
				byRule[rule]["injected"] = int64(0)
				byRule[rule]["last_trigger"] = interface{}(nil)
			}
			byRule[rule]["injected"] = byRule[rule]["injected"].(int64) + count
		}
	}

	for rule, count := range s.InjectionsDroppedTotal {
		if _, ok := byRule[rule]; !ok {
			byRule[rule] = make(map[string]interface{})
			byRule[rule]["matched"] = int64(0)
			byRule[rule]["injected"] = int64(0)
			byRule[rule]["last_trigger"] = interface{}(nil)
		}
		byRule[rule]["dropped"] = count
	}

	actionTypes := make(map[string]int64)
	for label, count := range s.InjectionsTotal {
		parts := strings.Split(label, LabelSeparator)
		if len(parts) == 2 {
			actionTypes[parts[1]] += count
		}
	}

	data["injections"] = map[string]interface{}{
		"total":          s.TotalInjections(),
		"dropped":        s.TotalDropped(),
		"active":         s.TotalActiveInjections(),
		"by_rule":        byRule,
		"by_action_type": actionTypes,
	}

	if s.TotalErrors() > 0 {
		byComponent := make(map[string]int64)
		for label, count := range s.ErrorsTotal {
			parts := strings.Split(label, LabelSeparator)
			if len(parts) >= 1 {
				byComponent[parts[0]] += count
			}
		}

		data["errors"] = map[string]interface{}{
			"total":        s.TotalErrors(),
			"by_component": byComponent,
		}
	}

	data["rates"] = map[string]interface{}{
		"match_rate":     round(s.MatchRate(), 3),
		"injection_rate": round(s.InjectionRate(), 3),
		"drop_rate":      round(s.DropRate(), 3),
	}

	return data
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int64(d.Seconds()))
	}
	if d < time.Hour {
		mins := int64(d.Minutes())
		secs := int64(d.Seconds()) % 60
		return fmt.Sprintf("%dm %ds", mins, secs)
	}
	hours := int64(d.Hours())
	mins := (int64(d.Minutes()) % 60)
	return fmt.Sprintf("%dh %dm", hours, mins)
}

func round(val float64, precision int) float64 {
	ratio := 1.0
	for i := 0; i < precision; i++ {
		ratio *= 10
	}
	return float64(int64(val*ratio+0.5)) / ratio
}

func formatTimeAgo(t time.Time) string {
	d := time.Since(t)
	if d < time.Second {
		return "just now"
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds ago", int64(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int64(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int64(d.Hours()))
	}
	days := int64(d.Hours() / 24)
	return fmt.Sprintf("%dd ago", days)
}
