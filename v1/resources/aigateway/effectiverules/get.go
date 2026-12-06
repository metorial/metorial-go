package effectiverules

import (
	"encoding/json"
)

// AiGatewayEffectiveRulesGetOutputRulesets represents the ai gateway effective rules get output rulesets type.
type AiGatewayEffectiveRulesGetOutputRulesets struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Kind - Kind of ruleset.
	Kind string `json:"kind"`
	// Name - Ruleset name.
	Name *string `json:"name,omitempty"`
	// Tier - Where in the chain the ruleset was found.
	Tier string `json:"tier"`
}

// AiGatewayEffectiveRulesGetOutputGuardrailsPii - Personal data check. `null` when off.
type AiGatewayEffectiveRulesGetOutputGuardrailsPii struct {
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input string `json:"input"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
	// Types - Kinds of personal data looked for. `null` for all of them.
	Types *[]string `json:"types,omitempty"`
}

// AiGatewayEffectiveRulesGetOutputGuardrailsSecrets - Credentials check. `null` when off.
type AiGatewayEffectiveRulesGetOutputGuardrailsSecrets struct {
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input string `json:"input"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayEffectiveRulesGetOutputGuardrailsBlockedTerms - Blocked terms check. `null` when off.
type AiGatewayEffectiveRulesGetOutputGuardrailsBlockedTerms struct {
	// Input - What happens to a request that matches. `block` rejects it, `redact` replaces the value with a placeholder, `flag` only records the match.
	Input string `json:"input"`
	// Output - `flag` when model responses are scanned and matches recorded. `null` when responses are not scanned.
	Output *string `json:"output,omitempty"`
	// Terms - Words or phrases looked for, matched as whole words ignoring case.
	Terms []string `json:"terms"`
}

// AiGatewayEffectiveRulesGetOutputGuardrails - The guardrails that apply. `null` when none are on.
type AiGatewayEffectiveRulesGetOutputGuardrails struct {
	// Pii - Personal data check. `null` when off.
	Pii *AiGatewayEffectiveRulesGetOutputGuardrailsPii `json:"pii,omitempty"`
	// Secrets - Credentials check. `null` when off.
	Secrets *AiGatewayEffectiveRulesGetOutputGuardrailsSecrets `json:"secrets,omitempty"`
	// BlockedTerms - Blocked terms check. `null` when off.
	BlockedTerms *AiGatewayEffectiveRulesGetOutputGuardrailsBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayEffectiveRulesGetOutputResponseCache - The response caching that applies.
type AiGatewayEffectiveRulesGetOutputResponseCache struct {
	// Enabled - Whether identical requests are cached.
	Enabled bool `json:"enabled"`
	// TtlSeconds - How long a response stays cached.
	TtlSeconds float64 `json:"ttl_seconds"`
	// Scope - Who shares cached responses.
	Scope string `json:"scope"`
}

// AiGatewayEffectiveRulesGetOutputPromptCaching - The prompt caching that applies.
type AiGatewayEffectiveRulesGetOutputPromptCaching struct {
	// Mode - Prompt caching mode.
	Mode string `json:"mode"`
	// Affinity - Cache-aware routing.
	Affinity string `json:"affinity"`
}

// AiGatewayEffectiveRulesGetOutputData - The data handling that applies.
type AiGatewayEffectiveRulesGetOutputData struct {
	// ZdrRequired - Whether only zero data retention providers are used.
	ZdrRequired bool `json:"zdr_required"`
	// ContentLogging - Whether content is stored in the logs.
	ContentLogging bool `json:"content_logging"`
}

// AiGatewayEffectiveRulesGetOutputLimits represents the ai gateway effective rules get output limits type.
type AiGatewayEffectiveRulesGetOutputLimits struct {
	// Id - Limit ID.
	Id string `json:"id"`
	// RulesetId - Ruleset the limit comes from.
	RulesetId string `json:"ruleset_id"`
	// Scope - What the limit counts.
	Scope string `json:"scope"`
	// Metric - What the limit counts. `spend_usd` counts what Metorial bills for requests.
	Metric string `json:"metric"`
	// Amount - The most that can be used per interval.
	Amount float64 `json:"amount"`
	// Interval - The window the amount applies to.
	Interval string `json:"interval"`
	// Mode - `enforce` rejects requests once the amount is reached. `monitor` only counts usage, for example as a budget for alerts, and never rejects.
	Mode string `json:"mode"`
}

// AiGatewayEffectiveRulesGetOutputSourcesRulesets represents the ai gateway effective rules get output sources rulesets type.
type AiGatewayEffectiveRulesGetOutputSourcesRulesets struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Enforced - Whether the rule was enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayEffectiveRulesGetOutputSources represents the ai gateway effective rules get output sources type.
type AiGatewayEffectiveRulesGetOutputSources struct {
	// Rule - The rule, such as `guardrails.pii` or `data.zdr`.
	Rule string `json:"rule"`
	// Rulesets - Rulesets that decided the rule.
	Rulesets []AiGatewayEffectiveRulesGetOutputSourcesRulesets `json:"rulesets"`
}

// AiGatewayEffectiveRulesGetOutput represents the ai gateway effective rules get output type.
type AiGatewayEffectiveRulesGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Rulesets - The rulesets that apply, closest first.
	Rulesets []AiGatewayEffectiveRulesGetOutputRulesets `json:"rulesets"`
	// Guardrails - The guardrails that apply. `null` when none are on.
	Guardrails *AiGatewayEffectiveRulesGetOutputGuardrails `json:"guardrails,omitempty"`
	// ResponseCache - The response caching that applies.
	ResponseCache AiGatewayEffectiveRulesGetOutputResponseCache `json:"response_cache"`
	// PromptCaching - The prompt caching that applies.
	PromptCaching AiGatewayEffectiveRulesGetOutputPromptCaching `json:"prompt_caching"`
	// Data - The data handling that applies.
	Data AiGatewayEffectiveRulesGetOutputData `json:"data"`
	// Limits - Limits that count against the subject.
	Limits []AiGatewayEffectiveRulesGetOutputLimits `json:"limits"`
	// Sources - Which rulesets decided each rule, so you can see why it applies.
	Sources []AiGatewayEffectiveRulesGetOutputSources `json:"sources"`
}

// MapAiGatewayEffectiveRulesGetOutputFromJSON deserializes JSON data into a AiGatewayEffectiveRulesGetOutput.
func MapAiGatewayEffectiveRulesGetOutputFromJSON(data []byte) (*AiGatewayEffectiveRulesGetOutput, error) {
	var v AiGatewayEffectiveRulesGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayEffectiveRulesGetOutputToJSON serializes a AiGatewayEffectiveRulesGetOutput to JSON.
func MapAiGatewayEffectiveRulesGetOutputToJSON(v *AiGatewayEffectiveRulesGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayEffectiveRulesGetQuery represents the ai gateway effective rules get query type.
type AiGatewayEffectiveRulesGetQuery struct {
	// SubjectKind - What to resolve the rules for.
	SubjectKind string `json:"subject_kind"`
	// SubjectId - ID of the token or consumer. Required unless `subject_kind` is `instance`.
	SubjectId *string `json:"subject_id,omitempty"`
}

// MapAiGatewayEffectiveRulesGetQueryFromJSON deserializes JSON data into a AiGatewayEffectiveRulesGetQuery.
func MapAiGatewayEffectiveRulesGetQueryFromJSON(data []byte) (*AiGatewayEffectiveRulesGetQuery, error) {
	var v AiGatewayEffectiveRulesGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayEffectiveRulesGetQueryToJSON serializes a AiGatewayEffectiveRulesGetQuery to JSON.
func MapAiGatewayEffectiveRulesGetQueryToJSON(v *AiGatewayEffectiveRulesGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
