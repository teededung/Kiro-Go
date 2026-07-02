package proxy

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestParseRetryAfterHeaderSeconds(t *testing.T) {
	if got := parseRetryAfterHeader("60"); got != 60*time.Second {
		t.Fatalf("expected 60s, got %v", got)
	}
}

func TestParseRetryAfterHeaderHTTPDate(t *testing.T) {
	retryAt := time.Now().Add(90 * time.Second).UTC().Format(http.TimeFormat)
	got := parseRetryAfterHeader(retryAt)
	if got < 85*time.Second || got > 95*time.Second {
		t.Fatalf("expected ~90s, got %v", got)
	}
}

func TestKiroRateLimitErrorMessage(t *testing.T) {
	err := &KiroRateLimitError{
		Endpoint:   "Kiro IDE",
		RetryAfter: 45 * time.Second,
		Body:       `{"message":"Too Many Requests"}`,
	}
	msg := err.Error()
	for _, want := range []string{"HTTP 429", "Kiro IDE", "retry after 45s", "Too Many Requests"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected %q in %q", want, msg)
		}
	}
	if !isQuotaErrorMessage(msg) {
		t.Fatalf("expected quota classifier to match rate limit message")
	}
}

func TestOpenAIUpstreamErrorMapsRateLimit(t *testing.T) {
	err := &KiroRateLimitError{Endpoint: "AmazonQ"}
	status, errType := openAIUpstreamError(err)
	if status != http.StatusTooManyRequests || errType != "rate_limit_error" {
		t.Fatalf("unexpected mapping: status=%d type=%s", status, errType)
	}
}