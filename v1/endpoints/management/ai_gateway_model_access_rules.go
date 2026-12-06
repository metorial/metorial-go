package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/modelaccessrules"
)

// AiGatewayModelAccessRulesEndpoint provides access to model access decides which models and providers the AI gateway lets requests use. Each ruleset has a policy with defaults for models and providers, and rules that allow or block a lab, model family, model, virtual model or provider. The most specific matching rule decides, and every ruleset that applies to a request has to allow it, unless a closer one overrides it.
type AiGatewayModelAccessRulesEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayModelAccessRulesEndpoint creates a new AiGatewayModelAccessRulesEndpoint.
func NewAiGatewayModelAccessRulesEndpoint(client *endpoint.Client) *AiGatewayModelAccessRulesEndpoint {
	return &AiGatewayModelAccessRulesEndpoint{client: client}
}

// AiGatewayModelAccessRulesEndpointListParams contains optional query parameters for List.
type AiGatewayModelAccessRulesEndpointListParams struct {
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
	// Scope - Pass `instance` to only return the global rules of the instance.
	Scope *string `json:"scope,omitempty"`
	// TokenId - Only the custom rules of this token.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Only the custom rules of this consumer.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Only the rules of this shared ruleset.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// TargetKind - Only rules that match one of these kinds of target.
	TargetKind *any `json:"target_kind,omitempty"`
	// Effect - Only rules with one of these effects.
	Effect *any `json:"effect,omitempty"`
	// Search - Only rules whose target slug or note contains this text.
	Search *string `json:"search,omitempty"`
	// Id - Only rules with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayModelAccessRulesEndpointCreateBody contains the request body for Create.
type AiGatewayModelAccessRulesEndpointCreateBody struct {
	// Scope - Whose rules these are: the global rules of the instance, the custom rules of one token or one consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// TokenId - Token the rules belong to. Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Consumer the rules belong to. Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Shared ruleset the rules belong to. Required for scope `ruleset`.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// Rules - Rules to set, at most 500.
	Rules []map[string]any `json:"rules"`
}

// AiGatewayModelAccessRulesEndpointUpdateBody contains the request body for Update.
type AiGatewayModelAccessRulesEndpointUpdateBody struct {
	// Effect - Whether matching requests are allowed or blocked.
	Effect *string `json:"effect,omitempty"`
	// Enforced - Whether rulesets further down the chain have to follow a `block` rule. Only blocking rules of shared and global rulesets can be enforced.
	Enforced *bool `json:"enforced,omitempty"`
	// Note - Note. Pass `null` to remove it.
	Note *nullable.Nullable[string] `json:"note,omitempty"`
}

// AiGatewayModelAccessRulesEndpointDeleteManyBody contains the request body for DeleteMany.
type AiGatewayModelAccessRulesEndpointDeleteManyBody struct {
	// RuleIds - IDs of the rules to delete, at most 500.
	RuleIds []string `json:"rule_ids"`
}

// List returns a paginated list of model access rules. Without `scope`, `token_id`, `consumer_id` or `ruleset_id`, the rules of every ruleset are returned.
func (e *AiGatewayModelAccessRulesEndpoint) List(instanceId string, params *AiGatewayModelAccessRulesEndpointListParams) (*modelaccessrules.AiGatewayModelAccessRulesListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "model-access", "rules"},
		Query: query,
	}
	var result modelaccessrules.AiGatewayModelAccessRulesListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a model access rule.
func (e *AiGatewayModelAccessRulesEndpoint) Get(instanceId string, ruleId string) (*modelaccessrules.AiGatewayModelAccessRulesGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "rules", ruleId},
	}
	var result modelaccessrules.AiGatewayModelAccessRulesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates up to 500 rules for one owner at once. A target that already has a rule for the owner gets its effect and note replaced, so sending the same list twice changes nothing. Targets must exist in the model catalog.
func (e *AiGatewayModelAccessRulesEndpoint) Create(instanceId string, body *AiGatewayModelAccessRulesEndpointCreateBody) (*modelaccessrules.AiGatewayModelAccessRulesCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "rules"},
		Body: body,
	}
	var result modelaccessrules.AiGatewayModelAccessRulesCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a rule’s effect, enforcement or note. Omitted fields keep their current value. The owner and target cannot be changed.
func (e *AiGatewayModelAccessRulesEndpoint) Update(instanceId string, ruleId string, body *AiGatewayModelAccessRulesEndpointUpdateBody) (*modelaccessrules.AiGatewayModelAccessRulesUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "rules", ruleId},
		Body: body,
	}
	var result modelaccessrules.AiGatewayModelAccessRulesUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes a rule. Requests it matched fall back to a less specific rule or the owner’s default.
func (e *AiGatewayModelAccessRulesEndpoint) Delete(instanceId string, ruleId string) (*modelaccessrules.AiGatewayModelAccessRulesDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "rules", ruleId},
	}
	var result modelaccessrules.AiGatewayModelAccessRulesDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteMany permanently deletes up to 500 rules at once. Fails without deleting anything when one of the IDs does not exist.
func (e *AiGatewayModelAccessRulesEndpoint) DeleteMany(instanceId string, body *AiGatewayModelAccessRulesEndpointDeleteManyBody) (*modelaccessrules.AiGatewayModelAccessRulesDeleteManyOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "model-access", "rules", "delete"},
		Body: body,
	}
	var result modelaccessrules.AiGatewayModelAccessRulesDeleteManyOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
