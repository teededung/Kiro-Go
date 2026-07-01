package proxy

import (
	"net/http"
	"testing"
)

func TestClientSessionIDFromRequestPrefersXSessionId(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	r.Header.Set("X-Session-Id", "ses_main")
	r.Header.Set("x-session-affinity", "ses_affinity")
	got := clientSessionIDFromRequest(r)
	if got != "ses_main" {
		t.Fatalf("session = %q, want ses_main", got)
	}
}

func TestClientSessionIDFromRequestFallsBackToAffinity(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	r.Header.Set("x-session-affinity", "ses_affinity")
	got := clientSessionIDFromRequest(r)
	if got != "ses_affinity" {
		t.Fatalf("session = %q, want ses_affinity", got)
	}
}

func TestClientParentSessionIDFromRequest(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	r.Header.Set("x-parent-session-id", "ses_parent")
	got := clientParentSessionIDFromRequest(r)
	if got != "ses_parent" {
		t.Fatalf("parent = %q, want ses_parent", got)
	}
}