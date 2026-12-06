package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/alertrecipients"
)

// AiGatewayAlertRecipientsEndpoint provides access to an alert recipient subscribes an organization member to one limit alert, or to every alert of the instance. Members of any role can be recipients.
type AiGatewayAlertRecipientsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayAlertRecipientsEndpoint creates a new AiGatewayAlertRecipientsEndpoint.
func NewAiGatewayAlertRecipientsEndpoint(client *endpoint.Client) *AiGatewayAlertRecipientsEndpoint {
	return &AiGatewayAlertRecipientsEndpoint{client: client}
}

// AiGatewayAlertRecipientsEndpointListParams contains optional query parameters for List.
type AiGatewayAlertRecipientsEndpointListParams struct {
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
	// Id - Only recipients with one of these IDs.
	Id *any `json:"id,omitempty"`
	// LimitAlertId - Only recipients of one of these limit alerts.
	LimitAlertId *any `json:"limit_alert_id,omitempty"`
	// MemberId - Only subscriptions of one of these members.
	MemberId *any `json:"member_id,omitempty"`
	// AllAlerts - Only members subscribed to every alert of the instance. Cannot be combined with `limit_alert_id`.
	AllAlerts *bool `json:"all_alerts,omitempty"`
}

// AiGatewayAlertRecipientsEndpointCreateBody contains the request body for Create.
type AiGatewayAlertRecipientsEndpointCreateBody struct {
	// MemberId - Organization member to notify. Any active member can be a recipient.
	MemberId string `json:"member_id"`
	// LimitAlertId - Limit alert the member receives. Omit to subscribe the member to every alert of the instance, including alerts created later.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
}

// List returns a paginated list of alert recipients. Without `all_alerts`, only recipients of a single alert are returned.
func (e *AiGatewayAlertRecipientsEndpoint) List(instanceId string, params *AiGatewayAlertRecipientsEndpointListParams) (*alertrecipients.AiGatewayAlertRecipientsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "alert-recipients"},
		Query: query,
	}
	var result alertrecipients.AiGatewayAlertRecipientsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create subscribes a member to a limit alert, or to every alert of the instance when `limit_alert_id` is omitted. Fails with a conflict when the member is already subscribed.
func (e *AiGatewayAlertRecipientsEndpoint) Create(instanceId string, body *AiGatewayAlertRecipientsEndpointCreateBody) (*alertrecipients.AiGatewayAlertRecipientsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "alert-recipients"},
		Body: body,
	}
	var result alertrecipients.AiGatewayAlertRecipientsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes an alert recipient, so the member stops receiving the alert. Members can delete their own recipients with read access.
func (e *AiGatewayAlertRecipientsEndpoint) Delete(instanceId string, alertRecipientId string) (*alertrecipients.AiGatewayAlertRecipientsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "alert-recipients", alertRecipientId},
	}
	var result alertrecipients.AiGatewayAlertRecipientsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
