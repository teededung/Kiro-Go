package proxy

import "strings"

func defaultKiroCachePoint() *KiroCachePoint {
	return &KiroCachePoint{Type: "default"}
}

// cacheBreakpointForContent returns a Kiro cachePoint when Anthropic content
// blocks (user/assistant message bodies or system array entries) carry
// cache_control.
func cacheBreakpointForContent(content interface{}) *KiroCachePoint {
	if contentHasCacheBreakpoint(content) {
		return defaultKiroCachePoint()
	}
	return nil
}

func contentHasCacheBreakpoint(content interface{}) bool {
	blocks, ok := content.([]interface{})
	if !ok {
		return false
	}
	for _, b := range blocks {
		block, ok := b.(map[string]interface{})
		if !ok {
			continue
		}
		if blockHasCacheControl(block) {
			return true
		}
	}
	return false
}

func systemHasCacheBreakpoint(system interface{}) bool {
	if system == nil {
		return false
	}
	if _, ok := system.(string); ok {
		return false
	}
	return contentHasCacheBreakpoint(system)
}

func blockHasCacheControl(block map[string]interface{}) bool {
	raw, ok := block["cache_control"]
	if !ok || raw == nil {
		return false
	}
	cc, ok := raw.(map[string]interface{})
	if !ok {
		return false
	}
	cacheType, _ := cc["type"].(string)
	return strings.TrimSpace(cacheType) != ""
}

// applyToolCachePoints inserts cachePoint entries into the tools array after
// tools that carry Anthropic cache_control, matching kiro-cli / kirocc wire shape.
func applyToolCachePoints(tools []ClaudeTool, entries []KiroToolWrapper) []KiroToolWrapper {
	if len(tools) == 0 {
		return entries
	}
	result := make([]KiroToolWrapper, 0, len(entries)+countToolCacheBreakpoints(tools))
	entryIdx := 0
	for _, tool := range tools {
		if entryIdx < len(entries) {
			result = append(result, entries[entryIdx])
			entryIdx++
		}
		if tool.CacheControl != nil {
			result = append(result, KiroToolWrapper{
				CachePoint: &KiroCachePoint{Type: "default"},
			})
		}
	}
	for ; entryIdx < len(entries); entryIdx++ {
		result = append(result, entries[entryIdx])
	}
	return result
}

func countToolCacheBreakpoints(tools []ClaudeTool) int {
	n := 0
	for _, tool := range tools {
		if tool.CacheControl != nil {
			n++
		}
	}
	return n
}

func openAICacheBreakpointForContent(content interface{}) *KiroCachePoint {
	if openAIContentHasCacheBreakpoint(content) {
		return defaultKiroCachePoint()
	}
	return nil
}

func openAIContentHasCacheBreakpoint(content interface{}) bool {
	if contentHasCacheBreakpoint(content) {
		return true
	}
	if part, ok := content.(map[string]interface{}); ok {
		return blockHasCacheControl(part)
	}
	return false
}

func openAISystemHasCacheBreakpoint(messages []OpenAIMessage) bool {
	for _, msg := range messages {
		if msg.Role == "system" && openAIContentHasCacheBreakpoint(msg.Content) {
			return true
		}
	}
	return false
}

func applyOpenAIToolCachePoints(tools []OpenAITool, entries []KiroToolWrapper) []KiroToolWrapper {
	if len(tools) == 0 {
		return entries
	}
	result := make([]KiroToolWrapper, 0, len(entries)+countOpenAIToolCacheBreakpoints(tools))
	entryIdx := 0
	for _, tool := range tools {
		if entryIdx < len(entries) {
			result = append(result, entries[entryIdx])
			entryIdx++
		}
		if tool.CacheControl != nil {
			result = append(result, KiroToolWrapper{
				CachePoint: &KiroCachePoint{Type: "default"},
			})
		}
	}
	for ; entryIdx < len(entries); entryIdx++ {
		result = append(result, entries[entryIdx])
	}
	return result
}

func countOpenAIToolCacheBreakpoints(tools []OpenAITool) int {
	n := 0
	for _, tool := range tools {
		if tool.CacheControl != nil {
			n++
		}
	}
	return n
}

func newKiroToolWrapper(name, description string, schema interface{}) KiroToolWrapper {
	return KiroToolWrapper{
		ToolSpecification: &KiroToolSpecification{
			Name:        name,
			Description: description,
			InputSchema: InputSchema{JSON: ensureObjectSchema(schema)},
		},
	}
}