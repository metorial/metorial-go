package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/limits"
)

// AiGatewayLimitsEndpoint provides access to a limit caps what the AI gateway lets through per window, counting requests, tokens or spend. It belongs to a ruleset: the global rules, a shared ruleset assigned to consumers and groups, or the custom rules of one consumer or token.
type AiGatewayLimitsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayLimitsEndpoint creates a new AiGatewayLimitsEndpoint.
func NewAiGatewayLimitsEndpoint(client *endpoint.Client) *AiGatewayLimitsEndpoint {
	return &AiGatewayLimitsEndpoint{client: client}
}

// AiGatewayLimitsEndpointListParams contains optional query parameters for List.
type AiGatewayLimitsEndpointListParams struct {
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
	// Metric - Only limits that count one of these metrics.
	Metric *any `json:"metric,omitempty"`
	// Mode - Only limits in one of these modes.
	Mode *any `json:"mode,omitempty"`
	// Pool - Only limits that count in one of these pools.
	Pool *any `json:"pool,omitempty"`
	// Id - Only limits with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayLimitsEndpointCreateBody contains the request body for Create.
type AiGatewayLimitsEndpointCreateBody struct {
	// Scope - Whose rules these are: the global rules of the instance, the custom rules of one token or one consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// TokenId - Token the rules belong to. Required for scope `token`.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Consumer the rules belong to. Required for scope `consumer`.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Shared ruleset the rules belong to. Required for scope `ruleset`.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// Name - Display name. Unique names are not required.
	Name *string `json:"name,omitempty"`
	// Metric - What the limit counts. `spend_usd` counts what Metorial bills for requests.
	Metric string `json:"metric"`
	// Amount - The most that can be used per interval.
	Amount float64 `json:"amount"`
	// Interval - The window the amount applies to.
	Interval string `json:"interval"`
	// Mode - `enforce` rejects requests once the amount is reached. `monitor` only counts usage, for example as a budget for alerts, and never rejects. Defaults to `enforce`.
	Mode *string `json:"mode,omitempty"`
	// Pool - `member` counts each consumer the ruleset applies to separately. `shared` counts everyone the ruleset applies to together. Defaults to `member`.
	Pool *string `json:"pool,omitempty"`
	// Enforced - Whether rulesets further down the chain have to stay within this limit. Only limits of shared and global rulesets can be enforced.
	Enforced *bool `json:"enforced,omitempty"`
}

// AiGatewayLimitsEndpointUpdateBody contains the request body for Update.
type AiGatewayLimitsEndpointUpdateBody struct {
	// Name - Display name. Pass `null` to remove the name.
	Name *nullable.Nullable[string] `json:"name,omitempty"`
	// Amount - The most that can be used per interval.
	Amount *float64 `json:"amount,omitempty"`
	// Interval - The window the amount applies to.
	Interval *string `json:"interval,omitempty"`
	// Mode - `enforce` rejects requests once the amount is reached. `monitor` only counts usage, for example as a budget for alerts, and never rejects. Defaults to `enforce`.
	Mode *string `json:"mode,omitempty"`
	// Enforced - Whether rulesets further down the chain have to stay within this limit. Only limits of shared and global rulesets can be enforced.
	Enforced *bool `json:"enforced,omitempty"`
}

// List returns limits with their current usage. The default list contains global limits. Filter by token, consumer, ruleset or limit ID to list other limits.
func (e *AiGatewayLimitsEndpoint) List(instanceId string, params *AiGatewayLimitsEndpointListParams) (*limits.AiGatewayLimitsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "limits"},
		Query: query,
	}
	var result limits.AiGatewayLimitsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a limit with its current usage.
func (e *AiGatewayLimitsEndpoint) Get(instanceId string, limitId string) (*limits.AiGatewayLimitsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limits", limitId},
	}
	var result limits.AiGatewayLimitsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a limit in a ruleset. A limit counts independently of the others, and every limit that applies to a request has to have room left.
func (e *AiGatewayLimitsEndpoint) Create(instanceId string, body *AiGatewayLimitsEndpointCreateBody) (*limits.AiGatewayLimitsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limits"},
		Body: body,
	}
	var result limits.AiGatewayLimitsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a limit. Omitted fields keep their current value. The ruleset, metric and pool cannot be changed.
func (e *AiGatewayLimitsEndpoint) Update(instanceId string, limitId string, body *AiGatewayLimitsEndpointUpdateBody) (*limits.AiGatewayLimitsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limits", limitId},
		Body: body,
	}
	var result limits.AiGatewayLimitsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes a limit and the alerts that watch it. Requests are no longer counted against it.
func (e *AiGatewayLimitsEndpoint) Delete(instanceId string, limitId string) (*limits.AiGatewayLimitsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limits", limitId},
	}
	var result limits.AiGatewayLimitsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
