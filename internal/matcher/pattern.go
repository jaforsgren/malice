package matcher

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func matchPattern(pattern, value string) bool {
	if pattern == value {
		return true
	}

	if !strings.Contains(pattern, "*") {
		return false
	}

	return matchWildcard(pattern, value)
}

func matchWildcard(pattern, value string) bool {
	if pattern == "*" {
		return true
	}

	parts := strings.Split(pattern, "*")

	if len(parts) == 1 {
		return pattern == value
	}

	idx := 0

	for i, part := range parts {
		if part == "" {
			continue
		}

		pos := strings.Index(value[idx:], part)
		if pos == -1 {
			return false
		}

		if i == 0 && pos != 0 {
			return false
		}

		idx += pos + len(part)
	}

	if !strings.HasSuffix(pattern, "*") && idx != len(value) {
		return false
	}

	return true
}

func matchPathPattern(pattern, path string) bool {
	return matchPattern(pattern, path)
}

func matchHeaderValue(pattern, value string) bool {
	return matchPattern(strings.ToLower(pattern), strings.ToLower(value))
}

func matchQueryParamValue(pattern, value string) bool {
	return matchPattern(pattern, value)
}

func matchMethod(method string, allowedMethods []string) bool {
	if len(allowedMethods) == 0 {
		return true
	}

	for _, m := range allowedMethods {
		if m == method {
			return true
		}
	}

	return false
}

func matchPath(paths []string, requestPath string) bool {
	if len(paths) == 0 {
		return true
	}

	for _, pattern := range paths {
		if matchPathPattern(pattern, requestPath) {
			return true
		}
	}

	return false
}

func matchHeaders(required map[string]string, requestHeaders map[string]string) bool {
	if len(required) == 0 {
		return true
	}

	lowerHeaders := make(map[string]string)
	for k, v := range requestHeaders {
		lowerHeaders[strings.ToLower(k)] = v
	}

	for key, pattern := range required {
		value, exists := lowerHeaders[strings.ToLower(key)]
		if !exists {
			return false
		}

		if !matchHeaderValue(pattern, value) {
			return false
		}
	}

	return true
}

func matchQueryParams(required map[string]string, requestParams map[string]string) bool {
	if len(required) == 0 {
		return true
	}

	for key, pattern := range required {
		value, exists := requestParams[key]
		if !exists {
			return false
		}

		if !matchQueryParamValue(pattern, value) {
			return false
		}
	}

	return true
}

func matchBodyHash(expectedHash string, body []byte) bool {
	if expectedHash == "" {
		return true
	}

	hash := sha256.Sum256(body)
	actualHash := hex.EncodeToString(hash[:])

	return actualHash == expectedHash
}
