// Package proxy implements an HTTP reverse proxy with failure injection.
//
// It coordinates request matching, action execution, and metrics recording
// while proxying HTTP traffic to a backend server.
//
// # Features
//
// The proxy includes:
//   - Panic recovery for resilience
//   - Request/response size limiting
//   - Chaos header injection (X-Malice-Injected)
//   - Graceful shutdown support
//
// # Basic Usage
//
//	proxy, err := proxy.New(&proxy.Config{
//		ListenAddr: ":8080",
//		TargetURL:  "http://backend:9000",
//		Rules:      cfg,
//	}, metricsCollector)
//
//	if err := proxy.Start(ctx); err != nil {
//		log.Fatal(err)
//	}
//
// # Safety Features
//
//   - Panics are recovered and logged
//   - Request bodies limited to 10MB
//   - Response bodies limited to 100MB
//   - Backend timeouts configured
//   - Headers flushed for streaming
//
// The proxy is safe for production use with appropriate configuration.
package proxy
