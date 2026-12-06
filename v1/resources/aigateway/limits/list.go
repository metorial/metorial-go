package limits

import (
	"encoding/json"
	"time"
)

// AiGatewayLimitsListOutputItemsRuleset - The ruleset this belongs to.
type AiGatewayLimitsListOutputItemsRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayLimitsListOutputItemsToken - Token the limit counts. `null` unless `scope` is `token`.
type AiGatewayLimitsListOutputItemsToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayLimitsListOutputItemsConsumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayLimitsListOutputItemsConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayLimitsListOutputItems represents the ai gateway limits list output items type.
type AiGatewayLimitsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name. `null` when the limit has none.
	Name *string `json:"name,omitempty"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayLimitsListOutputItemsRuleset `json:"ruleset"`
	// Token - Token the limit counts. `null` unless `scope` is `token`.
	Token *AiGatewayLimitsListOutputItemsToken `json:"token,omitempty"`
	// Consumer - Consumer the limit counts. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayLimitsListOutputItemsConsumer `json:"consumer,omitempty"`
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

// AiGatewayLimitsListOutputPagination represents the ai gateway limits list output pagination type.
type AiGatewayLimitsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayLimitsListOutput represents the ai gateway limits list output type.
type AiGatewayLimitsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                              `json:"object"`
	Items      []AiGatewayLimitsListOutputItems    `json:"items"`
	Pagination AiGatewayLimitsListOutputPagination `json:"pagination"`
}

// MapAiGatewayLimitsListOutputFromJSON deserializes JSON data into a AiGatewayLimitsListOutput.
func MapAiGatewayLimitsListOutputFromJSON(data []byte) (*AiGatewayLimitsListOutput, error) {
	var v AiGatewayLimitsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsListOutputToJSON serializes a AiGatewayLimitsListOutput to JSON.
func MapAiGatewayLimitsListOutputToJSON(v *AiGatewayLimitsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLimitsListQuery represents the ai gateway limits list query type.
type AiGatewayLimitsListQuery struct {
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

// MapAiGatewayLimitsListQueryFromJSON deserializes JSON data into a AiGatewayLimitsListQuery.
func MapAiGatewayLimitsListQueryFromJSON(data []byte) (*AiGatewayLimitsListQuery, error) {
	var v AiGatewayLimitsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLimitsListQueryToJSON serializes a AiGatewayLimitsListQuery to JSON.
func MapAiGatewayLimitsListQueryToJSON(v *AiGatewayLimitsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
