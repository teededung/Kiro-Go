package proxy

import (
	"net/http"
	"strings"
)

// clientSessionIDFromRequest reads the client session identifier from proxy
// request headers. OpenCode sends X-Session-Id and x-session-affinity; Kiro CLI
// may send its own session headers on compatible clients.
func clientSessionIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	for _, key := range []string{
		"X-Session-Id",
		"x-session-affinity",
		"x-opencode-session",
	} {
		if v := strings.TrimSpace(r.Header.Get(key)); v != "" {
			return v
		}
	}
	return ""
}

func clientParentSessionIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get("x-parent-session-id"))
}