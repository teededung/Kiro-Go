package proxy

import (
	"encoding/json"
	"strings"
	"sync"
)

const (
	compactionSummaryMarker = "Create a new anchored summary"
	compactionPostMinDrop   = 30
	compactionPostMaxHist   = 25
	compactionPostMinPrev   = 50
)

type compactionTracker struct {
	mu          sync.Mutex
	lastHistory map[string]int
}

func newCompactionTracker() *compactionTracker {
	return &compactionTracker{lastHistory: make(map[string]int)}
}

func (t *compactionTracker) classify(sessionID, clientPayloadSummary string, historyMessages int) (compactionRequest, postCompaction bool) {
	if t == nil {
		return false, false
	}
	preview := extractClientLastUserPreview(clientPayloadSummary)
	if strings.Contains(preview, compactionSummaryMarker) ||
		strings.Contains(strings.ToLower(preview), "anchored summary from the conversation") {
		compactionRequest = true
	}

	if sessionID == "" {
		return compactionRequest, false
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	prev := t.lastHistory[sessionID]
	t.lastHistory[sessionID] = historyMessages

	if prev >= compactionPostMinPrev &&
		historyMessages <= compactionPostMaxHist &&
		prev-historyMessages >= compactionPostMinDrop {
		postCompaction = true
	}
	return compactionRequest, postCompaction
}

func extractClientLastUserPreview(clientPayloadSummary string) string {
	if clientPayloadSummary == "" {
		return ""
	}
	var summary clientPayloadLogSummary
	if err := json.Unmarshal([]byte(clientPayloadSummary), &summary); err != nil {
		return ""
	}
	return summary.LastUserPreview
}