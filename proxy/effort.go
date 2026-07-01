package proxy

import "slices"

// Native reasoning effort levels (kiro-cli 2.10.0 / kirocc).
const (
	EffortLow    = "low"
	EffortMedium = "medium"
	EffortHigh   = "high"
	EffortXHigh  = "xhigh"
	EffortMax    = "max"
)

var effortRank = map[string]int{
	EffortLow:    0,
	EffortMedium: 1,
	EffortHigh:   2,
	EffortXHigh:  3,
	EffortMax:    4,
}

// effortEnums maps effort-capable Kiro models to allowed effort values
// (aligned with kirocc / ListAvailableModels in kiro-cli 2.10.0).
var effortEnums = map[string][]string{
	"claude-opus-4.8":      {EffortLow, EffortMedium, EffortHigh, EffortXHigh, EffortMax},
	"claude-opus-4.7":      {EffortLow, EffortMedium, EffortHigh, EffortXHigh, EffortMax},
	"claude-sonnet-5":      {EffortLow, EffortMedium, EffortHigh, EffortXHigh, EffortMax},
	"claude-opus-4.6":      {EffortLow, EffortMedium, EffortHigh, EffortMax},
	"claude-sonnet-4.6":    {EffortLow, EffortMedium, EffortHigh, EffortMax},
	"claude-opus-4.6-1m":   {EffortLow, EffortMedium, EffortHigh, EffortMax},
	"claude-sonnet-4.6-1m": {EffortLow, EffortMedium, EffortHigh, EffortMax},
}

// ResolveEffort validates/clamps an explicit effort string for the given Kiro model.
// Returns "" when the model does not support effort or the value is unrecognized.
func ResolveEffort(kiroModel, requested string) string {
	if requested == "" {
		return ""
	}
	if _, valid := effortRank[requested]; !valid {
		return ""
	}
	enum, ok := effortEnums[kiroModel]
	if !ok {
		return ""
	}
	if slices.Contains(enum, requested) {
		return requested
	}
	return enum[len(enum)-1]
}

// budgetToEffort maps OpenCode thinkingBudget variants to native effort tiers.
func budgetToEffort(budget int) string {
	switch {
	case budget <= 0:
		return EffortMedium
	case budget <= 8192:
		return EffortLow
	case budget <= 16384:
		return EffortMedium
	case budget <= 24576:
		return EffortHigh
	default:
		return EffortMax
	}
}

// resolveThinkingEffort picks the effort level sent upstream when thinking is on.
// Precedence: explicit effort wins; otherwise map thinkingBudget; unrecognized
// explicit effort is dropped (no silent substitution).
func resolveThinkingEffort(kiroModel, explicitEffort string, thinkingBudget int) string {
	if explicitEffort != "" {
		return ResolveEffort(kiroModel, explicitEffort)
	}
	return ResolveEffort(kiroModel, budgetToEffort(thinkingBudget))
}

// thinkingDelivery decides whether to use native effort or legacy XML thinking tags.
func thinkingDelivery(kiroModel string, thinking bool, explicitEffort string, thinkingBudget int) (effort string, injectLegacyPrompt bool) {
	if !thinking {
		return "", false
	}
	effort = resolveThinkingEffort(kiroModel, explicitEffort, thinkingBudget)
	if effort != "" {
		return effort, false
	}
	return "", true
}

func applyThinkingEffort(payload *KiroPayload, effort string) {
	if payload == nil || effort == "" {
		return
	}
	payload.AdditionalModelRequestFields = &AdditionalModelRequestFields{
		OutputConfig: &OutputConfig{Effort: effort},
	}
}

func extractClaudeEffort(req *ClaudeRequest) string {
	if req == nil || req.OutputConfig == nil {
		return ""
	}
	return req.OutputConfig.Effort
}

func extractOpenAIEffort(req *OpenAIRequest) string {
	if req == nil {
		return ""
	}
	if req.OutputConfig != nil && req.OutputConfig.Effort != "" {
		return req.OutputConfig.Effort
	}
	if req.ProviderOptions == nil {
		return ""
	}
	raw, ok := req.ProviderOptions["output_config"]
	if !ok || raw == nil {
		return ""
	}
	cfg, ok := raw.(map[string]interface{})
	if !ok {
		return ""
	}
	if v, ok := cfg["effort"].(string); ok {
		return v
	}
	return ""
}