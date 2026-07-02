package proxy

import "testing"

func TestUsageBaselineTrackerDetectsInputAndHistoryDrop(t *testing.T) {
	tracker := newUsageBaselineTracker()
	tracker.detectDrop("acc1", "claude-opus-4.8-thinking", "ses_test", 350_000, 327, 35, 1_000_000, true)

	warning := tracker.detectDrop("acc1", "claude-opus-4.8-thinking", "ses_test", 208_000, 311, 20.8, 1_000_000, true)
	if warning == "" {
		t.Fatal("expected context drop warning")
	}
	if !containsAll(warning, "input_tokens 350000→208000", "history_messages 327→311") {
		t.Fatalf("unexpected warning: %q", warning)
	}
}

func TestUsageBaselineTrackerSkipsEstimateInflationFalsePositive(t *testing.T) {
	tracker := newUsageBaselineTracker()
	tracker.detectDrop("acc1", "claude-opus-4.8-thinking", "ses_test", 693_422, 666, 69.3, 1_000_000, false)

	warning := tracker.detectDrop("acc1", "claude-opus-4.8-thinking", "ses_test", 182_577, 667, 18.3, 1_000_000, true)
	if warning != "" {
		t.Fatalf("expected no warning for estimate→kiro switch, got %q", warning)
	}
}

func TestUsageBaselineTrackerNoWarningOnFirstRequest(t *testing.T) {
	tracker := newUsageBaselineTracker()
	if warning := tracker.detectDrop("acc1", "model", "ses_test", 100_000, 10, 10, 1_000_000, false); warning != "" {
		t.Fatalf("first request should not warn, got %q", warning)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsSubstring(s, p) {
			return false
		}
	}
	return true
}

func containsSubstring(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexSubstring(s, sub) >= 0)
}

func indexSubstring(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}