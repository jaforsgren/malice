package runner

import (
	"context"
	"net/http"

	"github.com/johanforsgren/malice/internal/config"
)

// ActionExecutor executes failure injection actions
type ActionExecutor interface {
	// Execute performs action in non-HTTP context.
	// Returns error if action fails or context is cancelled.
	// Used for actions like: delay, kill, timeout
	Execute(ctx context.Context, action *config.Action, ruleName string) error

	// ExecuteHTTP performs action in HTTP context with response writer.
	// Returns ActionResult describing how to handle HTTP response.
	// Used for actions like: error, throttle, corrupt, abort, drop
	ExecuteHTTP(ctx context.Context, action *config.Action, ruleName string, w http.ResponseWriter) *ActionResult
}
