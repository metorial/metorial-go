package modelaccessrules

import (
	"encoding/json"
	"time"
)

// AiGatewayModelAccessRulesDeleteOutputRuleset - The ruleset this belongs to.
type AiGatewayModelAccessRulesDeleteOutputRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayModelAccessRulesDeleteOutputToken - Token the rule applies to. `null` unless `scope` is `token`.
type AiGatewayModelAccessRulesDeleteOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayModelAccessRulesDeleteOutputConsumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayModelAccessRulesDeleteOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayModelAccessRulesDeleteOutputTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessRulesDeleteOutputTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesDeleteOutput represents the ai gateway model access rules delete output type.
type AiGatewayModelAccessRulesDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayModelAccessRulesDeleteOutputRuleset `json:"ruleset"`
	// Token - Token the rule applies to. `null` unless `scope` is `token`.
	Token *AiGatewayModelAccessRulesDeleteOutputToken `json:"token,omitempty"`
	// Consumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayModelAccessRulesDeleteOutputConsumer `json:"consumer,omitempty"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessRulesDeleteOutputTarget `json:"target"`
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

// MapAiGatewayModelAccessRulesDeleteOutputFromJSON deserializes JSON data into a AiGatewayModelAccessRulesDeleteOutput.
func MapAiGatewayModelAccessRulesDeleteOutputFromJSON(data []byte) (*AiGatewayModelAccessRulesDeleteOutput, error) {
	var v AiGatewayModelAccessRulesDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesDeleteOutputToJSON serializes a AiGatewayModelAccessRulesDeleteOutput to JSON.
func MapAiGatewayModelAccessRulesDeleteOutputToJSON(v *AiGatewayModelAccessRulesDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
