package config

type Config struct {
	Version  string   `yaml:"version"`
	Defaults Defaults `yaml:"defaults"`
	Rules    []Rule   `yaml:"rules"`
}

type Defaults struct {
	Enabled     bool    `yaml:"enabled"`
	Probability float64 `yaml:"probability"`
}

type Rule struct {
	Name        string   `yaml:"name"`
	Enabled     bool     `yaml:"enabled"`
	Matcher     Matcher  `yaml:"matcher"`
	Probability float64  `yaml:"probability"`
	Action      Action   `yaml:"action"`
}

type Matcher struct {
	Methods        []string          `yaml:"methods"`
	Paths          []string          `yaml:"paths"`
	Headers        map[string]string `yaml:"headers"`
	QueryParams    map[string]string `yaml:"query_params"`
	Body           *BodyMatcher      `yaml:"body"`
	BodyHashSHA256 string            `yaml:"body_hash_sha256"`
}

type BodyMatcher struct {
	JSONPath string      `yaml:"json_path"`
	Operator string      `yaml:"operator"`
	Value    interface{} `yaml:"value"`
}

type Action struct {
	Type string `yaml:"type"`

	Duration    string `yaml:"duration"`
	DurationMin string `yaml:"duration_min"`
	DurationMax string `yaml:"duration_max"`

	StatusCode      int               `yaml:"status_code"`
	Body            string            `yaml:"body"`
	ResponseHeaders map[string]string `yaml:"headers"`

	Timing string `yaml:"timing"`

	BytesPerSecond int64 `yaml:"bytes_per_second"`

	Strategy string  `yaml:"strategy"`
	Mode     string  `yaml:"mode"`
	Rate     float64 `yaml:"rate"`

	ExitCode     int    `yaml:"exit_code"`
	GracePeriod  string `yaml:"grace_period"`

	Choices []Action `yaml:"choices"`
}
