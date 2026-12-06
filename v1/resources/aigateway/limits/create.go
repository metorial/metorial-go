package limits

import (
	"encoding/json"
	"time"
)

// AiGatewayLimitsCreateOutputRuleset - The ruleset this belongs to.
type AiGatewayLimitsCreateOutputRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayLimitsCreateOutputToken - Token the limit counts. `null` unless `scope` is `token`.
type AiGatewayLimitsCreateOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayLimitsCreateOutputConsumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayLimitsCreateOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayLimitsCreateOutput represents the ai gateway limits create output type.
type AiGatewayLimitsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the limit has none.
	Name *string `json:"name,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayLimitsCreateOutputRuleset `json:"ruleset"`
	// Token - Token the limit counts. `null` unless `scope` is `token`.
	Token *AiGatewayLimitsCreateOutputToken `json:"token,omitempty"`
	// Consumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayLimitsCreateOutputConsumer `json:"consumer,omitempty"`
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

// MapAiGatewayLimitsCreateOutputFromJSON deserializes JSON data into a AiGatewayLimitsCreateOutput.
func MapAiGatewayLimitsCreateOutputFromJSON(data []byte) (*AiGatewayLimitsCreateOutput, error) {
	var v AiGatewayLimitsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsCreateOutputToJSON serializes a AiGatewayLimitsCreateOutput to JSON.
func MapAiGatewayLimitsCreateOutputToJSON(v *AiGatewayLimitsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLimitsCreateBody represents the ai gateway limits create body type.
type AiGatewayLimitsCreateBody struct {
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

// MapAiGatewayLimitsCreateBodyFromJSON deserializes JSON data into a AiGatewayLimitsCreateBody.
func MapAiGatewayLimitsCreateBodyFromJSON(data []byte) (*AiGatewayLimitsCreateBody, error) {
	var v AiGatewayLimitsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsCreateBodyToJSON serializes a AiGatewayLimitsCreateBody to JSON.
func MapAiGatewayLimitsCreateBodyToJSON(v *AiGatewayLimitsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
