package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/limitalerts"
)

// AiGatewayLimitAlertsEndpoint provides access to a limit alert notifies organization members when usage crosses a share of a limit. It belongs to one limit, and members of any role can receive it.
type AiGatewayLimitAlertsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayLimitAlertsEndpoint creates a new AiGatewayLimitAlertsEndpoint.
func NewAiGatewayLimitAlertsEndpoint(client *endpoint.Client) *AiGatewayLimitAlertsEndpoint {
	return &AiGatewayLimitAlertsEndpoint{client: client}
}

// AiGatewayLimitAlertsEndpointListParams contains optional query parameters for List.
type AiGatewayLimitAlertsEndpointListParams struct {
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
	// LimitId - Only alerts on one of these limits.
	LimitId *any `json:"limit_id,omitempty"`
	// TokenId - Only alerts on limits in the custom rules of one of these tokens.
	TokenId *any `json:"token_id,omitempty"`
	// ConsumerId - Only alerts on limits in the custom rules of one of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// Enabled - Only alerts that are enabled or disabled.
	Enabled *bool `json:"enabled,omitempty"`
	// MemberId - Only alerts that one of these members receives, either directly or through a subscription to every alert of the instance.
	MemberId *any `json:"member_id,omitempty"`
	// Id - Only alerts with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayLimitAlertsEndpointCreateBody contains the request body for Create.
type AiGatewayLimitAlertsEndpointCreateBody struct {
	// LimitId - Limit the alert watches. Cannot be changed afterwards.
	LimitId string `json:"limit_id"`
	// Name - Display name. Unique names are not required.
	Name *string `json:"name,omitempty"`
	// Thresholds - Percentages of the limit, from 1 to 100, that send a notification. Each one fires at most once per limit window.
	Thresholds []float64 `json:"thresholds"`
	// Enabled - Whether the alert is evaluated. Defaults to `true`.
	Enabled *bool `json:"enabled,omitempty"`
	// MemberIds - Organization members who receive this alert, by member ID. Up to 50, of any role. Add more with the alert recipients endpoints.
	MemberIds *[]string `json:"member_ids,omitempty"`
}

// AiGatewayLimitAlertsEndpointUpdateBody contains the request body for Update.
type AiGatewayLimitAlertsEndpointUpdateBody struct {
	// Name - Display name. Pass `null` to remove the name.
	Name *nullable.Nullable[string] `json:"name,omitempty"`
	// Thresholds - Percentages of the limit, from 1 to 100, that send a notification. Each one fires at most once per limit window.
	Thresholds *[]float64 `json:"thresholds,omitempty"`
	// Enabled - Whether the alert is evaluated. Defaults to `true`.
	Enabled *bool `json:"enabled,omitempty"`
}

// List returns a paginated list of limit alerts. Filter by `limit_id`, `token_id` or `consumer_id` to narrow the list to the alerts on those limits.
func (e *AiGatewayLimitAlertsEndpoint) List(instanceId string, params *AiGatewayLimitAlertsEndpointListParams) (*limitalerts.AiGatewayLimitAlertsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "limit-alerts"},
		Query: query,
	}
	var result limitalerts.AiGatewayLimitAlertsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a limit alert.
func (e *AiGatewayLimitAlertsEndpoint) Get(instanceId string, limitAlertId string) (*limitalerts.AiGatewayLimitAlertsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limit-alerts", limitAlertId},
	}
	var result limitalerts.AiGatewayLimitAlertsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a limit alert on a limit. The ruleset, token and consumer of the alert come from the limit.
func (e *AiGatewayLimitAlertsEndpoint) Create(instanceId string, body *AiGatewayLimitAlertsEndpointCreateBody) (*limitalerts.AiGatewayLimitAlertsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limit-alerts"},
		Body: body,
	}
	var result limitalerts.AiGatewayLimitAlertsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a limit alert. Omitted fields keep their current value. The limit cannot be changed, and recipients are managed with the alert recipients endpoints.
func (e *AiGatewayLimitAlertsEndpoint) Update(instanceId string, limitAlertId string, body *AiGatewayLimitAlertsEndpointUpdateBody) (*limitalerts.AiGatewayLimitAlertsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limit-alerts", limitAlertId},
		Body: body,
	}
	var result limitalerts.AiGatewayLimitAlertsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes a limit alert and its recipients. Notifications already sent are kept.
func (e *AiGatewayLimitAlertsEndpoint) Delete(instanceId string, limitAlertId string) (*limitalerts.AiGatewayLimitAlertsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limit-alerts", limitAlertId},
	}
	var result limitalerts.AiGatewayLimitAlertsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Test sends the notification of a limit alert once, marked as a test, to the member making the request only. Calling it again within a minute is rejected.
func (e *AiGatewayLimitAlertsEndpoint) Test(instanceId string, limitAlertId string) (*limitalerts.AiGatewayLimitAlertsTestOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "limit-alerts", limitAlertId, "test"},
	}
	var result limitalerts.AiGatewayLimitAlertsTestOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
