package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/rulesets"
)

// AiGatewayRulesetsEndpoint provides access to a ruleset bundles guardrails, caching, data handling, limits and model access. Shared rulesets are assigned to consumers, consumer groups and tokens. When a request is made, the rules of the token, its consumer, their groups and the global ruleset are combined, with rules closer to the token winning unless a ruleset enforces them.
type AiGatewayRulesetsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayRulesetsEndpoint creates a new AiGatewayRulesetsEndpoint.
func NewAiGatewayRulesetsEndpoint(client *endpoint.Client) *AiGatewayRulesetsEndpoint {
	return &AiGatewayRulesetsEndpoint{client: client}
}

// AiGatewayRulesetsEndpointListParams contains optional query parameters for List.
type AiGatewayRulesetsEndpointListParams struct {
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
	// Id - Only rulesets with one of these IDs.
	Id *any `json:"id,omitempty"`
	// Search - Only rulesets whose name contains this text.
	Search *string `json:"search,omitempty"`
}

// AiGatewayRulesetsEndpointCreateBody contains the request body for Create.
type AiGatewayRulesetsEndpointCreateBody struct {
	// Name - Display name of the ruleset.
	Name string `json:"name"`
	// Description - What the ruleset is for, up to 500 characters.
	Description *string `json:"description,omitempty"`
	// Config - The rules the ruleset sets. A section that is omitted is left to other rulesets.
	Config *map[string]any `json:"config,omitempty"`
}

// AiGatewayRulesetsEndpointUpdateBody contains the request body for Update.
type AiGatewayRulesetsEndpointUpdateBody struct {
	// Name - Display name of the ruleset.
	Name *string `json:"name,omitempty"`
	// Description - Description. Pass `null` to remove it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Config - The rules to change. Each section you send replaces that section as a whole, `null` removes it, and sections you omit stay as they are.
	Config *map[string]any `json:"config,omitempty"`
}

// AiGatewayRulesetsEndpointReorderBody contains the request body for Reorder.
type AiGatewayRulesetsEndpointReorderBody struct {
	// BeforeRulesetId - Place the ruleset directly before this one.
	BeforeRulesetId *string `json:"before_ruleset_id,omitempty"`
	// AfterRulesetId - Place the ruleset directly after this one.
	AfterRulesetId *string `json:"after_ruleset_id,omitempty"`
}

// List returns a paginated list of shared rulesets in priority order, with the global ruleset first if it exists. The custom rules of tokens and consumers are listed with the custom rules endpoints.
func (e *AiGatewayRulesetsEndpoint) List(instanceId string, params *AiGatewayRulesetsEndpointListParams) (*rulesets.AiGatewayRulesetsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "rulesets"},
		Query: query,
	}
	var result rulesets.AiGatewayRulesetsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a ruleset with its rules and the number of limits and assignments.
func (e *AiGatewayRulesetsEndpoint) Get(instanceId string, rulesetId string) (*rulesets.AiGatewayRulesetsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId},
	}
	var result rulesets.AiGatewayRulesetsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a shared ruleset. It does nothing until you assign it to consumers, groups or tokens. Add limits and model access rules with their endpoints, using the ruleset ID.
func (e *AiGatewayRulesetsEndpoint) Create(instanceId string, body *AiGatewayRulesetsEndpointCreateBody) (*rulesets.AiGatewayRulesetsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets"},
		Body: body,
	}
	var result rulesets.AiGatewayRulesetsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates the name, description or rules of a ruleset. Each section of `config` you send replaces that section. Changes apply to new requests within seconds.
func (e *AiGatewayRulesetsEndpoint) Update(instanceId string, rulesetId string, body *AiGatewayRulesetsEndpointUpdateBody) (*rulesets.AiGatewayRulesetsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId},
		Body: body,
	}
	var result rulesets.AiGatewayRulesetsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a ruleset together with its limits, model access rules and assignments. Requests that relied on it fall back to the remaining rulesets.
func (e *AiGatewayRulesetsEndpoint) Delete(instanceId string, rulesetId string) (*rulesets.AiGatewayRulesetsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId},
	}
	var result rulesets.AiGatewayRulesetsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Reorder moves a shared ruleset in the priority order. When two shared rulesets assigned to the same subject disagree, the one listed first wins. Pass the ruleset to place it before or after.
func (e *AiGatewayRulesetsEndpoint) Reorder(instanceId string, rulesetId string, body *AiGatewayRulesetsEndpointReorderBody) (*rulesets.AiGatewayRulesetsReorderOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId, "reorder"},
		Body: body,
	}
	var result rulesets.AiGatewayRulesetsReorderOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
