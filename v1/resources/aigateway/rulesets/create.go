package rulesets

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetsCreateOutputOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayRulesetsCreateOutputOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayRulesetsCreateOutputOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayRulesetsCreateOutputOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayRulesetsCreateOutputOwner - Who the ruleset belongs to.
type AiGatewayRulesetsCreateOutputOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayRulesetsCreateOutputOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayRulesetsCreateOutputOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayRulesetsCreateOutputConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsCreateOutputConfigGuardrailsPii struct {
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

// AiGatewayRulesetsCreateOutputConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsCreateOutputConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayRulesetsCreateOutputConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsCreateOutputConfigGuardrailsBlockedTerms struct {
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

// AiGatewayRulesetsCreateOutputConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsCreateOutputConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayRulesetsCreateOutputConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayRulesetsCreateOutputConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayRulesetsCreateOutputConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsCreateOutputConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsCreateOutputConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsCreateOutputConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsCreateOutputConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsCreateOutputConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayRulesetsCreateOutputConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsCreateOutputConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayRulesetsCreateOutputConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsCreateOutputConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsCreateOutputConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayRulesetsCreateOutputConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayRulesetsCreateOutputConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsCreateOutputConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayRulesetsCreateOutputConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayRulesetsCreateOutputConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayRulesetsCreateOutputConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayRulesetsCreateOutputConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayRulesetsCreateOutputConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsCreateOutputModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayRulesetsCreateOutputModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayRulesetsCreateOutput represents the ai gateway rulesets create output type.
type AiGatewayRulesetsCreateOutput struct {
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
	Owner AiGatewayRulesetsCreateOutputOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayRulesetsCreateOutputConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayRulesetsCreateOutputModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayRulesetsCreateOutputFromJSON deserializes JSON data into a AiGatewayRulesetsCreateOutput.
func MapAiGatewayRulesetsCreateOutputFromJSON(data []byte) (*AiGatewayRulesetsCreateOutput, error) {
	var v AiGatewayRulesetsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsCreateOutputToJSON serializes a AiGatewayRulesetsCreateOutput to JSON.
func MapAiGatewayRulesetsCreateOutputToJSON(v *AiGatewayRulesetsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetsCreateBodyConfigGuardrailsPii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsCreateBodyConfigGuardrailsPii struct {
	// Enabled - Whether the check is on. `false` turns it off for everything this ruleset reaches, and the other fields are then ignored.
	Enabled bool `json:"enabled"`
	// Input - What happens when a request contains personal data. `block` rejects it, `redact` replaces each value with a placeholder such as `[EMAIL_1]`, `flag` lets it through unchanged. Required when the check is on.
	Input *string `json:"input,omitempty"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Types - Kinds of personal data to look for. Omit to look for all of them.
	Types *[]string `json:"types,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigGuardrailsSecrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsCreateBodyConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. `false` turns it off for everything this ruleset reaches, and the other fields are then ignored.
	Enabled bool `json:"enabled"`
	// Input - What happens when a request contains a credential. `block` rejects it, `redact` replaces it with `[SECRET_1]`, `flag` lets it through unchanged. Required when the check is on.
	Input *string `json:"input,omitempty"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigGuardrailsBlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsCreateBodyConfigGuardrailsBlockedTerms struct {
	// Enabled - Whether the check is on. `false` turns it off for everything this ruleset reaches, and the other fields are then ignored.
	Enabled bool `json:"enabled"`
	// Input - What happens when a request contains a term. `block` rejects it without saying which term matched, `flag` lets it through unchanged. Required when the check is on.
	Input *string `json:"input,omitempty"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Terms - Words or phrases to look for, matched as whole words and ignoring case and repeated whitespace. Required when the check is on. Up to 500 terms.
	Terms *[]string `json:"terms,omitempty"`
	// IncludeInherited - Add the terms of rulesets further down the chain to these instead of replacing them. Defaults to `false`.
	IncludeInherited *bool `json:"include_inherited,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigGuardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
type AiGatewayRulesetsCreateBodyConfigGuardrails struct {
	// Pii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
	Pii *AiGatewayRulesetsCreateBodyConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
	Secrets *AiGatewayRulesetsCreateBodyConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
	BlockedTerms *AiGatewayRulesetsCreateBodyConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigResponseCache - Response caching.
type AiGatewayRulesetsCreateBodyConfigResponseCache struct {
	// Enabled - Answer repeated identical requests from a stored response.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a stored response is served, from 60 seconds to 7 days.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Who shares stored responses: `token` only requests made with the same token, `instance` every token.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigPromptCaching - Provider prompt caching.
type AiGatewayRulesetsCreateBodyConfigPromptCaching struct {
	// Mode - `auto` turns on the provider’s prompt caching for requests that do not set it.
	Mode string `json:"mode"`
	// Affinity - Which requests are sent to the same upstream account so they can reuse its prompt cache.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigDataZdr - Zero data retention.
type AiGatewayRulesetsCreateBodyConfigDataZdr struct {
	// Required - Only route requests to providers that do not retain prompts or responses.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigDataContentLogging - Content logging.
type AiGatewayRulesetsCreateBodyConfigDataContentLogging struct {
	// Enabled - Store request and response bodies with inference logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfigData - Data handling.
type AiGatewayRulesetsCreateBodyConfigData struct {
	// Zdr - Zero data retention.
	Zdr *AiGatewayRulesetsCreateBodyConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging.
	ContentLogging *AiGatewayRulesetsCreateBodyConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsCreateBodyConfig - The rules the ruleset sets. A section that is omitted is left to other rulesets.
type AiGatewayRulesetsCreateBodyConfig struct {
	// Guardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
	Guardrails *AiGatewayRulesetsCreateBodyConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching.
	ResponseCache *AiGatewayRulesetsCreateBodyConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Provider prompt caching.
	PromptCaching *AiGatewayRulesetsCreateBodyConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling.
	Data *AiGatewayRulesetsCreateBodyConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsCreateBody represents the ai gateway rulesets create body type.
type AiGatewayRulesetsCreateBody struct {
	// Name - Display name of the ruleset.
	Name string `json:"name"`
	// Description - What the ruleset is for, up to 500 characters.
	Description *string `json:"description,omitempty"`
	// Config - The rules the ruleset sets. A section that is omitted is left to other rulesets.
	Config *AiGatewayRulesetsCreateBodyConfig `json:"config,omitempty"`
}

// MapAiGatewayRulesetsCreateBodyFromJSON deserializes JSON data into a AiGatewayRulesetsCreateBody.
func MapAiGatewayRulesetsCreateBodyFromJSON(data []byte) (*AiGatewayRulesetsCreateBody, error) {
	var v AiGatewayRulesetsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsCreateBodyToJSON serializes a AiGatewayRulesetsCreateBody to JSON.
func MapAiGatewayRulesetsCreateBodyToJSON(v *AiGatewayRulesetsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
