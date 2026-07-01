package proxy

import (
	"encoding/json"
	"testing"
)

func TestOpenAIToKiro_ForwardsToolCachePoint(t *testing.T) {
	req := &OpenAIRequest{
		Model: "claude-sonnet-4-6",
		Messages: []OpenAIMessage{
			{Role: "user", Content: "hi"},
		},
		Tools: []OpenAITool{
			{
				Type: "function",
				CacheControl: &ClaudeCacheControl{Type: "ephemeral"},
				Function: struct {
					Name        string      `json:"name"`
					Description string      `json:"description"`
					Parameters  interface{} `json:"parameters"`
				}{
					Name:        "my_tool",
					Description: "A tool",
					Parameters:  map[string]interface{}{"type": "object"},
				},
			},
		},
	}

	payload := OpenAIToKiro(req, false, 0)
	ctx := payload.ConversationState.CurrentMessage.UserInputMessage.UserInputMessageContext
	if ctx == nil || len(ctx.Tools) != 2 {
		t.Fatalf("expected tool + cachePoint, got %#v", ctx)
	}
	if ctx.Tools[1].CachePoint == nil {
		t.Fatal("expected cachePoint after tool")
	}
}

func TestOpenAIToKiro_ForwardsImageCachePoint(t *testing.T) {
	req := &OpenAIRequest{
		Model: "claude-sonnet-4-6",
		Messages: []OpenAIMessage{
			{
				Role: "user",
				Content: []interface{}{
					map[string]interface{}{
						"type": "image_url",
						"image_url": map[string]interface{}{
							"url": "data:image/png;base64,abc",
						},
						"cache_control": map[string]interface{}{"type": "ephemeral"},
					},
				},
			},
		},
	}

	payload := OpenAIToKiro(req, false, 0)
	cur := payload.ConversationState.CurrentMessage.UserInputMessage
	if cur.CachePoint == nil {
		t.Fatal("expected cachePoint on current message with cached image")
	}
}

func TestOpenAITool_UnmarshalJSONCacheControl(t *testing.T) {
	raw := []byte(`{"type":"function","function":{"name":"t","description":"d","parameters":{"type":"object"}},"cache_control":{"type":"ephemeral"}}`)
	var tool OpenAITool
	if err := json.Unmarshal(raw, &tool); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if tool.CacheControl == nil || tool.CacheControl.Type != "ephemeral" {
		t.Fatalf("expected cache_control, got %#v", tool.CacheControl)
	}
}