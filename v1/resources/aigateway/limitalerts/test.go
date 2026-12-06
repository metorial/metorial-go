package limitalerts

import (
	"encoding/json"
	"time"
)

// AiGatewayLimitAlertsTestOutputToken - Token whose limit the alert watches. `null` unless `scope` is `token`.
type AiGatewayLimitAlertsTestOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayLimitAlertsTestOutputConsumer - Consumer whose limit the alert watches. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayLimitAlertsTestOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayLimitAlertsTestOutputLimit - Limit the alert watches, with its current usage.
type AiGatewayLimitAlertsTestOutputLimit struct {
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

// AiGatewayLimitAlertsTestOutputRecipients represents the ai gateway limit alerts test output recipients type.
type AiGatewayLimitAlertsTestOutputRecipients struct {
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

// AiGatewayLimitAlertsTestOutputLastTrigger - Latest notification this alert sent. `null` when it has not sent any.
type AiGatewayLimitAlertsTestOutputLastTrigger struct {
	// Threshold - Percentage of the limit that was crossed.
	Threshold float64 `json:"threshold"`
	// Used - Usage when the threshold was crossed.
	Used float64 `json:"used"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// DeliveredAt - When the notification was sent. `null` while delivery is pending.
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
}

// AiGatewayLimitAlertsTestOutput represents the ai gateway limit alerts test output type.
type AiGatewayLimitAlertsTestOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the alert has none.
	Name *string `json:"name,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Token - Token whose limit the alert watches. `null` unless `scope` is `token`.
	Token *AiGatewayLimitAlertsTestOutputToken `json:"token,omitempty"`
	// Consumer - Consumer whose limit the alert watches. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayLimitAlertsTestOutputConsumer `json:"consumer,omitempty"`
	// Limit - Limit the alert watches, with its current usage.
	Limit AiGatewayLimitAlertsTestOutputLimit `json:"limit"`
	// Thresholds - Percentages of the limit that send a notification. Each one fires at most once per limit window.
	Thresholds []float64 `json:"thresholds"`
	// Enabled - Whether the alert is evaluated. Disabled alerts never send notifications.
	Enabled bool `json:"enabled"`
	// Status - `active` when the alert is enabled and someone receives it. `disabled` when `enabled` is `false`. `no_recipients` when it is enabled but neither the alert nor the instance has a recipient, so triggers are recorded without being sent.
	Status string `json:"status"`
	// Recipients - Members who receive this alert specifically, up to 50. Members subscribed to every alert of the instance are listed by the alert recipients endpoint with `all_alerts`.
	Recipients []AiGatewayLimitAlertsTestOutputRecipients `json:"recipients"`
	// RecipientCount - Number of members who receive this alert specifically. Can be higher than the length of `recipients`.
	RecipientCount float64 `json:"recipient_count"`
	// LastTrigger - Latest notification this alert sent. `null` when it has not sent any.
	LastTrigger *AiGatewayLimitAlertsTestOutputLastTrigger `json:"last_trigger,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayLimitAlertsTestOutputFromJSON deserializes JSON data into a AiGatewayLimitAlertsTestOutput.
func MapAiGatewayLimitAlertsTestOutputFromJSON(data []byte) (*AiGatewayLimitAlertsTestOutput, error) {
	var v AiGatewayLimitAlertsTestOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitAlertsTestOutputToJSON serializes a AiGatewayLimitAlertsTestOutput to JSON.
func MapAiGatewayLimitAlertsTestOutputToJSON(v *AiGatewayLimitAlertsTestOutput) ([]byte, error) {
	return json.Marshal(v)
}
