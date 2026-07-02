package proxy

import (
	"fmt"
	"kiro-go/logger"
	"sync"
)

const (
	contextDropMinInputTokens   = 80_000
	contextDropMinHistoryTurns  = 10
	contextDropMinPctPoints     = 10.0
)

type usageBaseline struct {
	inputTokens     int
	historyMessages int
	contextPct      float64
	hadKiroTokens   bool
}

// usageBaselineTracker remembers the last successful request per account+model so
// sudden context or history drops can be surfaced in admin logs.
type usageBaselineTracker struct {
	mu   sync.Mutex
	last map[string]usageBaseline
}

func newUsageBaselineTracker() *usageBaselineTracker {
	return &usageBaselineTracker{last: make(map[string]usageBaseline)}
}

func usageBaselineKey(accountID, requestModel, sessionID string) string {
	key := accountID + "|" + requestModel
	if sessionID != "" {
		key += "|" + sessionID
	}
	return key
}

func (t *usageBaselineTracker) detectDrop(accountID, requestModel, sessionID string, inputTokens, historyMessages int, contextPct float64, contextWindow int, hadKiroTokens bool) string {
	if t == nil || accountID == "" || requestModel == "" {
		return ""
	}
	key := usageBaselineKey(accountID, requestModel, sessionID)

	t.mu.Lock()
	defer t.mu.Unlock()

	prev, ok := t.last[key]
	t.last[key] = usageBaseline{
		inputTokens:     inputTokens,
		historyMessages: historyMessages,
		contextPct:      contextPct,
		hadKiroTokens:   hadKiroTokens,
	}
	if !ok || prev.inputTokens <= 0 {
		return ""
	}

	var reasons []string
	if inputTokens > 0 && prev.inputTokens-inputTokens >= contextDropMinInputTokens {
		// Skip false positives when the previous row used an inflated client
		// estimate and this row reports authoritative Kiro context_usage.
		estimateInflation := hadKiroTokens && !prev.hadKiroTokens &&
			prev.inputTokens > inputTokens*contextUsageEstimateTrustRatio
		if !estimateInflation {
			reasons = append(reasons, fmt.Sprintf("input_tokens %d→%d", prev.inputTokens, inputTokens))
		}
	}
	if historyMessages >= 0 && prev.historyMessages-historyMessages >= contextDropMinHistoryTurns {
		reasons = append(reasons, fmt.Sprintf("history_messages %d→%d", prev.historyMessages, historyMessages))
	}
	if contextWindow > 0 && contextPct >= 0 && prev.contextPct-contextPct >= contextDropMinPctPoints {
		reasons = append(reasons, fmt.Sprintf("context %.1f%%→%.1f%%", prev.contextPct, contextPct))
	}
	if len(reasons) == 0 {
		return ""
	}

	warning := "upstream context drop suspected: " + joinReasons(reasons)
	logger.Warnf("[ContextUsage] %s account=%s model=%s", warning, accountID, requestModel)
	return warning
}

func joinReasons(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		out := parts[0]
		for i := 1; i < len(parts); i++ {
			out += "; " + parts[i]
		}
		return out
	}
}

func contextPercent(inputTokens, contextWindow int) float64 {
	if contextWindow <= 0 || inputTokens <= 0 {
		return 0
	}
	return float64(inputTokens) * 100 / float64(contextWindow)
}