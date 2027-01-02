package customrules

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomRulesUpdateOutputOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayCustomRulesUpdateOutputOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayCustomRulesUpdateOutputOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayCustomRulesUpdateOutputOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayCustomRulesUpdateOutputOwner - Who the ruleset belongs to.
type AiGatewayCustomRulesUpdateOutputOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayCustomRulesUpdateOutputOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayCustomRulesUpdateOutputOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayCustomRulesUpdateOutputConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesUpdateOutputConfigGuardrailsPii struct {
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

// AiGatewayCustomRulesUpdateOutputConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesUpdateOutputConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayCustomRulesUpdateOutputConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayCustomRulesUpdateOutputConfigGuardrailsBlockedTerms struct {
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

// AiGatewayCustomRulesUpdateOutputConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayCustomRulesUpdateOutputConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayCustomRulesUpdateOutputConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayCustomRulesUpdateOutputConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayCustomRulesUpdateOutputConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayCustomRulesUpdateOutputConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesUpdateOutputConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesUpdateOutputConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesUpdateOutputConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesUpdateOutputConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesUpdateOutputConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesUpdateOutputConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayCustomRulesUpdateOutputConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayCustomRulesUpdateOutputConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayCustomRulesUpdateOutputConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayCustomRulesUpdateOutputConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayCustomRulesUpdateOutputConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayCustomRulesUpdateOutputConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayCustomRulesUpdateOutputConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayCustomRulesUpdateOutputConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayCustomRulesUpdateOutputConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayCustomRulesUpdateOutputConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayCustomRulesUpdateOutputConfigData `json:"data,omitempty"`
}

// AiGatewayCustomRulesUpdateOutputModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayCustomRulesUpdateOutputModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayCustomRulesUpdateOutput represents the ai gateway custom rules update output type.
type AiGatewayCustomRulesUpdateOutput struct {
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
	Owner AiGatewayCustomRulesUpdateOutputOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayCustomRulesUpdateOutputConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayCustomRulesUpdateOutputModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayCustomRulesUpdateOutputFromJSON deserializes JSON data into a AiGatewayCustomRulesUpdateOutput.
func MapAiGatewayCustomRulesUpdateOutputFromJSON(data []byte) (*AiGatewayCustomRulesUpdateOutput, error) {
	var v AiGatewayCustomRulesUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomRulesUpdateOutputToJSON serializes a AiGatewayCustomRulesUpdateOutput to JSON.
func MapAiGatewayCustomRulesUpdateOutputToJSON(v *AiGatewayCustomRulesUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomRulesUpdateBodyConfigGuardrailsPii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayCustomRulesUpdateBodyConfigGuardrailsPii struct {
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

// AiGatewayCustomRulesUpdateBodyConfigGuardrailsSecrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayCustomRulesUpdateBodyConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. `false` turns it off for everything this ruleset reaches, and the other fields are then ignored.
	Enabled bool `json:"enabled"`
	// Input - What happens when a request contains a credential. `block` rejects it, `redact` replaces it with `[SECRET_1]`, `flag` lets it through unchanged. Required when the check is on.
	Input *string `json:"input,omitempty"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigGuardrailsBlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayCustomRulesUpdateBodyConfigGuardrailsBlockedTerms struct {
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

// AiGatewayCustomRulesUpdateBodyConfigGuardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
type AiGatewayCustomRulesUpdateBodyConfigGuardrails struct {
	// Pii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
	Pii *AiGatewayCustomRulesUpdateBodyConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
	Secrets *AiGatewayCustomRulesUpdateBodyConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
	BlockedTerms *AiGatewayCustomRulesUpdateBodyConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigResponseCache - Response caching.
type AiGatewayCustomRulesUpdateBodyConfigResponseCache struct {
	// Enabled - Answer repeated identical requests from a stored response.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a stored response is served, from 60 seconds to 7 days.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Who shares stored responses: `token` only requests made with the same token, `instance` every token.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigPromptCaching - Provider prompt caching.
type AiGatewayCustomRulesUpdateBodyConfigPromptCaching struct {
	// Mode - `auto` turns on the provider’s prompt caching for requests that do not set it.
	Mode string `json:"mode"`
	// Affinity - Which requests are sent to the same upstream account so they can reuse its prompt cache.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigDataZdr - Zero data retention.
type AiGatewayCustomRulesUpdateBodyConfigDataZdr struct {
	// Required - Only route requests to providers that do not retain prompts or responses.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigDataContentLogging - Content logging.
type AiGatewayCustomRulesUpdateBodyConfigDataContentLogging struct {
	// Enabled - Store request and response bodies with inference logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfigData - Data handling.
type AiGatewayCustomRulesUpdateBodyConfigData struct {
	// Zdr - Zero data retention.
	Zdr *AiGatewayCustomRulesUpdateBodyConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging.
	ContentLogging *AiGatewayCustomRulesUpdateBodyConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayCustomRulesUpdateBodyConfig - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
type AiGatewayCustomRulesUpdateBodyConfig struct {
	// Guardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
	Guardrails *AiGatewayCustomRulesUpdateBodyConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching.
	ResponseCache *AiGatewayCustomRulesUpdateBodyConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Provider prompt caching.
	PromptCaching *AiGatewayCustomRulesUpdateBodyConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling.
	Data *AiGatewayCustomRulesUpdateBodyConfigData `json:"data,omitempty"`
}

// AiGatewayCustomRulesUpdateBody represents the ai gateway custom rules update body type.
type AiGatewayCustomRulesUpdateBody struct {
	// Scope - Whose custom rules: `instance` for the global rules that apply to everything, `token` or `consumer` for the rules of one of them.
	Scope string `json:"scope"`
	// TokenId - Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// ExpectedUpdatedAt - Pass the custom ruleset’s `updated_at` to reject the update with a 409 conflict if the ruleset changed or is missing. Omit to skip this check.
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
	// Config - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
	Config AiGatewayCustomRulesUpdateBodyConfig `json:"config"`
}

// MapAiGatewayCustomRulesUpdateBodyFromJSON deserializes JSON data into a AiGatewayCustomRulesUpdateBody.
func MapAiGatewayCustomRulesUpdateBodyFromJSON(data []byte) (*AiGatewayCustomRulesUpdateBody, error) {
	var v AiGatewayCustomRulesUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomRulesUpdateBodyToJSON serializes a AiGatewayCustomRulesUpdateBody to JSON.
func MapAiGatewayCustomRulesUpdateBodyToJSON(v *AiGatewayCustomRulesUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
