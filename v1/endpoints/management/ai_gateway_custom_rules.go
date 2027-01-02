package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/customrules"
)

// AiGatewayCustomRulesEndpoint provides access to every token and consumer can carry custom rules of its own, and the instance has global rules. They are rulesets that are created the first time you set a rule and cannot be assigned to anyone else.
type AiGatewayCustomRulesEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayCustomRulesEndpoint creates a new AiGatewayCustomRulesEndpoint.
func NewAiGatewayCustomRulesEndpoint(client *endpoint.Client) *AiGatewayCustomRulesEndpoint {
	return &AiGatewayCustomRulesEndpoint{client: client}
}

// AiGatewayCustomRulesEndpointGetParams contains optional query parameters for Get.
type AiGatewayCustomRulesEndpointGetParams struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
	// Scope - Whose custom rules: `instance` for the global rules that apply to everything, `token` or `consumer` for the rules of one of them.
	Scope string `json:"scope"`
	// TokenId - Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
}

// AiGatewayCustomRulesEndpointUpdateBody contains the request body for Update.
type AiGatewayCustomRulesEndpointUpdateBody struct {
	// Scope - Whose custom rules: `instance` for the global rules that apply to everything, `token` or `consumer` for the rules of one of them.
	Scope string `json:"scope"`
	// TokenId - Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// ExpectedUpdatedAt - Pass the custom ruleset’s `updated_at` to reject the update with a 409 conflict if the ruleset changed or is missing. Omit to skip this check.
	ExpectedUpdatedAt *string `json:"expected_updated_at,omitempty"`
	// Config - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
	Config map[string]any `json:"config"`
}

// Get returns the custom ruleset of the global rules, a token or a consumer as a list that is empty until a rule has been set.
func (e *AiGatewayCustomRulesEndpoint) Get(instanceId string, params *AiGatewayCustomRulesEndpointGetParams) (*customrules.AiGatewayCustomRulesGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "custom-rules"},
		Query: query,
	}
	var result customrules.AiGatewayCustomRulesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update sets the rules of the global ruleset, a token or a consumer, creating the ruleset on first use. Each section of `config` you send replaces that section.
func (e *AiGatewayCustomRulesEndpoint) Update(instanceId string, body *AiGatewayCustomRulesEndpointUpdateBody) (*customrules.AiGatewayCustomRulesUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-rules"},
		Body: body,
	}
	var result customrules.AiGatewayCustomRulesUpdateOutput
	if err := e.client.Put(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
