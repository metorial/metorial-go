package modelaccessrules

import (
	"encoding/json"
	"time"
)

// AiGatewayModelAccessRulesDeleteManyOutputRulesRuleset - The ruleset this belongs to.
type AiGatewayModelAccessRulesDeleteManyOutputRulesRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayModelAccessRulesDeleteManyOutputRulesToken - Token the rule applies to. `null` unless `scope` is `token`.
type AiGatewayModelAccessRulesDeleteManyOutputRulesToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayModelAccessRulesDeleteManyOutputRulesConsumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayModelAccessRulesDeleteManyOutputRulesConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayModelAccessRulesDeleteManyOutputRulesTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessRulesDeleteManyOutputRulesTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesDeleteManyOutputRules represents the ai gateway model access rules delete many output rules type.
type AiGatewayModelAccessRulesDeleteManyOutputRules struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayModelAccessRulesDeleteManyOutputRulesRuleset `json:"ruleset"`
	// Token - Token the rule applies to. `null` unless `scope` is `token`.
	Token *AiGatewayModelAccessRulesDeleteManyOutputRulesToken `json:"token,omitempty"`
	// Consumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayModelAccessRulesDeleteManyOutputRulesConsumer `json:"consumer,omitempty"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessRulesDeleteManyOutputRulesTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether a ruleset further down the chain can override this rule. Only `block` rules can be enforced.
	Enforced bool `json:"enforced"`
	// Note - Free-form note explaining the rule. `null` when unset.
	Note *string `json:"note,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayModelAccessRulesDeleteManyOutput represents the ai gateway model access rules delete many output type.
type AiGatewayModelAccessRulesDeleteManyOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// DeletedCount - Number of rules that were deleted.
	DeletedCount float64 `json:"deleted_count"`
	// Rules - The rules as they were before deletion.
	Rules []AiGatewayModelAccessRulesDeleteManyOutputRules `json:"rules"`
}

// MapAiGatewayModelAccessRulesDeleteManyOutputFromJSON deserializes JSON data into a AiGatewayModelAccessRulesDeleteManyOutput.
func MapAiGatewayModelAccessRulesDeleteManyOutputFromJSON(data []byte) (*AiGatewayModelAccessRulesDeleteManyOutput, error) {
	var v AiGatewayModelAccessRulesDeleteManyOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesDeleteManyOutputToJSON serializes a AiGatewayModelAccessRulesDeleteManyOutput to JSON.
func MapAiGatewayModelAccessRulesDeleteManyOutputToJSON(v *AiGatewayModelAccessRulesDeleteManyOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessRulesDeleteManyBody represents the ai gateway model access rules delete many body type.
type AiGatewayModelAccessRulesDeleteManyBody struct {
	// RuleIds - IDs of the rules to delete, at most 500.
	RuleIds []string `json:"rule_ids"`
}

// MapAiGatewayModelAccessRulesDeleteManyBodyFromJSON deserializes JSON data into a AiGatewayModelAccessRulesDeleteManyBody.
func MapAiGatewayModelAccessRulesDeleteManyBodyFromJSON(data []byte) (*AiGatewayModelAccessRulesDeleteManyBody, error) {
	var v AiGatewayModelAccessRulesDeleteManyBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesDeleteManyBodyToJSON serializes a AiGatewayModelAccessRulesDeleteManyBody to JSON.
func MapAiGatewayModelAccessRulesDeleteManyBodyToJSON(v *AiGatewayModelAccessRulesDeleteManyBody) ([]byte, error) {
	return json.Marshal(v)
}
