package matcher

import (
	"github.com/johanforsgren/malice/internal/config"
)

type Request struct {
	ID          string
	Method      string
	Path        string
	RemoteAddr  string
	Headers     map[string]string
	QueryParams map[string]string
	Body        []byte
}

type MatchResult struct {
	Matched   bool
	RuleName  string
	Rule      *config.Rule
	Injected  bool
	Reason    string
	RandValue float64
}
