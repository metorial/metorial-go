package modelaccess

import (
	"encoding/json"
	"time"
)

// AiGatewayModelAccessUpdatePolicyOutput represents the ai gateway model access update policy output type.
type AiGatewayModelAccessUpdatePolicyOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. `null` until the owner’s defaults are changed or its first rule is added.
	Id *string `json:"id,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// RulesetId - ID of the ruleset. `null` until the ruleset exists.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// TokenId - ID of the token. `null` unless `scope` is `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - ID of the consumer. `null` unless `scope` is `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// ModelDefault - What happens to models no lab, family, model or virtual model rule matches. `block` turns the rules into an allow list. `null` leaves it to the next ruleset.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no provider rule matches. `block` turns the rules into an allow list. `null` leaves it to the next ruleset.
	ProviderDefault *string `json:"provider_default,omitempty"`
	// RuleCount - Number of rules for this owner.
	RuleCount float64 `json:"rule_count"`
	// UpdatedAt - Last update time. `null` when nothing was set yet.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewayModelAccessUpdatePolicyOutputFromJSON deserializes JSON data into a AiGatewayModelAccessUpdatePolicyOutput.
func MapAiGatewayModelAccessUpdatePolicyOutputFromJSON(data []byte) (*AiGatewayModelAccessUpdatePolicyOutput, error) {
	var v AiGatewayModelAccessUpdatePolicyOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessUpdatePolicyOutputToJSON serializes a AiGatewayModelAccessUpdatePolicyOutput to JSON.
func MapAiGatewayModelAccessUpdatePolicyOutputToJSON(v *AiGatewayModelAccessUpdatePolicyOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessUpdatePolicyBody represents the ai gateway model access update policy body type.
type AiGatewayModelAccessUpdatePolicyBody struct {
	// Scope - Whose rules these are: the global rules of the instance, the custom rules of one token or one consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// TokenId - Token the rules belong to. Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Consumer the rules belong to. Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Shared ruleset the rules belong to. Required for scope `ruleset`.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// ModelDefault - What happens to models no lab, family or model rule matches. `block` turns the rules into an allow list.
	ModelDefault *string `json:"model_default,omitempty"`
	// ProviderDefault - What happens to providers no provider rule matches. `block` turns the rules into an allow list.
	ProviderDefault *string `json:"provider_default,omitempty"`
}

// MapAiGatewayModelAccessUpdatePolicyBodyFromJSON deserializes JSON data into a AiGatewayModelAccessUpdatePolicyBody.
func MapAiGatewayModelAccessUpdatePolicyBodyFromJSON(data []byte) (*AiGatewayModelAccessUpdatePolicyBody, error) {
	var v AiGatewayModelAccessUpdatePolicyBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessUpdatePolicyBodyToJSON serializes a AiGatewayModelAccessUpdatePolicyBody to JSON.
func MapAiGatewayModelAccessUpdatePolicyBodyToJSON(v *AiGatewayModelAccessUpdatePolicyBody) ([]byte, error) {
	return json.Marshal(v)
}
