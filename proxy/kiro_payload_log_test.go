package proxy

import (
	"strings"
	"testing"
)

func TestFormatKiroPayloadForLogNativeEffortOnly(t *testing.T) {
	payload := &KiroPayload{}
	payload.ConversationState.CurrentMessage.UserInputMessage.ModelID = "claude-opus-4.8"
	applyThinkingEffort(payload, EffortMax)

	out := formatKiroPayloadForLog(payload)
	if strings.Contains(out, "<thinking_mode>") {
		t.Fatalf("summary should not contain legacy XML tags, got %q", out)
	}
	if !strings.Contains(out, `"thinkingMode": "native_effort"`) {
		t.Fatalf("expected native_effort mode, got %q", out)
	}
	if !strings.Contains(out, `"effort": "max"`) {
		t.Fatalf("expected effort max in summary, got %q", out)
	}
	if strings.Contains(out, `"legacyThinkingXMLInPrompt": true`) {
		t.Fatalf("expected legacyThinkingXMLInPrompt false, got %q", out)
	}
}

func TestBuildKiroPayloadLogSummaryCachePoints(t *testing.T) {
	payload := &KiroPayload{}
	payload.ConversationState.History = []KiroHistoryMessage{
		{
			UserInputMessage: &KiroUserInputMessage{
				Content:    "system",
				CachePoint: defaultKiroCachePoint(),
			},
		},
	}
	payload.ConversationState.CurrentMessage.UserInputMessage = KiroUserInputMessage{
		ModelID: "claude-sonnet-4-6",
		Content: "hi",
		UserInputMessageContext: &UserInputMessageContext{
			Tools: []KiroToolWrapper{
				newKiroToolWrapper("t", "d", map[string]interface{}{"type": "object"}),
				{CachePoint: defaultKiroCachePoint()},
			},
		},
	}

	summary := buildKiroPayloadLogSummary(payload)
	if summary.CachePoints.System != 1 {
		t.Fatalf("system cache points = %d, want 1", summary.CachePoints.System)
	}
	if summary.CachePoints.Tools != 1 {
		t.Fatalf("tool cache points = %d, want 1", summary.CachePoints.Tools)
	}
	if summary.CachePoints.Total != 2 {
		t.Fatalf("total cache points = %d, want 2", summary.CachePoints.Total)
	}
	if summary.ToolCount != 1 {
		t.Fatalf("tool count = %d, want 1", summary.ToolCount)
	}
	if summary.UpstreamBytes <= 0 {
		t.Fatalf("expected upstream bytes > 0")
	}
}

func TestFormatKiroPayloadForLogLegacyXMLOnly(t *testing.T) {
	payload := &KiroPayload{}
	payload.ConversationState.CurrentMessage.UserInputMessage.ModelID = "claude-haiku-4.5"
	payload.ConversationState.History = []KiroHistoryMessage{
		{
			UserInputMessage: &KiroUserInputMessage{
				Content: buildThinkingModePrompt(16384),
			},
		},
	}

	out := formatKiroPayloadForLog(payload)
	if !strings.Contains(out, `"thinkingMode": "legacy_xml"`) {
		t.Fatalf("expected legacy_xml mode, got %q", out)
	}
	if strings.Contains(out, "additionalModelRequestFields") {
		t.Fatalf("legacy model should not include additionalModelRequestFields, got %q", out)
	}
	if !strings.Contains(out, `"legacyThinkingXMLInPrompt": true`) {
		t.Fatalf("expected legacyThinkingXMLInPrompt true, got %q", out)
	}
}