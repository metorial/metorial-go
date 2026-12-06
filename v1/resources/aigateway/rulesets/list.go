package rulesets

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetsListOutputItemsOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayRulesetsListOutputItemsOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayRulesetsListOutputItemsOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayRulesetsListOutputItemsOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayRulesetsListOutputItemsOwner - Who the ruleset belongs to.
type AiGatewayRulesetsListOutputItemsOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayRulesetsListOutputItemsOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayRulesetsListOutputItemsOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayRulesetsListOutputItemsConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsListOutputItemsConfigGuardrailsPii struct {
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

// AiGatewayRulesetsListOutputItemsConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsListOutputItemsConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayRulesetsListOutputItemsConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsListOutputItemsConfigGuardrailsBlockedTerms struct {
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

// AiGatewayRulesetsListOutputItemsConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsListOutputItemsConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayRulesetsListOutputItemsConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayRulesetsListOutputItemsConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayRulesetsListOutputItemsConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsListOutputItemsConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsListOutputItemsConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsListOutputItemsConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsListOutputItemsConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsListOutputItemsConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayRulesetsListOutputItemsConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsListOutputItemsConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayRulesetsListOutputItemsConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsListOutputItemsConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsListOutputItemsConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayRulesetsListOutputItemsConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayRulesetsListOutputItemsConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsListOutputItemsConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayRulesetsListOutputItemsConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayRulesetsListOutputItemsConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayRulesetsListOutputItemsConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayRulesetsListOutputItemsConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayRulesetsListOutputItemsConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsListOutputItemsModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayRulesetsListOutputItemsModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayRulesetsListOutputItems represents the ai gateway rulesets list output items type.
type AiGatewayRulesetsListOutputItems struct {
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
	Owner AiGatewayRulesetsListOutputItemsOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayRulesetsListOutputItemsConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayRulesetsListOutputItemsModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayRulesetsListOutputPagination represents the ai gateway rulesets list output pagination type.
type AiGatewayRulesetsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayRulesetsListOutput represents the ai gateway rulesets list output type.
type AiGatewayRulesetsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                `json:"object"`
	Items      []AiGatewayRulesetsListOutputItems    `json:"items"`
	Pagination AiGatewayRulesetsListOutputPagination `json:"pagination"`
}

// MapAiGatewayRulesetsListOutputFromJSON deserializes JSON data into a AiGatewayRulesetsListOutput.
func MapAiGatewayRulesetsListOutputFromJSON(data []byte) (*AiGatewayRulesetsListOutput, error) {
	var v AiGatewayRulesetsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsListOutputToJSON serializes a AiGatewayRulesetsListOutput to JSON.
func MapAiGatewayRulesetsListOutputToJSON(v *AiGatewayRulesetsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetsListQuery represents the ai gateway rulesets list query type.
type AiGatewayRulesetsListQuery struct {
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
	// Id - Only rulesets with one of these IDs.
	Id *any `json:"id,omitempty"`
	// Search - Only rulesets whose name contains this text.
	Search *string `json:"search,omitempty"`
}

// MapAiGatewayRulesetsListQueryFromJSON deserializes JSON data into a AiGatewayRulesetsListQuery.
func MapAiGatewayRulesetsListQueryFromJSON(data []byte) (*AiGatewayRulesetsListQuery, error) {
	var v AiGatewayRulesetsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsListQueryToJSON serializes a AiGatewayRulesetsListQuery to JSON.
func MapAiGatewayRulesetsListQueryToJSON(v *AiGatewayRulesetsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
