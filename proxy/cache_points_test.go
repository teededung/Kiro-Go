package proxy

import (
	"encoding/json"
	"testing"
)

func TestApplyToolCachePoints_WithCacheControl(t *testing.T) {
	tools := []ClaudeTool{
		{Name: "a", CacheControl: &ClaudeCacheControl{Type: "ephemeral"}},
		{Name: "b"},
	}
	entries := []KiroToolWrapper{
		newKiroToolWrapper("a", "tool a", map[string]interface{}{"type": "object"}),
		newKiroToolWrapper("b", "tool b", map[string]interface{}{"type": "object"}),
	}

	got := applyToolCachePoints(tools, entries)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0].ToolSpecification == nil || got[0].ToolSpecification.Name != "a" {
		t.Fatal("first entry should be tool a")
	}
	if got[1].CachePoint == nil || got[1].CachePoint.Type != "default" {
		t.Fatal("second entry should be cachePoint")
	}
	if got[2].ToolSpecification == nil || got[2].ToolSpecification.Name != "b" {
		t.Fatal("third entry should be tool b")
	}
}

func TestApplyToolCachePoints_NoCacheControl(t *testing.T) {
	tools := []ClaudeTool{{Name: "a"}}
	entries := []KiroToolWrapper{newKiroToolWrapper("a", "tool a", map[string]interface{}{"type": "object"})}

	got := applyToolCachePoints(tools, entries)
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
	if got[0].CachePoint != nil {
		t.Fatal("unexpected cachePoint")
	}
}

func TestKiroToolWrapper_MarshalJSON_CachePoint(t *testing.T) {
	w := KiroToolWrapper{CachePoint: &KiroCachePoint{Type: "default"}}
	raw, err := json.Marshal(w)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := m["cachePoint"]; !ok {
		t.Fatalf("expected cachePoint key, got %s", string(raw))
	}
	if _, ok := m["toolSpecification"]; ok {
		t.Fatalf("should not emit toolSpecification, got %s", string(raw))
	}
}

func TestClaudeToKiro_ForwardsToolCachePoint(t *testing.T) {
	req := &ClaudeRequest{
		Model: "claude-sonnet-4-6",
		Messages: []ClaudeMessage{
			{Role: "user", Content: "hi"},
		},
		Tools: []ClaudeTool{
			{
				Name:         "my_tool",
				Description:  "A tool",
				InputSchema:  map[string]interface{}{"type": "object"},
				CacheControl: &ClaudeCacheControl{Type: "ephemeral"},
			},
		},
	}

	payload := ClaudeToKiro(req, false, 0)
	ctx := payload.ConversationState.CurrentMessage.UserInputMessage.UserInputMessageContext
	if ctx == nil || len(ctx.Tools) != 2 {
		t.Fatalf("expected tool + cachePoint, got %#v", ctx)
	}
	if ctx.Tools[0].ToolSpecification == nil || ctx.Tools[0].ToolSpecification.Name == "" {
		t.Fatal("first tool entry should be specification")
	}
	if ctx.Tools[1].CachePoint == nil || ctx.Tools[1].CachePoint.Type != "default" {
		t.Fatal("second tool entry should be cachePoint")
	}

	raw, err := json.Marshal(ctx.Tools)
	if err != nil {
		t.Fatalf("marshal tools: %v", err)
	}
	if !jsonContainsKey(raw, "cachePoint") {
		t.Fatalf("serialized tools missing cachePoint: %s", string(raw))
	}
}

func TestClaudeToKiro_ForwardsSystemCachePoint(t *testing.T) {
	req := &ClaudeRequest{
		Model: "claude-sonnet-4-6",
		System: []interface{}{
			map[string]interface{}{
				"type":          "text",
				"text":          "System A",
				"cache_control": map[string]interface{}{"type": "ephemeral"},
			},
			map[string]interface{}{
				"type": "text",
				"text": "System B",
			},
		},
		Messages: []ClaudeMessage{
			{Role: "user", Content: "hi"},
		},
	}

	payload := ClaudeToKiro(req, false, 0)
	if len(payload.ConversationState.History) < 1 {
		t.Fatal("expected system history")
	}
	sys := payload.ConversationState.History[0].UserInputMessage
	if sys == nil || sys.CachePoint == nil || sys.CachePoint.Type != "default" {
		t.Fatalf("expected system cachePoint, got %#v", sys)
	}
}

func TestClaudeToKiro_ForwardsHistoryUserCachePoint(t *testing.T) {
	req := &ClaudeRequest{
		Model: "claude-sonnet-4-6",
		Messages: []ClaudeMessage{
			{
				Role: "user",
				Content: []interface{}{
					map[string]interface{}{
						"type":          "text",
						"text":          "cached msg",
						"cache_control": map[string]interface{}{"type": "ephemeral"},
					},
				},
			},
			{Role: "assistant", Content: "reply"},
			{Role: "user", Content: "next"},
		},
	}

	payload := ClaudeToKiro(req, false, 0)
	if len(payload.ConversationState.History) < 1 {
		t.Fatal("expected history")
	}
	user := payload.ConversationState.History[0].UserInputMessage
	if user == nil || user.CachePoint == nil {
		t.Fatal("expected cachePoint on history user message")
	}
	cur := payload.ConversationState.CurrentMessage.UserInputMessage
	if cur.CachePoint != nil {
		t.Fatal("current message should not inherit history cachePoint")
	}
}

func TestClaudeToKiro_ForwardsCurrentMessageCachePoint(t *testing.T) {
	req := &ClaudeRequest{
		Model: "claude-sonnet-4-6",
		Messages: []ClaudeMessage{
			{Role: "user", Content: "prior"},
			{Role: "assistant", Content: "reply"},
			{
				Role: "user",
				Content: []interface{}{
					map[string]interface{}{
						"type":          "text",
						"text":          "current cached",
						"cache_control": map[string]interface{}{"type": "ephemeral"},
					},
				},
			},
		},
	}

	payload := ClaudeToKiro(req, false, 0)
	cur := payload.ConversationState.CurrentMessage.UserInputMessage
	if cur.CachePoint == nil || cur.CachePoint.Type != "default" {
		t.Fatalf("expected current message cachePoint, got %#v", cur.CachePoint)
	}
}

func TestClaudeToKiro_ForwardsAssistantHistoryCachePoint(t *testing.T) {
	req := &ClaudeRequest{
		Model: "claude-sonnet-4-6",
		Messages: []ClaudeMessage{
			{Role: "user", Content: "hi"},
			{
				Role: "assistant",
				Content: []interface{}{
					map[string]interface{}{
						"type":          "text",
						"text":          "cached reply",
						"cache_control": map[string]interface{}{"type": "ephemeral"},
					},
				},
			},
			{Role: "user", Content: "follow up"},
		},
	}

	payload := ClaudeToKiro(req, false, 0)
	if len(payload.ConversationState.History) < 2 {
		t.Fatal("expected assistant history")
	}
	asst := payload.ConversationState.History[1].AssistantResponseMessage
	if asst == nil || asst.CachePoint == nil {
		t.Fatal("expected cachePoint on assistant history message")
	}
}

func jsonContainsKey(raw []byte, key string) bool {
	var items []map[string]interface{}
	if err := json.Unmarshal(raw, &items); err != nil {
		return false
	}
	for _, item := range items {
		if _, ok := item[key]; ok {
			return true
		}
	}
	return false
}