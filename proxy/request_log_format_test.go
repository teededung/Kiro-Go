package proxy

import (
	"strings"
	"testing"
)

func TestFormatRequestPayloadSummaryForLogOpenAI(t *testing.T) {
	body := []byte(`{"model":"claude-opus-4.8-thinking","stream":true,"messages":[{"role":"user","content":"hello world"}]}`)
	summary, bytes := formatRequestPayloadSummaryForLog(body)
	if bytes != len(body) {
		t.Fatalf("bytes = %d, want %d", bytes, len(body))
	}
	if !strings.Contains(summary, `"messages":1`) {
		t.Fatalf("summary missing message count: %s", summary)
	}
	if !strings.Contains(summary, `"bytes":`) {
		t.Fatalf("summary missing byte size: %s", summary)
	}
	if len(summary) > 1024 {
		t.Fatalf("summary too large: %d bytes", len(summary))
	}
}

func TestFormatRequestPayloadSummaryForLogOpenAICacheBreakpoints(t *testing.T) {
	body := []byte(`{
		"model":"claude-sonnet-4-6",
		"messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"data:image/png;base64,abc"},"cache_control":{"type":"ephemeral"}}]}],
		"tools":[{"type":"function","function":{"name":"t","description":"d","parameters":{"type":"object"}},"cache_control":{"type":"ephemeral"}}]
	}`)
	summary, _ := formatRequestPayloadSummaryForLog(body)
	if !strings.Contains(summary, `"total":2`) {
		t.Fatalf("expected 2 openai cache breakpoints, got %s", summary)
	}
}

func TestFormatRequestPayloadSummaryForLogCacheBreakpoints(t *testing.T) {
	body := []byte(`{
		"model":"claude-sonnet-4-6",
		"system":[{"type":"text","text":"sys","cache_control":{"type":"ephemeral"}}],
		"messages":[{"role":"user","content":[{"type":"text","text":"hi","cache_control":{"type":"ephemeral"}}]}],
		"tools":[{"name":"t","description":"d","input_schema":{"type":"object"},"cache_control":{"type":"ephemeral"}}]
	}`)
	summary, _ := formatRequestPayloadSummaryForLog(body)
	if !strings.Contains(summary, `"total":3`) {
		t.Fatalf("expected 3 client cache breakpoints, got %s", summary)
	}
}

func TestRequestLogForAPIStripsPayloadFields(t *testing.T) {
	entry := RequestLog{
		ID:              7,
		Payload:         `{"bytes":123}`,
		PayloadBytes:    123,
		UpstreamPayload: `{"historyMessages":4}`,
		InputTokens:     1000,
	}
	out := requestLogForAPI(entry)
	if out.Payload != "" || out.UpstreamPayload != "" {
		t.Fatalf("expected payload fields stripped, got payload=%q upstream=%q", out.Payload, out.UpstreamPayload)
	}
	if out.InputTokens != 1000 || out.ID != 7 {
		t.Fatalf("metadata lost: %+v", out)
	}
}