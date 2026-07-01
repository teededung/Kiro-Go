package proxy

import "testing"

func TestEstimateKiroPayloadInputTokensCountsHistoryAndCurrentMessage(t *testing.T) {
	payload := &KiroPayload{}
	payload.ConversationState.History = []KiroHistoryMessage{
		{
			UserInputMessage: &KiroUserInputMessage{Content: "hello from history"},
		},
		{
			AssistantResponseMessage: &KiroAssistantResponseMessage{Content: "assistant reply"},
		},
	}
	payload.ConversationState.CurrentMessage.UserInputMessage = KiroUserInputMessage{
		Content: "current user turn",
	}

	got := estimateKiroPayloadInputTokens(payload)
	if got <= 0 {
		t.Fatalf("expected positive token estimate, got %d", got)
	}
}

func TestResolveUpstreamInputEstimatePrefersPayload(t *testing.T) {
	payload := &KiroPayload{}
	payload.ConversationState.CurrentMessage.UserInputMessage = KiroUserInputMessage{
		Content: "short",
	}

	got := resolveUpstreamInputEstimate(payload, 500_000)
	if got >= 500_000 {
		t.Fatalf("payload estimate = %d, want much less than client estimate", got)
	}
	if got <= 0 {
		t.Fatalf("payload estimate = %d, want positive", got)
	}
}