package proxy

// autoPromptCacheEnabled injects Kiro cachePoint breakpoints when the client
// (e.g. OpenCode via OpenAI-compatible API) does not send cache_control.
// Matches the intent of OpenCode setCacheKey and Anthropic agent caching:
// system + tools + rolling conversation prefix.
const autoPromptCacheEnabled = true

func openAIHasExplicitCacheBreakpoints(req *OpenAIRequest) bool {
	if req == nil {
		return false
	}
	for _, msg := range req.Messages {
		if msg.Role == "system" && openAIContentHasCacheBreakpoint(msg.Content) {
			return true
		}
		if openAIContentHasCacheBreakpoint(msg.Content) {
			return true
		}
	}
	for _, tool := range req.Tools {
		if tool.CacheControl != nil {
			return true
		}
	}
	return false
}

func claudeHasExplicitCacheBreakpoints(req *ClaudeRequest) bool {
	if req == nil {
		return false
	}
	if systemHasCacheBreakpoint(req.System) {
		return true
	}
	for _, msg := range req.Messages {
		if cacheBreakpointForContent(msg.Content) != nil {
			return true
		}
	}
	for _, tool := range req.Tools {
		if tool.CacheControl != nil {
			return true
		}
	}
	return false
}

func applyAutoOpenAICachePoints(payload *KiroPayload) {
	if !autoPromptCacheEnabled || payload == nil {
		return
	}
	applyAutoKiroCachePoints(payload)
}

func applyAutoClaudeCachePoints(payload *KiroPayload) {
	if !autoPromptCacheEnabled || payload == nil {
		return
	}
	applyAutoKiroCachePoints(payload)
}

func applyAutoKiroCachePoints(payload *KiroPayload) {
	history := payload.ConversationState.History
	if len(history) > 0 {
		if u := history[0].UserInputMessage; u != nil && u.CachePoint == nil {
			u.CachePoint = defaultKiroCachePoint()
		}
	}

	ctx := payload.ConversationState.CurrentMessage.UserInputMessage.UserInputMessageContext
	if ctx != nil && len(ctx.Tools) > 0 {
		ctx.Tools = ensureTrailingToolCachePoint(ctx.Tools)
	}

	if len(history) > 0 {
		setHistoryCachePoint(&history[len(history)-1])
		payload.ConversationState.History = history
	}
}

func ensureTrailingToolCachePoint(tools []KiroToolWrapper) []KiroToolWrapper {
	if len(tools) == 0 {
		return tools
	}
	if tools[len(tools)-1].CachePoint != nil {
		return tools
	}
	return append(tools, KiroToolWrapper{CachePoint: defaultKiroCachePoint()})
}

func setHistoryCachePoint(msg *KiroHistoryMessage) {
	if msg == nil {
		return
	}
	if msg.UserInputMessage != nil {
		if msg.UserInputMessage.CachePoint == nil {
			msg.UserInputMessage.CachePoint = defaultKiroCachePoint()
		}
		return
	}
	if msg.AssistantResponseMessage != nil && msg.AssistantResponseMessage.CachePoint == nil {
		msg.AssistantResponseMessage.CachePoint = defaultKiroCachePoint()
	}
}