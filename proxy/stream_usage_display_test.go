package proxy

import "testing"

func TestPreferredContextDisplayTokensPrefersKiro(t *testing.T) {
	if got := preferredContextDisplayTokens(802_501, 348_628); got != 348_628 {
		t.Fatalf("expected kiro tokens, got %d", got)
	}
	if got := preferredContextDisplayTokens(693_422, 0); got != 693_422 {
		t.Fatalf("expected input tokens fallback, got %d", got)
	}
}