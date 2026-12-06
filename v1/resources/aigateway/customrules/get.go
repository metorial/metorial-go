package customrules

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomRulesGetOutputItemsOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayCustomRulesGetOutputItemsOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayCustomRulesGetOutputItemsOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayCustomRulesGetOutputItemsOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayCustomRulesGetOutputItemsOwner - Who the ruleset belongs to.
type AiGatewayCustomRulesGetOutputItemsOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayCustomRulesGetOutputItemsOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayCustomRulesGetOutputItemsOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayCustomRulesGetOutputItemsConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesGetOutputItemsConfigGuardrailsPii struct {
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

// AiGatewayCustomRulesGetOutputItemsConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesGetOutputItemsConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayCustomRulesGetOutputItemsConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesGetOutputItemsConfigGuardrailsBlockedTerms struct {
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

// AiGatewayCustomRulesGetOutputItemsConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayCustomRulesGetOutputItemsConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayCustomRulesGetOutputItemsConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayCustomRulesGetOutputItemsConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayCustomRulesGetOutputItemsConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayCustomRulesGetOutputItemsConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesGetOutputItemsConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesGetOutputItemsConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesGetOutputItemsConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesGetOutputItemsConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesGetOutputItemsConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesGetOutputItemsConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesGetOutputItemsConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesGetOutputItemsConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayCustomRulesGetOutputItemsConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayCustomRulesGetOutputItemsConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayCustomRulesGetOutputItemsConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayCustomRulesGetOutputItemsConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayCustomRulesGetOutputItemsConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayCustomRulesGetOutputItemsConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayCustomRulesGetOutputItemsConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayCustomRulesGetOutputItemsConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayCustomRulesGetOutputItemsConfigData `json:"data,omitempty"`
}

// AiGatewayCustomRulesGetOutputItemsModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayCustomRulesGetOutputItemsModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayCustomRulesGetOutputItems represents the ai gateway custom rules get output items type.
type AiGatewayCustomRulesGetOutputItems struct {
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
	Owner AiGatewayCustomRulesGetOutputItemsOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayCustomRulesGetOutputItemsConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayCustomRulesGetOutputItemsModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayCustomRulesGetOutputPagination represents the ai gateway custom rules get output pagination type.
type AiGatewayCustomRulesGetOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayCustomRulesGetOutput represents the ai gateway custom rules get output type.
type AiGatewayCustomRulesGetOutput struct {
	// Object - String representing the object’s type.
	Object     string                                  `json:"object"`
	Items      []AiGatewayCustomRulesGetOutputItems    `json:"items"`
	Pagination AiGatewayCustomRulesGetOutputPagination `json:"pagination"`
}

// MapAiGatewayCustomRulesGetOutputFromJSON deserializes JSON data into a AiGatewayCustomRulesGetOutput.
func MapAiGatewayCustomRulesGetOutputFromJSON(data []byte) (*AiGatewayCustomRulesGetOutput, error) {
	var v AiGatewayCustomRulesGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomRulesGetOutputToJSON serializes a AiGatewayCustomRulesGetOutput to JSON.
func MapAiGatewayCustomRulesGetOutputToJSON(v *AiGatewayCustomRulesGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomRulesGetQuery represents the ai gateway custom rules get query type.
type AiGatewayCustomRulesGetQuery struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
	// Scope - Whose custom rules: `instance` for the global rules that apply to everything, `token` or `consumer` for the rules of one of them.
	Scope string `json:"scope"`
	// TokenId - Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
}

// MapAiGatewayCustomRulesGetQueryFromJSON deserializes JSON data into a AiGatewayCustomRulesGetQuery.
func MapAiGatewayCustomRulesGetQueryFromJSON(data []byte) (*AiGatewayCustomRulesGetQuery, error) {
	var v AiGatewayCustomRulesGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomRulesGetQueryToJSON serializes a AiGatewayCustomRulesGetQuery to JSON.
func MapAiGatewayCustomRulesGetQueryToJSON(v *AiGatewayCustomRulesGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
