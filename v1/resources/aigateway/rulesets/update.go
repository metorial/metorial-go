package rulesets

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayRulesetsUpdateOutputOwnerToken - Token the custom rules belong to. `null` unless `scope` is `token`.
type AiGatewayRulesetsUpdateOutputOwnerToken struct {
	// Id - Token ID.
	Id string `json:"id"`
	// Name - Token name.
	Name string `json:"name"`
}

// AiGatewayRulesetsUpdateOutputOwnerConsumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
type AiGatewayRulesetsUpdateOutputOwnerConsumer struct {
	// Id - Consumer ID.
	Id string `json:"id"`
	// Name - Consumer name.
	Name string `json:"name"`
}

// AiGatewayRulesetsUpdateOutputOwner - Who the ruleset belongs to.
type AiGatewayRulesetsUpdateOutputOwner struct {
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token the custom rules belong to. `null` unless `scope` is `token`.
	Token *AiGatewayRulesetsUpdateOutputOwnerToken `json:"token,omitempty"`
	// Consumer - Consumer the custom rules belong to. `null` unless `scope` is `consumer`.
	Consumer *AiGatewayRulesetsUpdateOutputOwnerConsumer `json:"consumer,omitempty"`
}

// AiGatewayRulesetsUpdateOutputConfigGuardrailsPii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsUpdateOutputConfigGuardrailsPii struct {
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

// AiGatewayRulesetsUpdateOutputConfigGuardrailsSecrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsUpdateOutputConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. The other fields are `null` when it is off.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input *string `json:"input,omitempty"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayRulesetsUpdateOutputConfigGuardrailsBlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
type AiGatewayRulesetsUpdateOutputConfigGuardrailsBlockedTerms struct {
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

// AiGatewayRulesetsUpdateOutputConfigGuardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsUpdateOutputConfigGuardrails struct {
	// Pii - Personal data check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Pii *AiGatewayRulesetsUpdateOutputConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	Secrets *AiGatewayRulesetsUpdateOutputConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when the ruleset has no opinion and a further ruleset decides, `enabled: false` when it turns the check off.
	BlockedTerms *AiGatewayRulesetsUpdateOutputConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsUpdateOutputConfigResponseCache - Response caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsUpdateOutputConfigResponseCache struct {
	// Enabled - Whether identical requests are answered from cache.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Whether cached responses are shared across tokens.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsUpdateOutputConfigPromptCaching - Prompt caching. `null` when the ruleset has no opinion.
type AiGatewayRulesetsUpdateOutputConfigPromptCaching struct {
	// Mode - Whether provider prompt caching is requested automatically.
	Mode string `json:"mode"`
	// Affinity - How requests are routed to benefit from provider caches.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsUpdateOutputConfigDataZdr - Zero data retention. `null` when the ruleset has no opinion.
type AiGatewayRulesetsUpdateOutputConfigDataZdr struct {
	// Required - Whether requests only go to providers with zero data retention.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsUpdateOutputConfigDataContentLogging - Content logging. `null` when the ruleset has no opinion.
type AiGatewayRulesetsUpdateOutputConfigDataContentLogging struct {
	// Enabled - Whether request and response content is stored in the logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets.
	Enforced bool `json:"enforced"`
}

// AiGatewayRulesetsUpdateOutputConfigData - Data handling. `null` when the ruleset has no opinion on any.
type AiGatewayRulesetsUpdateOutputConfigData struct {
	// Zdr - Zero data retention. `null` when the ruleset has no opinion.
	Zdr *AiGatewayRulesetsUpdateOutputConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging. `null` when the ruleset has no opinion.
	ContentLogging *AiGatewayRulesetsUpdateOutputConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsUpdateOutputConfig - The rules this ruleset sets. A section that is `null` is left to other rulesets.
type AiGatewayRulesetsUpdateOutputConfig struct {
	// Guardrails - Guardrail checks. `null` when the ruleset has no opinion on any.
	Guardrails *AiGatewayRulesetsUpdateOutputConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching. `null` when the ruleset has no opinion.
	ResponseCache *AiGatewayRulesetsUpdateOutputConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Prompt caching. `null` when the ruleset has no opinion.
	PromptCaching *AiGatewayRulesetsUpdateOutputConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling. `null` when the ruleset has no opinion on any.
	Data *AiGatewayRulesetsUpdateOutputConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsUpdateOutputModelAccess - Summary of the ruleset’s model access rules.
type AiGatewayRulesetsUpdateOutputModelAccess struct {
	// ModelDefault - What happens to models no rule matches. `null` leaves it open.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no rule matches. `null` leaves it open.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of model access rules.
	RuleCount float64 `json:"rule_count"`
}

// AiGatewayRulesetsUpdateOutput represents the ai gateway rulesets update output type.
type AiGatewayRulesetsUpdateOutput struct {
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
	Owner AiGatewayRulesetsUpdateOutputOwner `json:"owner"`
	// Config - The rules this ruleset sets. A section that is `null` is left to other rulesets.
	Config AiGatewayRulesetsUpdateOutputConfig `json:"config"`
	// ModelAccess - Summary of the ruleset’s model access rules.
	ModelAccess AiGatewayRulesetsUpdateOutputModelAccess `json:"model_access"`
	// LimitCount - Number of limits in the ruleset.
	LimitCount float64 `json:"limit_count"`
	// AssignmentCount - Number of consumers, groups and tokens the ruleset is assigned to.
	AssignmentCount float64 `json:"assignment_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayRulesetsUpdateOutputFromJSON deserializes JSON data into a AiGatewayRulesetsUpdateOutput.
func MapAiGatewayRulesetsUpdateOutputFromJSON(data []byte) (*AiGatewayRulesetsUpdateOutput, error) {
	var v AiGatewayRulesetsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsUpdateOutputToJSON serializes a AiGatewayRulesetsUpdateOutput to JSON.
func MapAiGatewayRulesetsUpdateOutputToJSON(v *AiGatewayRulesetsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetsUpdateBodyConfigGuardrailsPii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsUpdateBodyConfigGuardrailsPii struct {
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

// AiGatewayRulesetsUpdateBodyConfigGuardrailsSecrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsUpdateBodyConfigGuardrailsSecrets struct {
	// Enabled - Whether the check is on. `false` turns it off for everything this ruleset reaches, and the other fields are then ignored.
	Enabled bool `json:"enabled"`
	// Input - What happens when a request contains a credential. `block` rejects it, `redact` replaces it with `[SECRET_1]`, `flag` lets it through unchanged. Required when the check is on.
	Input *string `json:"input,omitempty"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigGuardrailsBlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
type AiGatewayRulesetsUpdateBodyConfigGuardrailsBlockedTerms struct {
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

// AiGatewayRulesetsUpdateBodyConfigGuardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
type AiGatewayRulesetsUpdateBodyConfigGuardrails struct {
	// Pii - Detects personal data in prompts. Omit or pass `null` to leave the check to other rulesets.
	Pii *AiGatewayRulesetsUpdateBodyConfigGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Detects API keys, tokens and private keys in prompts. Omit or pass `null` to leave the check to other rulesets.
	Secrets *AiGatewayRulesetsUpdateBodyConfigGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Detects words or phrases you list in prompts. Omit or pass `null` to leave the check to other rulesets.
	BlockedTerms *AiGatewayRulesetsUpdateBodyConfigGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigResponseCache - Response caching.
type AiGatewayRulesetsUpdateBodyConfigResponseCache struct {
	// Enabled - Answer repeated identical requests from a stored response.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a stored response is served, from 60 seconds to 7 days.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
	// Scope - Who shares stored responses: `token` only requests made with the same token, `instance` every token.
	Scope *string `json:"scope,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigPromptCaching - Provider prompt caching.
type AiGatewayRulesetsUpdateBodyConfigPromptCaching struct {
	// Mode - `auto` turns on the provider’s prompt caching for requests that do not set it.
	Mode string `json:"mode"`
	// Affinity - Which requests are sent to the same upstream account so they can reuse its prompt cache.
	Affinity *string `json:"affinity,omitempty"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigDataZdr - Zero data retention.
type AiGatewayRulesetsUpdateBodyConfigDataZdr struct {
	// Required - Only route requests to providers that do not retain prompts or responses.
	Required bool `json:"required"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigDataContentLogging - Content logging.
type AiGatewayRulesetsUpdateBodyConfigDataContentLogging struct {
	// Enabled - Store request and response bodies with inference logs.
	Enabled bool `json:"enabled"`
	// Enforced - Whether rulesets further down the chain are bound by this rule. Only honoured on shared and global rulesets. Defaults to `false`.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfigData - Data handling.
type AiGatewayRulesetsUpdateBodyConfigData struct {
	// Zdr - Zero data retention.
	Zdr *AiGatewayRulesetsUpdateBodyConfigDataZdr `json:"zdr,omitempty"`
	// ContentLogging - Content logging.
	ContentLogging *AiGatewayRulesetsUpdateBodyConfigDataContentLogging `json:"content_logging,omitempty"`
}

// AiGatewayRulesetsUpdateBodyConfig - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
type AiGatewayRulesetsUpdateBodyConfig struct {
	// Guardrails - Guardrail checks. A check that is omitted is left to other rulesets, `enabled: false` turns it off. Matched values are never stored.
	Guardrails *AiGatewayRulesetsUpdateBodyConfigGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - Response caching.
	ResponseCache *AiGatewayRulesetsUpdateBodyConfigResponseCache `json:"response_cache,omitempty"`
	// PromptCaching - Provider prompt caching.
	PromptCaching *AiGatewayRulesetsUpdateBodyConfigPromptCaching `json:"prompt_caching,omitempty"`
	// Data - Data handling.
	Data *AiGatewayRulesetsUpdateBodyConfigData `json:"data,omitempty"`
}

// AiGatewayRulesetsUpdateBody represents the ai gateway rulesets update body type.
type AiGatewayRulesetsUpdateBody struct {
	// Name - Display name of the ruleset.
	Name *string `json:"name,omitempty"`
	// Description - Description. Pass `null` to remove it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Config - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
	Config *AiGatewayRulesetsUpdateBodyConfig `json:"config,omitempty"`
}

// MapAiGatewayRulesetsUpdateBodyFromJSON deserializes JSON data into a AiGatewayRulesetsUpdateBody.
func MapAiGatewayRulesetsUpdateBodyFromJSON(data []byte) (*AiGatewayRulesetsUpdateBody, error) {
	var v AiGatewayRulesetsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetsUpdateBodyToJSON serializes a AiGatewayRulesetsUpdateBody to JSON.
func MapAiGatewayRulesetsUpdateBodyToJSON(v *AiGatewayRulesetsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
