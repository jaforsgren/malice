package log

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type contextKey string

const requestIDKey contextKey = "request_id"

type Logger = zerolog.Logger

const (
	ComponentCLI             = "cli"
	ComponentConfig          = "config"
	ComponentMatcher         = "matcher"
	ComponentRunner          = "runner"
	ComponentProxy           = "proxy"
	ComponentHTTP            = "http"
	ComponentTarget          = "target"
	ComponentFaultProcess    = "fault.process"
	ComponentFaultNetwork    = "fault.network"
	ComponentFaultDisk       = "fault.disk"
	ComponentFaultResource   = "fault.resource"
)

func init() {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	zerolog.TimestampFieldName = "timestamp"
	zerolog.LevelFieldName = "level"
	zerolog.MessageFieldName = "message"
}

func Init() {
	level := getLogLevel()
	zerolog.SetGlobalLevel(level)

	if isPrettyMode() {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		})
	} else {
		log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
	}
}

func getLogLevel() zerolog.Level {
	levelStr := os.Getenv("MALICE_LOG_LEVEL")
	if levelStr == "" {
		return zerolog.InfoLevel
	}

	level, err := zerolog.ParseLevel(levelStr)
	if err != nil {
		return zerolog.InfoLevel
	}

	return level
}

func isPrettyMode() bool {
	return os.Getenv("MALICE_LOG_PRETTY") == "true"
}

func With(component string) zerolog.Logger {
	return log.With().Str("component", component).Logger()
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

func WithRequest(r *http.Request) zerolog.Logger {
	logger := log.With().Logger()

	if requestID := GetRequestID(r.Context()); requestID != "" {
		logger = logger.With().Str("request_id", requestID).Logger()
	}

	return logger
}

func SanitizeAuthHeader(header string) string {
	if header == "" {
		return ""
	}
	if len(header) > 10 {
		return header[:10] + "***"
	}
	return "***"
}
