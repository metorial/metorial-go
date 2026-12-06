package modelaccessrules

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayModelAccessRulesUpdateOutputRuleset - The ruleset this belongs to.
type AiGatewayModelAccessRulesUpdateOutputRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayModelAccessRulesUpdateOutputToken - Token the rule applies to. `null` unless `scope` is `token`.
type AiGatewayModelAccessRulesUpdateOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayModelAccessRulesUpdateOutputConsumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayModelAccessRulesUpdateOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayModelAccessRulesUpdateOutputTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessRulesUpdateOutputTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesUpdateOutput represents the ai gateway model access rules update output type.
type AiGatewayModelAccessRulesUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayModelAccessRulesUpdateOutputRuleset `json:"ruleset"`
	// Token - Token the rule applies to. `null` unless `scope` is `token`.
	Token *AiGatewayModelAccessRulesUpdateOutputToken `json:"token,omitempty"`
	// Consumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayModelAccessRulesUpdateOutputConsumer `json:"consumer,omitempty"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessRulesUpdateOutputTarget `json:"target"`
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

// MapAiGatewayModelAccessRulesUpdateOutputFromJSON deserializes JSON data into a AiGatewayModelAccessRulesUpdateOutput.
func MapAiGatewayModelAccessRulesUpdateOutputFromJSON(data []byte) (*AiGatewayModelAccessRulesUpdateOutput, error) {
	var v AiGatewayModelAccessRulesUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesUpdateOutputToJSON serializes a AiGatewayModelAccessRulesUpdateOutput to JSON.
func MapAiGatewayModelAccessRulesUpdateOutputToJSON(v *AiGatewayModelAccessRulesUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessRulesUpdateBody represents the ai gateway model access rules update body type.
type AiGatewayModelAccessRulesUpdateBody struct {
	// Effect - Whether matching requests are allowed or blocked.
	Effect *string `json:"effect,omitempty"`
	// Enforced - Whether rulesets further down the chain have to follow a `block` rule. Only blocking rules of shared and global rulesets can be enforced.
	Enforced *bool `json:"enforced,omitempty"`
	// Note - Note. Pass `null` to remove it.
	Note *nullable.Nullable[string] `json:"note,omitempty"`
}

// MapAiGatewayModelAccessRulesUpdateBodyFromJSON deserializes JSON data into a AiGatewayModelAccessRulesUpdateBody.
func MapAiGatewayModelAccessRulesUpdateBodyFromJSON(data []byte) (*AiGatewayModelAccessRulesUpdateBody, error) {
	var v AiGatewayModelAccessRulesUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesUpdateBodyToJSON serializes a AiGatewayModelAccessRulesUpdateBody to JSON.
func MapAiGatewayModelAccessRulesUpdateBodyToJSON(v *AiGatewayModelAccessRulesUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
