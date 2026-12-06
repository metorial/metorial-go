package limitalerttriggers

import (
	"encoding/json"
	"time"
)

// AiGatewayLimitAlertTriggersListOutputItems represents the ai gateway limit alert triggers list output items type.
type AiGatewayLimitAlertTriggersListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// LimitAlertId - Alert that was triggered. `null` when the alert has been deleted.
	LimitAlertId *string `json:"limit_alert_id,omitempty"`
	// Metric - What the limit counts. `spend_usd` counts what Metorial bills for requests.
	Metric string `json:"metric"`
	// Threshold - Percentage of the limit that was crossed.
	Threshold float64 `json:"threshold"`
	// Used - Usage when the threshold was crossed.
	Used float64 `json:"used"`
	// Amount - The limit amount when the threshold was crossed.
	Amount float64 `json:"amount"`
	// Enforced - `true` when the limit rejects requests, `false` when it only monitors.
	Enforced bool `json:"enforced"`
	// WindowStart - Start of the limit window that was crossed.
	WindowStart time.Time `json:"window_start"`
	// WindowEnd - End of the limit window that was crossed.
	WindowEnd time.Time `json:"window_end"`
	// Notified - `false` when a higher threshold crossed in the same evaluation was sent instead, so this one sent no notification.
	Notified bool `json:"notified"`
	// DeliveredAt - When delivery finished. `null` while delivery is pending.
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	// DeliveryError - Why no notification was sent. `no_recipients` when nobody was subscribed. `null` when delivery succeeded or is pending.
	DeliveryError *string `json:"delivery_error,omitempty"`
	// RecipientCount - Number of members the notification went to. `null` while delivery is pending.
	RecipientCount *float64 `json:"recipient_count,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayLimitAlertTriggersListOutputPagination represents the ai gateway limit alert triggers list output pagination type.
type AiGatewayLimitAlertTriggersListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayLimitAlertTriggersListOutput represents the ai gateway limit alert triggers list output type.
type AiGatewayLimitAlertTriggersListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                          `json:"object"`
	Items      []AiGatewayLimitAlertTriggersListOutputItems    `json:"items"`
	Pagination AiGatewayLimitAlertTriggersListOutputPagination `json:"pagination"`
}

// MapAiGatewayLimitAlertTriggersListOutputFromJSON deserializes JSON data into a AiGatewayLimitAlertTriggersListOutput.
func MapAiGatewayLimitAlertTriggersListOutputFromJSON(data []byte) (*AiGatewayLimitAlertTriggersListOutput, error) {
	var v AiGatewayLimitAlertTriggersListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitAlertTriggersListOutputToJSON serializes a AiGatewayLimitAlertTriggersListOutput to JSON.
func MapAiGatewayLimitAlertTriggersListOutputToJSON(v *AiGatewayLimitAlertTriggersListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLimitAlertTriggersListQueryCreatedAt - Only return results whose trigger creation time is in this range. Set `gt`, `lt`, or both.
type AiGatewayLimitAlertTriggersListQueryCreatedAt struct {
	// Gt - Exclusive lower bound.
	Gt *time.Time `json:"gt,omitempty"`
	// Lt - Exclusive upper bound.
	Lt *time.Time `json:"lt,omitempty"`
}

// AiGatewayLimitAlertTriggersListQuery represents the ai gateway limit alert triggers list query type.
type AiGatewayLimitAlertTriggersListQuery struct {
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
	CreatedAt *AiGatewayLimitAlertTriggersListQueryCreatedAt `json:"created_at,omitempty"`
}

// MapAiGatewayLimitAlertTriggersListQueryFromJSON deserializes JSON data into a AiGatewayLimitAlertTriggersListQuery.
func MapAiGatewayLimitAlertTriggersListQueryFromJSON(data []byte) (*AiGatewayLimitAlertTriggersListQuery, error) {
	var v AiGatewayLimitAlertTriggersListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitAlertTriggersListQueryToJSON serializes a AiGatewayLimitAlertTriggersListQuery to JSON.
func MapAiGatewayLimitAlertTriggersListQueryToJSON(v *AiGatewayLimitAlertTriggersListQuery) ([]byte, error) {
	return json.Marshal(v)
}
