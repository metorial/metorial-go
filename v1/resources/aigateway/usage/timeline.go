package usage

import (
	"encoding/json"
	"time"
)

// AiGatewayUsageTimelineOutputKeys represents the ai gateway usage timeline output keys type.
type AiGatewayUsageTimelineOutputKeys struct {
	// Key - A series key: a value of the group_by dimension, `none` for requests without a value, or `other` for everything outside the largest groups
	Key string `json:"key"`
	// Label - A display name for the key. Null when it has none.
	Label *string `json:"label,omitempty"`
}

// AiGatewayUsageTimelineOutputBucketsTotal - All requests in the bucket
type AiGatewayUsageTimelineOutputBucketsTotal struct {
	// Requests - All requests
	Requests float64 `json:"requests"`
	// Succeeded - Requests that succeeded
	Succeeded float64 `json:"succeeded"`
	// Failed - Requests that were refused or broken off by the provider
	Failed float64 `json:"failed"`
	// Rejected - Requests rejected before reaching a provider, e.g. by limits, guardrails or invalid parameters
	Rejected float64 `json:"rejected"`
	// Cancelled - Requests the client cancelled
	Cancelled float64 `json:"cancelled"`
	// InputTokens - All input tokens
	InputTokens float64 `json:"input_tokens"`
	// OutputTokens - All output tokens
	OutputTokens float64 `json:"output_tokens"`
	// CostUsd - Total USD for inference, virtual model routing, tool intent classification and gateway fees. Includes configured estimates for self-hosted classifiers.
	CostUsd float64 `json:"cost_usd"`
	// GatewayFeeUsd - Gateway fees in USD included in `cost_usd` for internal reporting only.
	GatewayFeeUsd float64 `json:"gateway_fee_usd"`
	// MetorialCostUsd - The part of cost_usd Metorial bills: requests served by the Metorial provider and decisions that ran on it, in USD
	MetorialCostUsd float64 `json:"metorial_cost_usd"`
}

// AiGatewayUsageTimelineOutputBucketsLatencyMs - How long the requests in the bucket took, across all series. The median is estimated from duration buckets and can be off by up to 10%.
type AiGatewayUsageTimelineOutputBucketsLatencyMs struct {
	// Avg - The average request duration, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
	// P50 - The median request duration, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
}

// AiGatewayUsageTimelineOutputBucketsTimeToFirstTokenMs - How long the streamed requests in the bucket took to produce their first token, across all series.
type AiGatewayUsageTimelineOutputBucketsTimeToFirstTokenMs struct {
	// Avg - The average time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageTimelineOutputBuckets represents the ai gateway usage timeline output buckets type.
type AiGatewayUsageTimelineOutputBuckets struct {
	// Start - When the bucket starts
	Start time.Time `json:"start"`
	// Total - All requests in the bucket
	Total AiGatewayUsageTimelineOutputBucketsTotal `json:"total"`
	// Series - Requests in the bucket per series key. Keys without requests in the bucket are left out.
	Series map[string]map[string]any `json:"series"`
	// LatencyMs - How long the requests in the bucket took, across all series. The median is estimated from duration buckets and can be off by up to 10%.
	LatencyMs AiGatewayUsageTimelineOutputBucketsLatencyMs `json:"latency_ms"`
	// TimeToFirstTokenMs - How long the streamed requests in the bucket took to produce their first token, across all series.
	TimeToFirstTokenMs AiGatewayUsageTimelineOutputBucketsTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayUsageTimelineOutput represents the ai gateway usage timeline output type.
type AiGatewayUsageTimelineOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Interval - The width of every bucket
	Interval string `json:"interval"`
	// From - The start of the first bucket. Rounded down to a whole interval.
	From time.Time `json:"from"`
	// To - The end of the range, exclusive
	To time.Time `json:"to"`
	// GroupBy - The dimension series are split by. Null without grouping.
	GroupBy *string `json:"group_by,omitempty"`
	// Keys - The series in every bucket, largest first: the 8 largest groups over the whole range by cost, then `other`. Empty without grouping.
	Keys []AiGatewayUsageTimelineOutputKeys `json:"keys"`
	// Buckets - Usage per interval, oldest first. Intervals without requests are included with zeros.
	Buckets []AiGatewayUsageTimelineOutputBuckets `json:"buckets"`
}

// MapAiGatewayUsageTimelineOutputFromJSON deserializes JSON data into a AiGatewayUsageTimelineOutput.
func MapAiGatewayUsageTimelineOutputFromJSON(data []byte) (*AiGatewayUsageTimelineOutput, error) {
	var v AiGatewayUsageTimelineOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayUsageTimelineOutputToJSON serializes a AiGatewayUsageTimelineOutput to JSON.
func MapAiGatewayUsageTimelineOutputToJSON(v *AiGatewayUsageTimelineOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayUsageTimelineQuery represents the ai gateway usage timeline query type.
type AiGatewayUsageTimelineQuery struct {
	// From - Start of the range, inclusive
	From time.Time `json:"from"`
	// To - End of the range, exclusive. Must be after from. Ranges reach back no further than log retention and at most 400 days.
	To time.Time `json:"to"`
	// TokenId - Only requests made with these AI gateway tokens. Repeat the parameter to match any of several values.
	TokenId *any `json:"token_id,omitempty"`
	// ConsumerId - Only requests made with tokens of these consumers. Repeat the parameter to match any of several values.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// CaseCode - Only requests with these case codes. `none` matches requests without a code and `invalid` matches requests with a malformed one. Requires the `instance.ai_gateway.inference_log:read` scope. Repeat the parameter to match any of several values.
	CaseCode *any `json:"case_code,omitempty"`
	// ConsumerGroupId - Only requests whose cost was assigned to these consumer groups when they were made. `none` matches requests without a group. Repeat the parameter to match any of several values.
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// CostCenter - Only requests whose consumer group had one of these cost centers when they were made. `none` matches requests without a cost center. Repeat the parameter to match any of several values.
	CostCenter *any `json:"cost_center,omitempty"`
	// SessionId - Only requests from one of these sessions. Use up to 50 `session_id` values from inference logs.
	SessionId *any `json:"session_id,omitempty"`
	// ConversationId - Only requests from one of these conversations. Use up to 50 `conversation_id` values from inference logs.
	ConversationId *any `json:"conversation_id,omitempty"`
	// RequestClass - Only requests with one of these recorded purposes. Excludes unclassified requests. Repeat the parameter to match any of several values.
	RequestClass *any `json:"request_class,omitempty"`
	// UnattributedBackground - Use `true` for `auxiliary`, `connection_check` and `title_generation` requests with neither a session ID nor a conversation ID. Use `false` to exclude them.
	UnattributedBackground *bool `json:"unattributed_background,omitempty"`
	// Model - Only requests served by these models, by slug. Repeat the parameter to match any of several values.
	Model *any `json:"model,omitempty"`
	// VirtualModelId - Only requests routed by these virtual models. Repeat the parameter to match any of several values.
	VirtualModelId *any `json:"virtual_model_id,omitempty"`
	// RuleId - Only requests routed by these virtual model rules, as `<virtual_model_id>:<rule_id>` since rule ids are only unique within a virtual model. Repeat the parameter to match any of several values.
	RuleId *any `json:"rule_id,omitempty"`
	// Provider - Only requests served by these providers, by slug. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	Provider *any `json:"provider,omitempty"`
	// ProviderConnectionId - Only requests served through these provider connections. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	ProviderConnectionId *any `json:"provider_connection_id,omitempty"`
	// Status - Only requests that ended this way. Repeat the parameter to match any of several values.
	Status *any `json:"status,omitempty"`
	// Source - Only requests from these sources: `api` for AI gateway tokens, `playground` for the dashboard playground. Repeat the parameter to match any of several values.
	Source *any `json:"source,omitempty"`
	// CacheHit - true for only requests served from the response cache, false for only requests that were not
	CacheHit *bool `json:"cache_hit,omitempty"`
	// Flagged - `true` for only requests whose answer was flagged, `false` for only requests without a flag. Requires the `instance.ai_gateway.inference_log:read` scope
	Flagged *bool `json:"flagged,omitempty"`
	// GuardrailCheck - Only requests where this guardrail check matched, e.g. `pii`
	GuardrailCheck *string `json:"guardrail_check,omitempty"`
	// GuardrailAction - Only requests where a guardrail matched and took this action
	GuardrailAction *string `json:"guardrail_action,omitempty"`
	// Interval - The width of every bucket. Omit to pick the smallest interval that gives at most 500 buckets.
	Interval *string `json:"interval,omitempty"`
	// GroupBy - Split every bucket into series by this dimension: the 8 largest groups over the whole range by cost, plus other. Omit for totals only.
	GroupBy *string `json:"group_by,omitempty"`
}

// MapAiGatewayUsageTimelineQueryFromJSON deserializes JSON data into a AiGatewayUsageTimelineQuery.
func MapAiGatewayUsageTimelineQueryFromJSON(data []byte) (*AiGatewayUsageTimelineQuery, error) {
	var v AiGatewayUsageTimelineQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayUsageTimelineQueryToJSON serializes a AiGatewayUsageTimelineQuery to JSON.
func MapAiGatewayUsageTimelineQueryToJSON(v *AiGatewayUsageTimelineQuery) ([]byte, error) {
	return json.Marshal(v)
}
