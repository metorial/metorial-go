package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/limitalerttriggers"
)

// AiGatewayLimitAlertTriggersEndpoint provides access to a limit alert trigger records one time a limit alert crossed a threshold, and whether its notification was delivered. Triggers are kept for 90 days.
type AiGatewayLimitAlertTriggersEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayLimitAlertTriggersEndpoint creates a new AiGatewayLimitAlertTriggersEndpoint.
func NewAiGatewayLimitAlertTriggersEndpoint(client *endpoint.Client) *AiGatewayLimitAlertTriggersEndpoint {
	return &AiGatewayLimitAlertTriggersEndpoint{client: client}
}

// AiGatewayLimitAlertTriggersEndpointListParams contains optional query parameters for List.
type AiGatewayLimitAlertTriggersEndpointListParams struct {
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
	// Id - Only triggers with one of these IDs.
	Id *any `json:"id,omitempty"`
	// LimitAlertId - Only triggers of one of these limit alerts.
	LimitAlertId *any `json:"limit_alert_id,omitempty"`
	// Delivered - Only triggers whose delivery has finished (`true`) or is still pending (`false`).
	Delivered *bool `json:"delivered,omitempty"`
	// CreatedAt - Only return results whose trigger creation time is in this range. Set `gt`, `lt`, or both.
	CreatedAt *map[string]any `json:"created_at,omitempty"`
}

// List returns a paginated list of limit alert triggers, newest first unless you change the order.
func (e *AiGatewayLimitAlertTriggersEndpoint) List(instanceId string, params *AiGatewayLimitAlertTriggersEndpointListParams) (*limitalerttriggers.AiGatewayLimitAlertTriggersListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "limit-alert-triggers"},
		Query: query,
	}
	var result limitalerttriggers.AiGatewayLimitAlertTriggersListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
