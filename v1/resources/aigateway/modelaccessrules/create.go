package modelaccessrules

import (
	"encoding/json"
	"time"
)

// AiGatewayModelAccessRulesCreateOutputRulesRuleset - The ruleset this belongs to.
type AiGatewayModelAccessRulesCreateOutputRulesRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayModelAccessRulesCreateOutputRulesToken - Token the rule applies to. `null` unless `scope` is `token`.
type AiGatewayModelAccessRulesCreateOutputRulesToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayModelAccessRulesCreateOutputRulesConsumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayModelAccessRulesCreateOutputRulesConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayModelAccessRulesCreateOutputRulesTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessRulesCreateOutputRulesTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesCreateOutputRules represents the ai gateway model access rules create output rules type.
type AiGatewayModelAccessRulesCreateOutputRules struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayModelAccessRulesCreateOutputRulesRuleset `json:"ruleset"`
	// Token - Token the rule applies to. `null` unless `scope` is `token`.
	Token *AiGatewayModelAccessRulesCreateOutputRulesToken `json:"token,omitempty"`
	// Consumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayModelAccessRulesCreateOutputRulesConsumer `json:"consumer,omitempty"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessRulesCreateOutputRulesTarget `json:"target"`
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

// AiGatewayModelAccessRulesCreateOutput represents the ai gateway model access rules create output type.
type AiGatewayModelAccessRulesCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// CreatedCount - Number of rules that did not exist before.
	CreatedCount float64 `json:"created_count"`
	// UpdatedCount - Number of existing rules whose effect or note was replaced.
	UpdatedCount float64 `json:"updated_count"`
	// Rules - The rules as they are now, in request order.
	Rules []AiGatewayModelAccessRulesCreateOutputRules `json:"rules"`
}

// MapAiGatewayModelAccessRulesCreateOutputFromJSON deserializes JSON data into a AiGatewayModelAccessRulesCreateOutput.
func MapAiGatewayModelAccessRulesCreateOutputFromJSON(data []byte) (*AiGatewayModelAccessRulesCreateOutput, error) {
	var v AiGatewayModelAccessRulesCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesCreateOutputToJSON serializes a AiGatewayModelAccessRulesCreateOutput to JSON.
func MapAiGatewayModelAccessRulesCreateOutputToJSON(v *AiGatewayModelAccessRulesCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessRulesCreateBodyRulesTarget - The lab, model family, model, virtual model or provider the rule matches.
type AiGatewayModelAccessRulesCreateBodyRulesTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider, or the slug of a virtual model.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesCreateBodyRules represents the ai gateway model access rules create body rules type.
type AiGatewayModelAccessRulesCreateBodyRules struct {
	// Target - The lab, model family, model, virtual model or provider the rule matches.
	Target AiGatewayModelAccessRulesCreateBodyRulesTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether rulesets further down the chain have to follow a `block` rule. Only blocking rules of shared and global rulesets can be enforced.
	Enforced *bool `json:"enforced,omitempty"`
	// Note - Free-form note explaining the rule, up to 200 characters.
	Note *string `json:"note,omitempty"`
}

// AiGatewayModelAccessRulesCreateBody represents the ai gateway model access rules create body type.
type AiGatewayModelAccessRulesCreateBody struct {
	// Scope - Whose rules these are: the global rules of the instance, the custom rules of one token or one consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// TokenId - Token the rules belong to. Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Consumer the rules belong to. Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Shared ruleset the rules belong to. Required for scope `ruleset`.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// Rules - Rules to set, at most 500.
	Rules []AiGatewayModelAccessRulesCreateBodyRules `json:"rules"`
}

// MapAiGatewayModelAccessRulesCreateBodyFromJSON deserializes JSON data into a AiGatewayModelAccessRulesCreateBody.
func MapAiGatewayModelAccessRulesCreateBodyFromJSON(data []byte) (*AiGatewayModelAccessRulesCreateBody, error) {
	var v AiGatewayModelAccessRulesCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesCreateBodyToJSON serializes a AiGatewayModelAccessRulesCreateBody to JSON.
func MapAiGatewayModelAccessRulesCreateBodyToJSON(v *AiGatewayModelAccessRulesCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
