package proxy

import "math"

const (
	usageSourceMetadata     = "metadata"
	usageSourceMetering     = "metering"
	usageSourceEstimated    = "estimated"
	usageSourceContextUsage = "context_usage"
	usageSourceUnknown      = ""
)

// StreamUsageSnapshot captures token usage signals collected while parsing a
// Kiro event stream. Priority when resolving input tokens (kirocc-aligned):
// metadata/metering stream counts > client estimate > contextUsagePercentage.
type StreamUsageSnapshot struct {
	StreamInputTokens  int
	StreamOutputTokens int
	HasMetadata        bool
	HasMetering        bool
	HasContextUsage    bool
	ContextUsagePct    float64
}

// ResolveStreamInputTokens picks the best input-token count for client usage
// reporting and returns the source label for admin logs.
func ResolveStreamInputTokens(snap StreamUsageSnapshot, estimatedInput int, model string) (int, string) {
	if snap.StreamInputTokens > 0 || snap.StreamOutputTokens > 0 {
		source := usageSourceMetering
		if snap.HasMetadata {
			source = usageSourceMetadata
		}
		return snap.StreamInputTokens, source
	}
	kiroInput := 0
	if snap.HasContextUsage {
		kiroInput = inputTokensFromContextUsage(snap.ContextUsagePct, model)
	}
	if estimatedInput > 0 && kiroInput > 0 {
		// Kiro often under-reports modestly (e.g. 21% vs a 40% payload). When the
		// client estimate explodes — typical after OpenCode compaction sends a huge
		// one-shot summary while Kiro's stored history is already small — trust Kiro.
		if estimatedInput > kiroInput*contextUsageEstimateTrustRatio {
			return kiroInput, usageSourceContextUsage
		}
		if estimatedInput >= kiroInput {
			return estimatedInput, usageSourceEstimated
		}
		return kiroInput, usageSourceContextUsage
	}
	if estimatedInput > 0 {
		return estimatedInput, usageSourceEstimated
	}
	if kiroInput > 0 {
		return kiroInput, usageSourceContextUsage
	}
	return 0, usageSourceUnknown
}

// contextUsageEstimateTrustRatio is the max estimate/kiro multiplier before we
// treat the client estimate as inflated (post-compaction summary, etc.).
const contextUsageEstimateTrustRatio = 3

// preferredContextDisplayTokens picks the token count shown in admin context
// columns. Kiro context_usage is authoritative when present; otherwise fall
// back to the resolved input token count for the request.
func preferredContextDisplayTokens(inputTokens, kiroContextTokens int) int {
	if kiroContextTokens > 0 {
		return kiroContextTokens
	}
	return inputTokens
}

func inputTokensFromContextUsage(pct float64, model string) int {
	window := getContextWindowSize(model)
	if window <= 0 {
		return 0
	}
	clamped := math.Max(0, math.Min(100, pct))
	return int(clamped * float64(window) / 100.0)
}

// ResolveStreamOutputTokens returns stream output tokens when present, otherwise
// keeps any locally estimated output count already computed by the handler.
func ResolveStreamOutputTokens(snap StreamUsageSnapshot, estimatedOutput int) int {
	if snap.StreamOutputTokens > 0 {
		return snap.StreamOutputTokens
	}
	return estimatedOutput
}