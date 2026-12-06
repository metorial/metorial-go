package alertrecipients

import (
	"encoding/json"
	"time"
)

// AiGatewayAlertRecipientsListOutputItemsMember - Member who receives the alert. `null` when the member is no longer active in the organization.
type AiGatewayAlertRecipientsListOutputItemsMember struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the member.
	Email string `json:"email"`
	// Role - Role of the member in the organization. It does not affect whether the member can receive alerts.
	Role string `json:"role"`
}

// AiGatewayAlertRecipientsListOutputItems represents the ai gateway alert recipients list output items type.
type AiGatewayAlertRecipientsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// LimitAlertId - Alert the member receives. `null` when the member receives every alert of the instance.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
	// Member - Member who receives the alert. `null` when the member is no longer active in the organization.
	Member *AiGatewayAlertRecipientsListOutputItemsMember `json:"member,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayAlertRecipientsListOutputPagination represents the ai gateway alert recipients list output pagination type.
type AiGatewayAlertRecipientsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayAlertRecipientsListOutput represents the ai gateway alert recipients list output type.
type AiGatewayAlertRecipientsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                       `json:"object"`
	Items      []AiGatewayAlertRecipientsListOutputItems    `json:"items"`
	Pagination AiGatewayAlertRecipientsListOutputPagination `json:"pagination"`
}

// MapAiGatewayAlertRecipientsListOutputFromJSON deserializes JSON data into a AiGatewayAlertRecipientsListOutput.
func MapAiGatewayAlertRecipientsListOutputFromJSON(data []byte) (*AiGatewayAlertRecipientsListOutput, error) {
	var v AiGatewayAlertRecipientsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayAlertRecipientsListOutputToJSON serializes a AiGatewayAlertRecipientsListOutput to JSON.
func MapAiGatewayAlertRecipientsListOutputToJSON(v *AiGatewayAlertRecipientsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayAlertRecipientsListQuery represents the ai gateway alert recipients list query type.
type AiGatewayAlertRecipientsListQuery struct {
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

// MapAiGatewayAlertRecipientsListQueryFromJSON deserializes JSON data into a AiGatewayAlertRecipientsListQuery.
func MapAiGatewayAlertRecipientsListQueryFromJSON(data []byte) (*AiGatewayAlertRecipientsListQuery, error) {
	var v AiGatewayAlertRecipientsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayAlertRecipientsListQueryToJSON serializes a AiGatewayAlertRecipientsListQuery to JSON.
func MapAiGatewayAlertRecipientsListQueryToJSON(v *AiGatewayAlertRecipientsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
