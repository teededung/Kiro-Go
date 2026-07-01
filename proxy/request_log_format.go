package proxy

import (
	"encoding/json"
	"strings"
)

const (
	requestLogErrorMaxBytes    = 512
	requestLogSummaryPreviewLen = 160
)

type clientCacheControlCounts struct {
	System   int `json:"system,omitempty"`
	Tools    int `json:"tools,omitempty"`
	Messages int `json:"messages,omitempty"`
	Total    int `json:"total"`
}

type clientPayloadLogSummary struct {
	Bytes             int                      `json:"bytes"`
	Model             string                   `json:"model,omitempty"`
	Stream            bool                     `json:"stream,omitempty"`
	MessageCount      int                      `json:"messages,omitempty"`
	UserMessages      int                      `json:"userMessages,omitempty"`
	ToolMessages      int                      `json:"toolMessages,omitempty"`
	HasTools          bool                     `json:"hasTools,omitempty"`
	CacheBreakpoints  clientCacheControlCounts `json:"cacheBreakpoints,omitempty"`
	LastUserPreview   string                   `json:"lastUserPreview,omitempty"`
}

// formatRequestPayloadSummaryForLog stores a compact client-request summary instead
// of the full body so the in-memory ring buffer stays bounded.
func formatRequestPayloadSummaryForLog(body []byte) (summary string, rawBytes int) {
	rawBytes = len(body)
	if len(body) == 0 {
		return "", 0
	}

	info := clientPayloadLogSummary{Bytes: len(body)}

	switch detectRequestLogShape(body) {
	case "claude":
		var req ClaudeRequest
		if err := json.Unmarshal(body, &req); err == nil {
			info.Model = req.Model
			info.Stream = req.Stream
			info.MessageCount = len(req.Messages)
			info.HasTools = len(req.Tools) > 0
			for _, msg := range req.Messages {
				if msg.Role == "user" {
					info.UserMessages++
				}
				if msg.Role == "tool" {
					info.ToolMessages++
				}
			}
			info.CacheBreakpoints = countClaudeCacheBreakpoints(&req)
			info.LastUserPreview = previewLastUserClaude(req.Messages)
		}
	case "openai":
		var req OpenAIRequest
		if err := json.Unmarshal(body, &req); err == nil {
			info.Model = req.Model
			info.Stream = req.Stream
			info.MessageCount = len(req.Messages)
			info.HasTools = len(req.Tools) > 0
			for _, msg := range req.Messages {
				switch msg.Role {
				case "user":
					info.UserMessages++
				case "tool":
					info.ToolMessages++
				}
			}
			info.CacheBreakpoints = countOpenAICacheBreakpoints(&req)
			info.LastUserPreview = previewLastUserOpenAI(req.Messages)
		}
	case "responses":
		var req ResponsesRequest
		if err := json.Unmarshal(body, &req); err == nil {
			info.Model = req.Model
			info.Stream = req.Stream
			info.HasTools = len(req.Tools) > 0
			if len(req.Input) > 0 {
				var msgs []interface{}
				if err := json.Unmarshal(req.Input, &msgs); err == nil {
					info.MessageCount = len(msgs)
				}
			}
		}
	}

	raw, err := json.Marshal(info)
	if err != nil {
		return "", rawBytes
	}
	return string(raw), rawBytes
}

func detectRequestLogShape(body []byte) string {
	var peek map[string]json.RawMessage
	if err := json.Unmarshal(body, &peek); err != nil {
		return ""
	}
	if _, ok := peek["max_output_tokens"]; ok {
		return "responses"
	}
	if _, ok := peek["system"]; ok {
		return "claude"
	}
	if _, ok := peek["messages"]; ok {
		return "openai"
	}
	return ""
}

func previewLastUserClaude(messages []ClaudeMessage) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role != "user" {
			continue
		}
		return previewText(claudeMessageText(messages[i].Content))
	}
	return ""
}

func previewLastUserOpenAI(messages []OpenAIMessage) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role != "user" {
			continue
		}
		return previewText(extractOpenAIMessageText(messages[i].Content))
	}
	return ""
}

func claudeMessageText(content interface{}) string {
	switch v := content.(type) {
	case string:
		return v
	case []interface{}:
		var parts []string
		for _, part := range v {
			if m, ok := part.(map[string]interface{}); ok {
				if text, ok := m["text"].(string); ok {
					parts = append(parts, text)
				}
			}
		}
		return strings.Join(parts, " ")
	default:
		return ""
	}
}

func previewText(text string) string {
	text = strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
	if len(text) <= requestLogSummaryPreviewLen {
		return text
	}
	return text[:requestLogSummaryPreviewLen] + "…"
}

func countOpenAICacheBreakpoints(req *OpenAIRequest) clientCacheControlCounts {
	if req == nil {
		return clientCacheControlCounts{}
	}
	var counts clientCacheControlCounts
	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			if openAIContentHasCacheBreakpoint(msg.Content) {
				counts.System++
			}
		default:
			if openAIContentHasCacheBreakpoint(msg.Content) {
				counts.Messages++
			}
		}
	}
	for _, tool := range req.Tools {
		if tool.CacheControl != nil {
			counts.Tools++
		}
	}
	counts.Total = counts.System + counts.Tools + counts.Messages
	return counts
}

func countClaudeCacheBreakpoints(req *ClaudeRequest) clientCacheControlCounts {
	if req == nil {
		return clientCacheControlCounts{}
	}
	var counts clientCacheControlCounts
	counts.System = countCacheControlBlocks(req.System)
	for _, tool := range req.Tools {
		if tool.CacheControl != nil {
			counts.Tools++
		}
	}
	for _, msg := range req.Messages {
		if contentHasCacheBreakpoint(msg.Content) {
			counts.Messages++
		}
	}
	counts.Total = counts.System + counts.Tools + counts.Messages
	return counts
}

func countCacheControlBlocks(value interface{}) int {
	blocks, ok := value.([]interface{})
	if !ok {
		return 0
	}
	n := 0
	for _, b := range blocks {
		block, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		if blockHasCacheControl(block) {
			n++
		}
	}
	return n
}

func truncateLogError(msg string) string {
	if len(msg) <= requestLogErrorMaxBytes {
		return msg
	}
	return msg[:requestLogErrorMaxBytes] + "…"
}

// requestLogForAPI returns a copy safe for the admin list endpoint (no bulky fields).
func requestLogForAPI(entry RequestLog) RequestLog {
	out := entry
	out.Payload = ""
	out.UpstreamPayload = ""
	return out
}