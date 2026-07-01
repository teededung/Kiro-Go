package proxy

import (
	"encoding/json"
	"strings"
)

const (
	thinkingModeOff    = "off"
	thinkingModeNative = "native_effort"
	thinkingModeLegacy = "legacy_xml"
)

type kiroCachePointCounts struct {
	System           int `json:"system,omitempty"`
	HistoryUser      int `json:"historyUser,omitempty"`
	HistoryAssistant int `json:"historyAssistant,omitempty"`
	Current          int `json:"current,omitempty"`
	Tools            int `json:"tools,omitempty"`
	Total            int `json:"total"`
}

type kiroPayloadLogSummary struct {
	ModelID                      string                        `json:"modelId"`
	ThinkingMode                 string                        `json:"thinkingMode"`
	AdditionalModelRequestFields *AdditionalModelRequestFields `json:"additionalModelRequestFields,omitempty"`
	LegacyThinkingXMLInPrompt    bool                          `json:"legacyThinkingXMLInPrompt"`
	HistoryMessages              int                           `json:"historyMessages"`
	HasTools                     bool                          `json:"hasTools"`
	ToolCount                    int                           `json:"toolCount,omitempty"`
	UpstreamBytes                int                           `json:"upstreamBytes,omitempty"`
	CachePoints                  kiroCachePointCounts          `json:"cachePoints,omitempty"`
	PayloadTruncated             bool                          `json:"payloadTruncated,omitempty"`
	HistoryDropped               int                           `json:"historyDropped,omitempty"`
}

func thinkingModeFromPayload(payload *KiroPayload) string {
	if payload == nil {
		return thinkingModeOff
	}
	if payload.AdditionalModelRequestFields != nil &&
		payload.AdditionalModelRequestFields.OutputConfig != nil &&
		payload.AdditionalModelRequestFields.OutputConfig.Effort != "" {
		return thinkingModeNative
	}
	if legacyThinkingXMLInKiroPayload(payload) {
		return thinkingModeLegacy
	}
	return thinkingModeOff
}

func legacyThinkingXMLInKiroPayload(payload *KiroPayload) bool {
	if payload == nil {
		return false
	}
	for _, h := range payload.ConversationState.History {
		if h.UserInputMessage == nil {
			continue
		}
		if containsThinkingXML(h.UserInputMessage.Content) {
			return true
		}
	}
	return containsThinkingXML(payload.ConversationState.CurrentMessage.UserInputMessage.Content)
}

func containsThinkingXML(s string) bool {
	return strings.Contains(s, "<thinking_mode>") || strings.Contains(s, "<max_thinking_length>")
}

func kiroPayloadHasTools(payload *KiroPayload) bool {
	return countKiroToolSpecs(payload) > 0
}

func countKiroToolSpecs(payload *KiroPayload) int {
	if payload == nil {
		return 0
	}
	total := 0
	countTools := func(wrappers []KiroToolWrapper) {
		for _, w := range wrappers {
			if w.ToolSpecification != nil {
				total++
			}
		}
	}
	if ctx := payload.ConversationState.CurrentMessage.UserInputMessage.UserInputMessageContext; ctx != nil {
		countTools(ctx.Tools)
	}
	for _, h := range payload.ConversationState.History {
		if h.UserInputMessage == nil || h.UserInputMessage.UserInputMessageContext == nil {
			continue
		}
		countTools(h.UserInputMessage.UserInputMessageContext.Tools)
	}
	return total
}

func countKiroCachePoints(payload *KiroPayload) kiroCachePointCounts {
	if payload == nil {
		return kiroCachePointCounts{}
	}
	var counts kiroCachePointCounts

	cur := payload.ConversationState.CurrentMessage.UserInputMessage
	if cur.CachePoint != nil {
		counts.Current++
	}
	if ctx := cur.UserInputMessageContext; ctx != nil {
		for _, tool := range ctx.Tools {
			if tool.CachePoint != nil {
				counts.Tools++
			}
		}
	}

	for i, h := range payload.ConversationState.History {
		if h.UserInputMessage != nil {
			if h.UserInputMessage.CachePoint != nil {
				if i == 0 {
					counts.System++
				} else {
					counts.HistoryUser++
				}
			}
			if ctx := h.UserInputMessage.UserInputMessageContext; ctx != nil {
				for _, tool := range ctx.Tools {
					if tool.CachePoint != nil {
						counts.Tools++
					}
				}
			}
		}
		if h.AssistantResponseMessage != nil && h.AssistantResponseMessage.CachePoint != nil {
			counts.HistoryAssistant++
		}
	}

	counts.Total = counts.System + counts.HistoryUser + counts.HistoryAssistant + counts.Current + counts.Tools
	return counts
}

func buildKiroPayloadLogSummary(payload *KiroPayload) kiroPayloadLogSummary {
	summary := kiroPayloadLogSummary{
		ThinkingMode: thinkingModeOff,
	}
	if payload == nil {
		return summary
	}

	summary.ModelID = payload.ConversationState.CurrentMessage.UserInputMessage.ModelID
	summary.ThinkingMode = thinkingModeFromPayload(payload)
	summary.LegacyThinkingXMLInPrompt = legacyThinkingXMLInKiroPayload(payload)
	summary.HistoryMessages = len(payload.ConversationState.History)
	summary.ToolCount = countKiroToolSpecs(payload)
	summary.HasTools = summary.ToolCount > 0
	summary.UpstreamBytes = payloadByteSize(payload)
	summary.CachePoints = countKiroCachePoints(payload)
	summary.PayloadTruncated = payload.TruncateInfo.Truncated
	summary.HistoryDropped = payload.TruncateInfo.DroppedHistory

	if payload.AdditionalModelRequestFields != nil {
		copyFields := *payload.AdditionalModelRequestFields
		summary.AdditionalModelRequestFields = &copyFields
	}

	return summary
}

func formatKiroPayloadForLog(payload *KiroPayload) string {
	summary := buildKiroPayloadLogSummary(payload)
	raw, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return ""
	}
	return string(raw)
}