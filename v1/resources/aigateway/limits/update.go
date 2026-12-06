package limits

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayLimitsUpdateOutputRuleset - The ruleset this belongs to.
type AiGatewayLimitsUpdateOutputRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayLimitsUpdateOutputToken - Token the limit counts. `null` unless `scope` is `token`.
type AiGatewayLimitsUpdateOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayLimitsUpdateOutputConsumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayLimitsUpdateOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayLimitsUpdateOutput represents the ai gateway limits update output type.
type AiGatewayLimitsUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the limit has none.
	Name *string `json:"name,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayLimitsUpdateOutputRuleset `json:"ruleset"`
	// Token - Token the limit counts. `null` unless `scope` is `token`.
	Token *AiGatewayLimitsUpdateOutputToken `json:"token,omitempty"`
	// Consumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayLimitsUpdateOutputConsumer `json:"consumer,omitempty"`
	// Metric - What the limit counts. `spend_usd` counts what Metorial bills for requests.
	Metric string `json:"metric"`
	// Amount - The most that can be used per interval.
	Amount float64 `json:"amount"`
	// Interval - The window the amount applies to.
	Interval string `json:"interval"`
	// Mode - `enforce` rejects requests once the amount is reached. `monitor` only counts usage, for example as a budget for alerts, and never rejects.
	Mode string `json:"mode"`
	// Pool - `member` counts every token or consumer the ruleset reaches on its own. `shared` counts them together against one amount.
	Pool string `json:"pool"`
	// Enforced - Whether a ruleset further down the chain can raise or remove the limit. `false` lets a closer ruleset override it.
	Enforced bool `json:"enforced"`
	// Used - How much of the amount the current window has used. Requests still streaming are counted when they finish, so this can trail live traffic by a few seconds. Null when usage could not be read.
	Used *float64 `json:"used,omitempty"`
	// WindowStart - When the current window started
	WindowStart *time.Time `json:"window_start,omitempty"`
	// ResetsAt - When the current window ends and usage starts again from zero
	ResetsAt *time.Time `json:"resets_at,omitempty"`
	// AlertCount - Number of alerts that watch this limit.
	AlertCount float64 `json:"alert_count"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayLimitsUpdateOutputFromJSON deserializes JSON data into a AiGatewayLimitsUpdateOutput.
func MapAiGatewayLimitsUpdateOutputFromJSON(data []byte) (*AiGatewayLimitsUpdateOutput, error) {
	var v AiGatewayLimitsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsUpdateOutputToJSON serializes a AiGatewayLimitsUpdateOutput to JSON.
func MapAiGatewayLimitsUpdateOutputToJSON(v *AiGatewayLimitsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLimitsUpdateBody represents the ai gateway limits update body type.
type AiGatewayLimitsUpdateBody struct {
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

// MapAiGatewayLimitsUpdateBodyFromJSON deserializes JSON data into a AiGatewayLimitsUpdateBody.
func MapAiGatewayLimitsUpdateBodyFromJSON(data []byte) (*AiGatewayLimitsUpdateBody, error) {
	var v AiGatewayLimitsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsUpdateBodyToJSON serializes a AiGatewayLimitsUpdateBody to JSON.
func MapAiGatewayLimitsUpdateBodyToJSON(v *AiGatewayLimitsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
