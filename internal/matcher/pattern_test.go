package matcher

import "testing"

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		value     string
		wantMatch bool
	}{
		{
			name:      "exact match",
			pattern:   "/api/users",
			value:     "/api/users",
			wantMatch: true,
		},
		{
			name:      "no match",
			pattern:   "/api/users",
			value:     "/api/orders",
			wantMatch: false,
		},
		{
			name:      "wildcard match all",
			pattern:   "*",
			value:     "/anything",
			wantMatch: true,
		},
		{
			name:      "wildcard prefix",
			pattern:   "/api/*",
			value:     "/api/users",
			wantMatch: true,
		},
		{
			name:      "wildcard prefix deep",
			pattern:   "/api/*",
			value:     "/api/users/123",
			wantMatch: true,
		},
		{
			name:      "wildcard prefix no match",
			pattern:   "/api/*",
			value:     "/public/data",
			wantMatch: false,
		},
		{
			name:      "wildcard suffix",
			pattern:   "*.json",
			value:     "data.json",
			wantMatch: true,
		},
		{
			name:      "wildcard suffix no match",
			pattern:   "*.json",
			value:     "data.xml",
			wantMatch: false,
		},
		{
			name:      "wildcard middle",
			pattern:   "/api/*/details",
			value:     "/api/users/details",
			wantMatch: true,
		},
		{
			name:      "wildcard middle no match",
			pattern:   "/api/*/details",
			value:     "/api/users/summary",
			wantMatch: false,
		},
		{
			name:      "multiple wildcards",
			pattern:   "/api/*/users/*",
			value:     "/api/v1/users/123",
			wantMatch: true,
		},
		{
			name:      "Bearer token pattern",
			pattern:   "Bearer *",
			value:     "Bearer abc123",
			wantMatch: true,
		},
		{
			name:      "Bearer token no match",
			pattern:   "Bearer *",
			value:     "Basic abc123",
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchPattern(tt.pattern, tt.value)
			if got != tt.wantMatch {
				t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.value, got, tt.wantMatch)
			}
		})
	}
}

func TestMatchPathPattern(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		path      string
		wantMatch bool
	}{
		{
			name:      "exact path",
			pattern:   "/health",
			path:      "/health",
			wantMatch: true,
		},
		{
			name:      "api wildcard",
			pattern:   "/api/*",
			path:      "/api/users",
			wantMatch: true,
		},
		{
			name:      "api wildcard deep",
			pattern:   "/api/*",
			path:      "/api/users/123/profile",
			wantMatch: true,
		},
		{
			name:      "root wildcard",
			pattern:   "/*",
			path:      "/anything",
			wantMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchPathPattern(tt.pattern, tt.path)
			if got != tt.wantMatch {
				t.Errorf("matchPathPattern(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.wantMatch)
			}
		})
	}
}

func TestMatchMethod(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		allowedMethods []string
		wantMatch      bool
	}{
		{
			name:           "empty list matches all",
			method:         "GET",
			allowedMethods: []string{},
			wantMatch:      true,
		},
		{
			name:           "method in list",
			method:         "POST",
			allowedMethods: []string{"POST", "PUT"},
			wantMatch:      true,
		},
		{
			name:           "method not in list",
			method:         "DELETE",
			allowedMethods: []string{"POST", "PUT"},
			wantMatch:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchMethod(tt.method, tt.allowedMethods)
			if got != tt.wantMatch {
				t.Errorf("matchMethod(%q, %v) = %v, want %v", tt.method, tt.allowedMethods, got, tt.wantMatch)
			}
		})
	}
}

func TestMatchPath(t *testing.T) {
	tests := []struct {
		name      string
		paths     []string
		reqPath   string
		wantMatch bool
	}{
		{
			name:      "empty list matches all",
			paths:     []string{},
			reqPath:   "/any/path",
			wantMatch: true,
		},
		{
			name:      "exact match in list",
			paths:     []string{"/api/users", "/api/orders"},
			reqPath:   "/api/users",
			wantMatch: true,
		},
		{
			name:      "wildcard match in list",
			paths:     []string{"/api/*", "/public/*"},
			reqPath:   "/api/users/123",
			wantMatch: true,
		},
		{
			name:      "no match in list",
			paths:     []string{"/api/*", "/public/*"},
			reqPath:   "/private/data",
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchPath(tt.paths, tt.reqPath)
			if got != tt.wantMatch {
				t.Errorf("matchPath(%v, %q) = %v, want %v", tt.paths, tt.reqPath, got, tt.wantMatch)
			}
		})
	}
}

func TestMatchHeaders(t *testing.T) {
	tests := []struct {
		name           string
		required       map[string]string
		requestHeaders map[string]string
		wantMatch      bool
	}{
		{
			name:           "empty required matches all",
			required:       map[string]string{},
			requestHeaders: map[string]string{"Any": "header"},
			wantMatch:      true,
		},
		{
			name:           "exact header match",
			required:       map[string]string{"Content-Type": "application/json"},
			requestHeaders: map[string]string{"Content-Type": "application/json"},
			wantMatch:      true,
		},
		{
			name:           "case insensitive header key",
			required:       map[string]string{"content-type": "application/json"},
			requestHeaders: map[string]string{"Content-Type": "application/json"},
			wantMatch:      true,
		},
		{
			name:           "wildcard header value",
			required:       map[string]string{"Authorization": "Bearer *"},
			requestHeaders: map[string]string{"Authorization": "Bearer abc123"},
			wantMatch:      true,
		},
		{
			name:           "wildcard header value no match",
			required:       map[string]string{"Authorization": "Bearer *"},
			requestHeaders: map[string]string{"Authorization": "Basic abc123"},
			wantMatch:      false,
		},
		{
			name:           "missing required header",
			required:       map[string]string{"X-Custom": "value"},
			requestHeaders: map[string]string{"Content-Type": "application/json"},
			wantMatch:      false,
		},
		{
			name: "multiple headers match",
			required: map[string]string{
				"Content-Type": "application/json",
				"X-API-Key":    "*",
			},
			requestHeaders: map[string]string{
				"Content-Type": "application/json",
				"X-API-Key":    "secret123",
			},
			wantMatch: true,
		},
		{
			name: "multiple headers partial match",
			required: map[string]string{
				"Content-Type": "application/json",
				"X-API-Key":    "*",
			},
			requestHeaders: map[string]string{
				"Content-Type": "application/json",
			},
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchHeaders(tt.required, tt.requestHeaders)
			if got != tt.wantMatch {
				t.Errorf("matchHeaders(%v, %v) = %v, want %v", tt.required, tt.requestHeaders, got, tt.wantMatch)
			}
		})
	}
}

func TestMatchQueryParams(t *testing.T) {
	tests := []struct {
		name          string
		required      map[string]string
		requestParams map[string]string
		wantMatch     bool
	}{
		{
			name:          "empty required matches all",
			required:      map[string]string{},
			requestParams: map[string]string{"any": "param"},
			wantMatch:     true,
		},
		{
			name:          "exact param match",
			required:      map[string]string{"version": "2"},
			requestParams: map[string]string{"version": "2"},
			wantMatch:     true,
		},
		{
			name:          "wildcard param value",
			required:      map[string]string{"api_key": "test-*"},
			requestParams: map[string]string{"api_key": "test-123"},
			wantMatch:     true,
		},
		{
			name:          "wildcard param value no match",
			required:      map[string]string{"api_key": "test-*"},
			requestParams: map[string]string{"api_key": "prod-123"},
			wantMatch:     false,
		},
		{
			name:          "missing required param",
			required:      map[string]string{"filter": "active"},
			requestParams: map[string]string{"sort": "name"},
			wantMatch:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchQueryParams(tt.required, tt.requestParams)
			if got != tt.wantMatch {
				t.Errorf("matchQueryParams(%v, %v) = %v, want %v", tt.required, tt.requestParams, got, tt.wantMatch)
			}
		})
	}
}
