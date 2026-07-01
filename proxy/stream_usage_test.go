package proxy

import "testing"

func TestResolveStreamInputTokensMetadataWinsOverContextUsage(t *testing.T) {
	snap := StreamUsageSnapshot{
		StreamInputTokens:  348_000,
		StreamOutputTokens: 1_200,
		HasMetadata:        true,
		HasContextUsage:    true,
		ContextUsagePct:    21,
	}
	got, source := ResolveStreamInputTokens(snap, 50_000, "claude-opus-4.8")
	if got != 348_000 {
		t.Fatalf("input = %d, want 348000", got)
	}
	if source != usageSourceMetadata {
		t.Fatalf("source = %q, want metadata", source)
	}
}

func TestResolveStreamInputTokensMeteringWinsOverContextUsage(t *testing.T) {
	snap := StreamUsageSnapshot{
		StreamInputTokens:  290_000,
		StreamOutputTokens: 800,
		HasMetering:        true,
		HasContextUsage:    true,
		ContextUsagePct:    21,
	}
	got, source := ResolveStreamInputTokens(snap, 0, "claude-opus-4.8")
	if got != 290_000 {
		t.Fatalf("input = %d, want 290000", got)
	}
	if source != usageSourceMetering {
		t.Fatalf("source = %q, want metering", source)
	}
}

func TestResolveStreamInputTokensEstimateWinsWhenHigherThanContextUsage(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasContextUsage: true,
		ContextUsagePct: 2,
	}
	got, source := ResolveStreamInputTokens(snap, 42_000, "claude-opus-4.8")
	if got != 42_000 {
		t.Fatalf("input = %d, want 42000", got)
	}
	if source != usageSourceEstimated {
		t.Fatalf("source = %q, want estimated", source)
	}
}

func TestResolveStreamInputTokensContextUsageWinsWhenHigherThanEstimate(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasContextUsage: true,
		ContextUsagePct: 10.8,
	}
	got, source := ResolveStreamInputTokens(snap, 77_184, "claude-opus-4.8")
	if got != 108_000 {
		t.Fatalf("input = %d, want 108000", got)
	}
	if source != usageSourceContextUsage {
		t.Fatalf("source = %q, want context_usage", source)
	}
}

func TestResolveStreamInputTokensTrustsKiroWhenEstimateExplodesAfterCompaction(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasContextUsage: true,
		ContextUsagePct: 7.15,
	}
	got, source := ResolveStreamInputTokens(snap, 1_187_338, "claude-opus-4.8")
	if got != 71_500 {
		t.Fatalf("input = %d, want 71500", got)
	}
	if source != usageSourceContextUsage {
		t.Fatalf("source = %q, want context_usage", source)
	}
}

func TestResolveStreamInputTokensEstimateWinsWhenKiroUnderReportsModestly(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasContextUsage: true,
		ContextUsagePct: 21,
	}
	got, source := ResolveStreamInputTokens(snap, 404_463, "claude-opus-4.8")
	if got != 404_463 {
		t.Fatalf("input = %d, want 404463", got)
	}
	if source != usageSourceEstimated {
		t.Fatalf("source = %q, want estimated", source)
	}
}

func TestResolveStreamInputTokensEmptyMetadataFallsBackToEstimate(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasMetadata:     true,
		HasContextUsage: true,
		ContextUsagePct: 21,
	}
	got, source := ResolveStreamInputTokens(snap, 404_463, "claude-opus-4.8")
	if got != 404_463 {
		t.Fatalf("input = %d, want 404463", got)
	}
	if source != usageSourceEstimated {
		t.Fatalf("source = %q, want estimated", source)
	}
}

func TestResolveStreamInputTokensContextUsageFallback(t *testing.T) {
	snap := StreamUsageSnapshot{
		HasContextUsage: true,
		ContextUsagePct:   21,
	}
	got, source := ResolveStreamInputTokens(snap, 0, "claude-opus-4.8")
	if got != 210_000 {
		t.Fatalf("input = %d, want 210000", got)
	}
	if source != usageSourceContextUsage {
		t.Fatalf("source = %q, want context_usage", source)
	}
}

func TestResolveStreamOutputTokensPrefersStream(t *testing.T) {
	snap := StreamUsageSnapshot{StreamOutputTokens: 900}
	if got := ResolveStreamOutputTokens(snap, 12); got != 900 {
		t.Fatalf("output = %d, want 900", got)
	}
}