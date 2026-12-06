package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/modelaccess"
)

// AiGatewayModelAccessEndpoint provides access to model access decides which models and providers the AI gateway lets requests use. Each ruleset has a policy with defaults for models and providers, and rules that allow or block a lab, model family, model, virtual model or provider. The most specific matching rule decides, and every ruleset that applies to a request has to allow it, unless a closer one overrides it.
type AiGatewayModelAccessEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayModelAccessEndpoint creates a new AiGatewayModelAccessEndpoint.
func NewAiGatewayModelAccessEndpoint(client *endpoint.Client) *AiGatewayModelAccessEndpoint {
	return &AiGatewayModelAccessEndpoint{client: client}
}

// AiGatewayModelAccessEndpointGetPolicyParams contains optional query parameters for GetPolicy.
type AiGatewayModelAccessEndpointGetPolicyParams struct {
	// Scope - Whose rules these are: the global rules of the instance, the custom rules of one token or one consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// TokenId - Token the rules belong to. Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Consumer the rules belong to. Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Shared ruleset the rules belong to. Required for scope `ruleset`.
	RulesetId *string `json:"ruleset_id,omitempty"`
}

// AiGatewayModelAccessEndpointUpdatePolicyBody contains the request body for UpdatePolicy.
type AiGatewayModelAccessEndpointUpdatePolicyBody struct {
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

// AiGatewayModelAccessEndpointSearchTargetsParams contains optional query parameters for SearchTargets.
type AiGatewayModelAccessEndpointSearchTargetsParams struct {
	// Query - Only targets whose slug or name contains this text.
	Query *string `json:"query,omitempty"`
	// Kind - Only targets of one of these kinds.
	Kind *any `json:"kind,omitempty"`
	// Limit - Most targets to return per kind, up to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
}

// AiGatewayModelAccessEndpointEvaluateParams contains optional query parameters for Evaluate.
type AiGatewayModelAccessEndpointEvaluateParams struct {
	// TokenId - Token to evaluate.
	TokenId string `json:"token_id"`
	// Model - Model name as a request would send it.
	Model string `json:"model"`
}

// GetPolicy retrieves the model and provider defaults of one owner. Owners without rules or changed defaults allow everything.
func (e *AiGatewayModelAccessEndpoint) GetPolicy(instanceId string, params *AiGatewayModelAccessEndpointGetPolicyParams) (*modelaccess.AiGatewayModelAccessGetPolicyOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "model-access", "policy"},
		Query: query,
	}
	var result modelaccess.AiGatewayModelAccessGetPolicyOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePolicy updates the model and provider defaults of one owner. Omitted defaults keep their current value. Changes apply to new requests within seconds.
func (e *AiGatewayModelAccessEndpoint) UpdatePolicy(instanceId string, body *AiGatewayModelAccessEndpointUpdatePolicyBody) (*modelaccess.AiGatewayModelAccessUpdatePolicyOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "policy"},
		Body: body,
	}
	var result modelaccess.AiGatewayModelAccessUpdatePolicyOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchTargets searches the model catalog for labs, model families, models and providers that rules can target.
func (e *AiGatewayModelAccessEndpoint) SearchTargets(instanceId string, params *AiGatewayModelAccessEndpointSearchTargetsParams) (*modelaccess.AiGatewayModelAccessSearchTargetsOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "model-access", "targets"},
		Query: query,
	}
	var result modelaccess.AiGatewayModelAccessSearchTargetsOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Evaluate shows whether a token may use a model, how each policy decided, and which of the model’s providers it may reach. Nothing is sent to a provider.
func (e *AiGatewayModelAccessEndpoint) Evaluate(instanceId string, params *AiGatewayModelAccessEndpointEvaluateParams) (*modelaccess.AiGatewayModelAccessEvaluateOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "model-access", "evaluate"},
		Query: query,
	}
	var result modelaccess.AiGatewayModelAccessEvaluateOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
