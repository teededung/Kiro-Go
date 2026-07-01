package proxy

import "testing"

func TestResolveEffort(t *testing.T) {
	tests := []struct {
		model     string
		requested string
		want      string
	}{
		{"claude-sonnet-5", "max", "max"},
		{"claude-sonnet-5", "xhigh", "xhigh"},
		{"claude-sonnet-4.6", "xhigh", "max"},
		{"claude-sonnet-4.6", "high", "high"},
		{"claude-haiku-4.5", "medium", ""},
		{"claude-sonnet-5", "enabled", ""},
	}
	for _, tc := range tests {
		if got := ResolveEffort(tc.model, tc.requested); got != tc.want {
			t.Fatalf("ResolveEffort(%q, %q) = %q, want %q", tc.model, tc.requested, got, tc.want)
		}
	}
}

func TestBudgetToEffort(t *testing.T) {
	tests := []struct {
		budget int
		want   string
	}{
		{0, EffortMedium},
		{8192, EffortLow},
		{16384, EffortMedium},
		{20000, EffortHigh},
		{32768, EffortMax},
	}
	for _, tc := range tests {
		if got := budgetToEffort(tc.budget); got != tc.want {
			t.Fatalf("budgetToEffort(%d) = %q, want %q", tc.budget, got, tc.want)
		}
	}
}

func TestThinkingDeliveryUsesNativeEffortForSonnet5(t *testing.T) {
	effort, legacy := thinkingDelivery("claude-sonnet-5", true, "", 32768)
	if legacy {
		t.Fatal("expected native effort path for claude-sonnet-5")
	}
	if effort != EffortMax {
		t.Fatalf("expected max effort, got %q", effort)
	}
}

func TestThinkingDeliveryFallsBackToLegacyForHaiku(t *testing.T) {
	effort, legacy := thinkingDelivery("claude-haiku-4.5", true, "", 32768)
	if !legacy {
		t.Fatal("expected legacy XML path for unsupported model")
	}
	if effort != "" {
		t.Fatalf("expected empty effort, got %q", effort)
	}
}

func TestApplyThinkingEffortSetsPayloadField(t *testing.T) {
	payload := &KiroPayload{}
	applyThinkingEffort(payload, EffortMax)
	if payload.AdditionalModelRequestFields == nil ||
		payload.AdditionalModelRequestFields.OutputConfig == nil ||
		payload.AdditionalModelRequestFields.OutputConfig.Effort != EffortMax {
		t.Fatalf("expected additionalModelRequestFields.output_config.effort=max, got %+v", payload.AdditionalModelRequestFields)
	}
}