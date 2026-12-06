package limitalerts

import (
	"encoding/json"
	"time"
)

// AiGatewayLimitAlertsListOutputItemsToken - Token whose limit the alert watches. `null` unless `scope` is `token`.
type AiGatewayLimitAlertsListOutputItemsToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayLimitAlertsListOutputItemsConsumer - Consumer whose limit the alert watches. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayLimitAlertsListOutputItemsConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayLimitAlertsListOutputItemsLimit - Limit the alert watches, with its current usage.
type AiGatewayLimitAlertsListOutputItemsLimit struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the limit has none.
	Name *string `json:"name,omitempty"`
	// Metric - What the limit counts. `spend_usd` counts what Metorial bills for requests.
	Metric string `json:"metric"`
	// Amount - The most that can be used per interval.
	Amount float64 `json:"amount"`
	// Interval - The window the amount applies to.
	Interval string `json:"interval"`
	// Mode - `enforce` rejects requests once the amount is reached. `monitor` only counts usage, for example as a budget for alerts, and never rejects.
	Mode string `json:"mode"`
	// Used - How much of the amount the current window has used. Requests still streaming are counted when they finish, so this can trail live traffic by a few seconds. Null when usage could not be read.
	Used *float64 `json:"used,omitempty"`
	// WindowStart - When the current window started
	WindowStart *time.Time `json:"window_start,omitempty"`
	// ResetsAt - When the current window ends and usage starts again from zero
	ResetsAt *time.Time `json:"resets_at,omitempty"`
}

// AiGatewayLimitAlertsListOutputItemsRecipients represents the ai gateway limit alerts list output items recipients type.
type AiGatewayLimitAlertsListOutputItemsRecipients struct {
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

// AiGatewayLimitAlertsListOutputItemsLastTrigger - Latest notification this alert sent. `null` when it has not sent any.
type AiGatewayLimitAlertsListOutputItemsLastTrigger struct {
	// Threshold - Percentage of the limit that was crossed.
	Threshold float64 `json:"threshold"`
	// Used - Usage when the threshold was crossed.
	Used float64 `json:"used"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// DeliveredAt - When the notification was sent. `null` while delivery is pending.
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}

// AiGatewayLimitAlertsListOutputItems represents the ai gateway limit alerts list output items type.
type AiGatewayLimitAlertsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the alert has none.
	Name *string `json:"name,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token whose limit the alert watches. `null` unless `scope` is `token`.
	Token *AiGatewayLimitAlertsListOutputItemsToken `json:"token,omitempty"`
	// Consumer - Consumer whose limit the alert watches. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayLimitAlertsListOutputItemsConsumer `json:"consumer,omitempty"`
	// Limit - Limit the alert watches, with its current usage.
	Limit AiGatewayLimitAlertsListOutputItemsLimit `json:"limit"`
	// Thresholds - Percentages of the limit that send a notification. Each one fires at most once per limit window.
	Thresholds []float64 `json:"thresholds"`
	// Enabled - Whether the alert is evaluated. Disabled alerts never send notifications.
	Enabled bool `json:"enabled"`
	// Status - `active` when the alert is enabled and someone receives it. `disabled` when `enabled` is `false`. `no_recipients` when it is enabled but neither the alert nor the instance has a recipient, so triggers are recorded without being sent.
	Status string `json:"status"`
	// Recipients - Members who receive this alert specifically, up to 50. Members subscribed to every alert of the instance are listed by the alert recipients endpoint with `all_alerts`.
	Recipients []AiGatewayLimitAlertsListOutputItemsRecipients `json:"recipients"`
	// RecipientCount - Number of members who receive this alert specifically. Can be higher than the length of `recipients`.
	RecipientCount float64 `json:"recipient_count"`
	// LastTrigger - Latest notification this alert sent. `null` when it has not sent any.
	LastTrigger *AiGatewayLimitAlertsListOutputItemsLastTrigger `json:"last_trigger,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayLimitAlertsListOutputPagination represents the ai gateway limit alerts list output pagination type.
type AiGatewayLimitAlertsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayLimitAlertsListOutput represents the ai gateway limit alerts list output type.
type AiGatewayLimitAlertsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                   `json:"object"`
	Items      []AiGatewayLimitAlertsListOutputItems    `json:"items"`
	Pagination AiGatewayLimitAlertsListOutputPagination `json:"pagination"`
}

// MapAiGatewayLimitAlertsListOutputFromJSON deserializes JSON data into a AiGatewayLimitAlertsListOutput.
func MapAiGatewayLimitAlertsListOutputFromJSON(data []byte) (*AiGatewayLimitAlertsListOutput, error) {
	var v AiGatewayLimitAlertsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitAlertsListOutputToJSON serializes a AiGatewayLimitAlertsListOutput to JSON.
func MapAiGatewayLimitAlertsListOutputToJSON(v *AiGatewayLimitAlertsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLimitAlertsListQuery represents the ai gateway limit alerts list query type.
type AiGatewayLimitAlertsListQuery struct {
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

// MapAiGatewayLimitAlertsListQueryFromJSON deserializes JSON data into a AiGatewayLimitAlertsListQuery.
func MapAiGatewayLimitAlertsListQueryFromJSON(data []byte) (*AiGatewayLimitAlertsListQuery, error) {
	var v AiGatewayLimitAlertsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitAlertsListQueryToJSON serializes a AiGatewayLimitAlertsListQuery to JSON.
func MapAiGatewayLimitAlertsListQueryToJSON(v *AiGatewayLimitAlertsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
