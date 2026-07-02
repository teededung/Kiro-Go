package proxy

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// KiroRateLimitError is returned when Kiro upstream responds with HTTP 429.
// It carries Retry-After when the upstream provides it.
type KiroRateLimitError struct {
	Endpoint   string
	RetryAfter time.Duration
	Body       string
}

func (e *KiroRateLimitError) Error() string {
	if e == nil {
		return "rate limited (HTTP 429)"
	}
	msg := fmt.Sprintf("rate limited on %s (HTTP 429)", e.Endpoint)
	if e.RetryAfter > 0 {
		secs := int(e.RetryAfter.Round(time.Second) / time.Second)
		if secs < 1 {
			secs = 1
		}
		msg += fmt.Sprintf(", retry after %ds", secs)
	}
	if body := strings.TrimSpace(e.Body); body != "" {
		msg += ": " + truncateLogError(body)
	}
	return msg
}

func newKiroRateLimitError(ep kiroEndpoint, resp *http.Response) error {
	if resp == nil {
		return &KiroRateLimitError{Endpoint: ep.Name}
	}
	body, _ := io.ReadAll(resp.Body)
	return &KiroRateLimitError{
		Endpoint:   ep.Name,
		RetryAfter: parseRetryAfterHeader(resp.Header.Get("Retry-After")),
		Body:       string(body),
	}
}

func parseRetryAfterHeader(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if retryAt, err := http.ParseTime(value); err == nil {
		if wait := time.Until(retryAt); wait > 0 {
			return wait
		}
	}
	return 0
}

func applyUpstreamRetryAfter(w http.ResponseWriter, err error) {
	var rateLimit *KiroRateLimitError
	if !errors.As(err, &rateLimit) || rateLimit.RetryAfter <= 0 {
		return
	}
	secs := int(rateLimit.RetryAfter.Round(time.Second) / time.Second)
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
}

func openAIUpstreamError(err error) (status int, errType string) {
	var rateLimit *KiroRateLimitError
	if errors.As(err, &rateLimit) {
		return http.StatusTooManyRequests, "rate_limit_error"
	}
	return http.StatusInternalServerError, "server_error"
}

func claudeUpstreamError(err error) (status int, errType string) {
	var rateLimit *KiroRateLimitError
	if errors.As(err, &rateLimit) {
		return http.StatusTooManyRequests, "rate_limit_error"
	}
	return http.StatusInternalServerError, "api_error"
}