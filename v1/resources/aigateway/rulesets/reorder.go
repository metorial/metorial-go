package rulesets

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetsReorderOutputOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayRulesetsReorderOutputOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayRulesetsReorderOutputOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayRulesetsReorderOutputOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayRulesetsReorderOutputOwner - Who the ruleset belongs to.
type AiGatewayRulesetsReorderOutputOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayRulesetsReorderOutputOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayRulesetsReorderOutputOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayRulesetsReorderOutputConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsReorderOutputConfigGuardrailsPii struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
	// Types - Kinds of personal data looked for. `null` for all of them.
	Types *[]string `json:"types,omitempty"`
}

// AiGatewayRulesetsReorderOutputConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsReorderOutputConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayRulesetsReorderOutputConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsReorderOutputConfigGuardrailsBlockedTerms struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
	// Terms - Words or phrases looked for, matched as whole words ignoring case.
	Terms []string `json:"terms"`
	// IncludeInherited - Whether the terms of rulesets further down the chain are added to these instead of being replaced.
	IncludeInherited bool `json:"include_inherited"`
}

// AiGatewayRulesetsReorderOutputConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsReorderOutputConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayRulesetsReorderOutputConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayRulesetsReorderOutputConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayRulesetsReorderOutputConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsReorderOutputConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsReorderOutputConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsReorderOutputConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsReorderOutputConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsReorderOutputConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayRulesetsReorderOutputConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsReorderOutputConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayRulesetsReorderOutputConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsReorderOutputConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsReorderOutputConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayRulesetsReorderOutputConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayRulesetsReorderOutputConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsReorderOutputConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayRulesetsReorderOutputConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayRulesetsReorderOutputConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayRulesetsReorderOutputConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayRulesetsReorderOutputConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayRulesetsReorderOutputConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsReorderOutputModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayRulesetsReorderOutputModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayRulesetsReorderOutput represents the ai gateway rulesets reorder output type.
type AiGatewayRulesetsReorderOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset that applies to everything, a shared ruleset you assign, or the custom rules of one token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
	// Description - What the ruleset is for.
	Description *string `json:"description,omitempty"`
	// Priority - Position among shared rulesets. When two rulesets disagree, the lower number wins.
	Priority float64 `json:"priority"`
	// Owner - Who the ruleset belongs to.
	Owner AiGatewayRulesetsReorderOutputOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayRulesetsReorderOutputConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayRulesetsReorderOutputModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayRulesetsReorderOutputFromJSON deserializes JSON data into a AiGatewayRulesetsReorderOutput.
func MapAiGatewayRulesetsReorderOutputFromJSON(data []byte) (*AiGatewayRulesetsReorderOutput, error) {
	var v AiGatewayRulesetsReorderOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsReorderOutputToJSON serializes a AiGatewayRulesetsReorderOutput to JSON.
func MapAiGatewayRulesetsReorderOutputToJSON(v *AiGatewayRulesetsReorderOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetsReorderBody represents the ai gateway rulesets reorder body type.
type AiGatewayRulesetsReorderBody struct {
	// BeforeRulesetId - Place the ruleset directly before this one.
	BeforeRulesetId *string `json:"before_ruleset_id,omitempty"`
	// AfterRulesetId - Place the ruleset directly after this one.
	AfterRulesetId *string `json:"after_ruleset_id,omitempty"`
}

// MapAiGatewayRulesetsReorderBodyFromJSON deserializes JSON data into a AiGatewayRulesetsReorderBody.
func MapAiGatewayRulesetsReorderBodyFromJSON(data []byte) (*AiGatewayRulesetsReorderBody, error) {
	var v AiGatewayRulesetsReorderBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsReorderBodyToJSON serializes a AiGatewayRulesetsReorderBody to JSON.
func MapAiGatewayRulesetsReorderBodyToJSON(v *AiGatewayRulesetsReorderBody) ([]byte, error) {
	return json.Marshal(v)
}
