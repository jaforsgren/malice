package runner

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
)

func (r *Runner) CorruptResponse(resp *http.Response, mode string, rate float64) error {
	if mode == "" {
		mode = "truncate"
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error().Err(err).Msg("failed to read response body for corruption")
		return err
	}
	resp.Body.Close()

	var corrupted []byte
	originalSize := len(body)

	switch mode {
	case "flip_bits":
		corrupted = r.flipBits(body, rate)
	case "truncate":
		corrupted = r.truncate(body)
	case "insert_garbage":
		corrupted = r.insertGarbage(body, rate)
	default:
		logger.Warn().
			Str("mode", mode).
			Msg("unknown corruption mode, using truncate")
		corrupted = r.truncate(body)
	}

	bytesCorrupted := 0
	if mode == "flip_bits" || mode == "insert_garbage" {
		for i := range corrupted {
			if i < len(body) {
				if corrupted[i] != body[i] {
					bytesCorrupted++
				}
			} else {
				bytesCorrupted++
			}
		}
	}

	logger.Info().
		Str("mode", mode).
		Float64("rate", rate).
		Int("original_size", originalSize).
		Int("corrupted_size", len(corrupted)).
		Int("bytes_corrupted", bytesCorrupted).
		Msg("response corrupted")

	resp.ContentLength = int64(len(corrupted))
	resp.Header.Set("Content-Length", strconv.Itoa(len(corrupted)))
	resp.Body = io.NopCloser(bytes.NewReader(corrupted))

	return nil
}

func (r *Runner) flipBits(body []byte, rate float64) []byte {
	if rate <= 0 {
		return body
	}
	if rate > 1.0 {
		rate = 1.0
	}

	result := make([]byte, len(body))
	copy(result, body)

	for i := range result {
		if r.rng.Float64() < rate {
			result[i] ^= byte(r.rng.Intn(256))
		}
	}

	return result
}

func (r *Runner) truncate(body []byte) []byte {
	if len(body) == 0 {
		return body
	}

	cutPos := r.rng.Intn(len(body))
	return body[:cutPos]
}

func (r *Runner) insertGarbage(body []byte, rate float64) []byte {
	if rate <= 0 {
		return body
	}
	if rate > 1.0 {
		rate = 1.0
	}

	result := make([]byte, 0, len(body)*2)

	for i := range body {
		if r.rng.Float64() < rate {
			garbage := byte(r.rng.Intn(256))
			result = append(result, garbage)
		}
		result = append(result, body[i])
	}

	return result
}
