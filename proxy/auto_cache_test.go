package proxy

import (
	"strings"
	"testing"
	"time"
)

func TestOpenAIToKiro_AutoInjectsCachePointsWithoutClientBreakpoints(t *testing.T) {
	req := &OpenAIRequest{
		Model: "claude-sonnet-4-6",
		Messages: []OpenAIMessage{
			{Role: "system", Content: "You are helpful."},
			{Role: "user", Content: "hello"},
		},
		Tools: []OpenAITool{{
			Type: "function",
			Function: struct {
				Name        string      `json:"name"`
				Description string      `json:"description"`
				Parameters  interface{} `json:"parameters"`
			}{
				Name:        "lookup",
				Description: "lookup data",
				Parameters:  map[string]interface{}{"type": "object"},
			},
		}},
	}

	payload := OpenAIToKiro(req, false, 0)
	counts := countKiroCachePoints(payload)
	if counts.System != 1 {
		t.Fatalf("system cache points = %d, want 1", counts.System)
	}
	if counts.Tools != 1 {
		t.Fatalf("tool cache points = %d, want 1", counts.Tools)
	}
	if counts.Total < 2 {
		t.Fatalf("expected auto cache points, got %+v", counts)
	}
}

func TestOpenAIToKiro_SkipsAutoCacheWhenClientSendsBreakpoints(t *testing.T) {
	req := &OpenAIRequest{
		Model: "claude-sonnet-4-6",
		Messages: []OpenAIMessage{
			{
				Role: "system",
				Content: []interface{}{
					map[string]interface{}{
						"type": "text",
						"text": "You are helpful.",
						"cache_control": map[string]interface{}{
							"type": "ephemeral",
						},
					},
				},
			},
			{Role: "user", Content: "hello"},
		},
	}

	payload := OpenAIToKiro(req, false, 0)
	counts := countKiroCachePoints(payload)
	if counts.System != 1 {
		t.Fatalf("expected only client system cache point, got %+v", counts)
	}
	if counts.Tools != 0 {
		t.Fatalf("auto tool cache should be skipped, got %+v", counts)
	}
	if counts.HistoryUser != 0 {
		t.Fatalf("auto history cache should be skipped, got %+v", counts)
	}
}

func TestClaudeToKiro_AutoInjectsCachePointsWithoutClientBreakpoints(t *testing.T) {
	req := &ClaudeRequest{
		Model:  "claude-sonnet-4-6",
		System: "You are helpful.",
		Messages: []ClaudeMessage{
			{Role: "user", Content: "hello"},
		},
		Tools: []ClaudeTool{{
			Name:        "lookup",
			Description:   "lookup data",
			InputSchema: map[string]interface{}{"type": "object"},
		}},
	}

	payload := ClaudeToKiro(req, false, 0)
	counts := countKiroCachePoints(payload)
	if counts.System != 1 || counts.Tools != 1 {
		t.Fatalf("expected system and tool cache points, got %+v", counts)
	}
}

func TestBuildKiroPayloadCacheProfileTracksAutoInjectedBreakpoints(t *testing.T) {
	tracker := newPromptCacheTracker(time.Hour)
	longSystem := strings.Repeat("You are a helpful coding assistant with deep knowledge of Go, Rust, Python, and TypeScript. ", 80)
	req := &OpenAIRequest{
		Model: "claude-sonnet-4.5",
		Messages: []OpenAIMessage{
			{Role: "system", Content: longSystem},
			{Role: "user", Content: "hello world"},
		},
	}

	payload := OpenAIToKiro(req, false, 0)
	profile := tracker.BuildKiroPayloadCacheProfile(payload, 2048)
	if profile == nil {
		t.Fatalf("expected cache profile from auto-injected payload")
	}

	first := tracker.Compute("acct-openai", profile)
	if first.CacheCreationInputTokens <= 0 {
		t.Fatalf("expected cache creation on first request, got %+v", first)
	}

	tracker.Update("acct-openai", profile)
	second := tracker.Compute("acct-openai", profile)
	if second.CacheReadInputTokens <= 0 {
		t.Fatalf("expected cache read on repeated request, got %+v", second)
	}
}