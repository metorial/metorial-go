package usage

import (
	"encoding/json"
	"time"
)

// AiGatewayUsageBreakdownOutputRowsLatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
type AiGatewayUsageBreakdownOutputRowsLatencyMs struct {
	// P50 - The median request duration, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - The 95th percentile request duration, in ms. Null without requests, or when this grouping does not measure it.
	P95 *float64 `json:"p95,omitempty"`
	// Avg - The average request duration, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputRowsTimeToFirstTokenMs - How long streamed requests took to produce their first token
type AiGatewayUsageBreakdownOutputRowsTimeToFirstTokenMs struct {
	// P50 - The median time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// Avg - The average time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputRows represents the ai gateway usage breakdown output rows type.
type AiGatewayUsageBreakdownOutputRows struct {
	// Key - The value of the group_by dimension, e.g. a model slug or token ID. `metorial` stands for the Metorial provider in provider_connection groups, and `playground` for playground sessions in token groups. `invalid` stands for malformed codes in case_code groups. Null for requests without a value, e.g. direct requests grouped by virtual_model.
	Key *string `json:"key,omitempty"`
	// Label - A display name for the key, such as the model, token or consumer name. Null when the key has no name or the resource no longer exists.
	Label *string `json:"label,omitempty"`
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
	// CacheReadTokens - Input tokens read from the prompt cache
	CacheReadTokens float64 `json:"cache_read_tokens"`
	// CacheWriteTokens - Input tokens written to the prompt cache
	CacheWriteTokens float64 `json:"cache_write_tokens"`
	// ReasoningTokens - Output tokens used for reasoning
	ReasoningTokens float64 `json:"reasoning_tokens"`
	// CustomerCostUsd - USD attributed to your provider connections, including estimates for self-hosted classifiers. Metorial does not bill this amount.
	CustomerCostUsd float64 `json:"customer_cost_usd"`
	// DecisionCostUsd - USD included in `cost_usd` for virtual model routing and tool intent classification. Self-hosted calls use your estimate. Free or unpriced calls and reused answers contribute zero.
	DecisionCostUsd float64 `json:"decision_cost_usd"`
	// CacheHits - Requests served from the response cache
	CacheHits float64 `json:"cache_hits"`
	// SavedUsd - What requests served from the response cache would have cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedInputTokens - Input tokens of responses served from the response cache. No provider processed them, so input_tokens leaves them out
	ServedInputTokens float64 `json:"served_input_tokens"`
	// ServedOutputTokens - Output tokens of responses served from the response cache. No provider generated them, so output_tokens leaves them out
	ServedOutputTokens float64 `json:"served_output_tokens"`
	// GuardrailBlocked - Requests a guardrail rejected
	GuardrailBlocked float64 `json:"guardrail_blocked"`
	// GuardrailFlagged - Requests where a guardrail matched without rejecting them
	GuardrailFlagged float64 `json:"guardrail_flagged"`
	// Flagged - Requests whose answer the person who made them flagged. `null` without the `instance.ai_gateway.inference_log:read` scope.
	Flagged *float64 `json:"flagged,omitempty"`
	// LatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
	LatencyMs AiGatewayUsageBreakdownOutputRowsLatencyMs `json:"latency_ms"`
	// TimeToFirstTokenMs - How long streamed requests took to produce their first token
	TimeToFirstTokenMs AiGatewayUsageBreakdownOutputRowsTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayUsageBreakdownOutputOtherLatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
type AiGatewayUsageBreakdownOutputOtherLatencyMs struct {
	// P50 - The median request duration, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - The 95th percentile request duration, in ms. Null without requests, or when this grouping does not measure it.
	P95 *float64 `json:"p95,omitempty"`
	// Avg - The average request duration, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputOtherTimeToFirstTokenMs - How long streamed requests took to produce their first token
type AiGatewayUsageBreakdownOutputOtherTimeToFirstTokenMs struct {
	// P50 - The median time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// Avg - The average time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputOther - Every group past the limit, summed. Null when all groups fit in rows.
type AiGatewayUsageBreakdownOutputOther struct {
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
	// CacheReadTokens - Input tokens read from the prompt cache
	CacheReadTokens float64 `json:"cache_read_tokens"`
	// CacheWriteTokens - Input tokens written to the prompt cache
	CacheWriteTokens float64 `json:"cache_write_tokens"`
	// ReasoningTokens - Output tokens used for reasoning
	ReasoningTokens float64 `json:"reasoning_tokens"`
	// CustomerCostUsd - USD attributed to your provider connections, including estimates for self-hosted classifiers. Metorial does not bill this amount.
	CustomerCostUsd float64 `json:"customer_cost_usd"`
	// DecisionCostUsd - USD included in `cost_usd` for virtual model routing and tool intent classification. Self-hosted calls use your estimate. Free or unpriced calls and reused answers contribute zero.
	DecisionCostUsd float64 `json:"decision_cost_usd"`
	// CacheHits - Requests served from the response cache
	CacheHits float64 `json:"cache_hits"`
	// SavedUsd - What requests served from the response cache would have cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedInputTokens - Input tokens of responses served from the response cache. No provider processed them, so input_tokens leaves them out
	ServedInputTokens float64 `json:"served_input_tokens"`
	// ServedOutputTokens - Output tokens of responses served from the response cache. No provider generated them, so output_tokens leaves them out
	ServedOutputTokens float64 `json:"served_output_tokens"`
	// GuardrailBlocked - Requests a guardrail rejected
	GuardrailBlocked float64 `json:"guardrail_blocked"`
	// GuardrailFlagged - Requests where a guardrail matched without rejecting them
	GuardrailFlagged float64 `json:"guardrail_flagged"`
	// Flagged - Requests whose answer the person who made them flagged. `null` without the `instance.ai_gateway.inference_log:read` scope.
	Flagged *float64 `json:"flagged,omitempty"`
	// LatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
	LatencyMs AiGatewayUsageBreakdownOutputOtherLatencyMs `json:"latency_ms"`
	// TimeToFirstTokenMs - How long streamed requests took to produce their first token
	TimeToFirstTokenMs AiGatewayUsageBreakdownOutputOtherTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayUsageBreakdownOutputTotalLatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
type AiGatewayUsageBreakdownOutputTotalLatencyMs struct {
	// P50 - The median request duration, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - The 95th percentile request duration, in ms. Null without requests, or when this grouping does not measure it.
	P95 *float64 `json:"p95,omitempty"`
	// Avg - The average request duration, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputTotalTimeToFirstTokenMs - How long streamed requests took to produce their first token
type AiGatewayUsageBreakdownOutputTotalTimeToFirstTokenMs struct {
	// P50 - The median time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// Avg - The average time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputTotal - All requests in the range
type AiGatewayUsageBreakdownOutputTotal struct {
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
	// CacheReadTokens - Input tokens read from the prompt cache
	CacheReadTokens float64 `json:"cache_read_tokens"`
	// CacheWriteTokens - Input tokens written to the prompt cache
	CacheWriteTokens float64 `json:"cache_write_tokens"`
	// ReasoningTokens - Output tokens used for reasoning
	ReasoningTokens float64 `json:"reasoning_tokens"`
	// CustomerCostUsd - USD attributed to your provider connections, including estimates for self-hosted classifiers. Metorial does not bill this amount.
	CustomerCostUsd float64 `json:"customer_cost_usd"`
	// DecisionCostUsd - USD included in `cost_usd` for virtual model routing and tool intent classification. Self-hosted calls use your estimate. Free or unpriced calls and reused answers contribute zero.
	DecisionCostUsd float64 `json:"decision_cost_usd"`
	// CacheHits - Requests served from the response cache
	CacheHits float64 `json:"cache_hits"`
	// SavedUsd - What requests served from the response cache would have cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedInputTokens - Input tokens of responses served from the response cache. No provider processed them, so input_tokens leaves them out
	ServedInputTokens float64 `json:"served_input_tokens"`
	// ServedOutputTokens - Output tokens of responses served from the response cache. No provider generated them, so output_tokens leaves them out
	ServedOutputTokens float64 `json:"served_output_tokens"`
	// GuardrailBlocked - Requests a guardrail rejected
	GuardrailBlocked float64 `json:"guardrail_blocked"`
	// GuardrailFlagged - Requests where a guardrail matched without rejecting them
	GuardrailFlagged float64 `json:"guardrail_flagged"`
	// Flagged - Requests whose answer the person who made them flagged. `null` without the `instance.ai_gateway.inference_log:read` scope.
	Flagged *float64 `json:"flagged,omitempty"`
	// LatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
	LatencyMs AiGatewayUsageBreakdownOutputTotalLatencyMs `json:"latency_ms"`
	// TimeToFirstTokenMs - How long streamed requests took to produce their first token
	TimeToFirstTokenMs AiGatewayUsageBreakdownOutputTotalTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayUsageBreakdownOutputPreviousTotalLatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
type AiGatewayUsageBreakdownOutputPreviousTotalLatencyMs struct {
	// P50 - The median request duration, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - The 95th percentile request duration, in ms. Null without requests, or when this grouping does not measure it.
	P95 *float64 `json:"p95,omitempty"`
	// Avg - The average request duration, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputPreviousTotalTimeToFirstTokenMs - How long streamed requests took to produce their first token
type AiGatewayUsageBreakdownOutputPreviousTotalTimeToFirstTokenMs struct {
	// P50 - The median time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	P50 *float64 `json:"p50,omitempty"`
	// Avg - The average time until the first token, in ms. Null without requests, or when this grouping does not measure it.
	Avg *float64 `json:"avg,omitempty"`
}

// AiGatewayUsageBreakdownOutputPreviousTotal - All requests in the same-length range right before from. Only set with compare_to_previous.
type AiGatewayUsageBreakdownOutputPreviousTotal struct {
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
	// CacheReadTokens - Input tokens read from the prompt cache
	CacheReadTokens float64 `json:"cache_read_tokens"`
	// CacheWriteTokens - Input tokens written to the prompt cache
	CacheWriteTokens float64 `json:"cache_write_tokens"`
	// ReasoningTokens - Output tokens used for reasoning
	ReasoningTokens float64 `json:"reasoning_tokens"`
	// CustomerCostUsd - USD attributed to your provider connections, including estimates for self-hosted classifiers. Metorial does not bill this amount.
	CustomerCostUsd float64 `json:"customer_cost_usd"`
	// DecisionCostUsd - USD included in `cost_usd` for virtual model routing and tool intent classification. Self-hosted calls use your estimate. Free or unpriced calls and reused answers contribute zero.
	DecisionCostUsd float64 `json:"decision_cost_usd"`
	// CacheHits - Requests served from the response cache
	CacheHits float64 `json:"cache_hits"`
	// SavedUsd - What requests served from the response cache would have cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedInputTokens - Input tokens of responses served from the response cache. No provider processed them, so input_tokens leaves them out
	ServedInputTokens float64 `json:"served_input_tokens"`
	// ServedOutputTokens - Output tokens of responses served from the response cache. No provider generated them, so output_tokens leaves them out
	ServedOutputTokens float64 `json:"served_output_tokens"`
	// GuardrailBlocked - Requests a guardrail rejected
	GuardrailBlocked float64 `json:"guardrail_blocked"`
	// GuardrailFlagged - Requests where a guardrail matched without rejecting them
	GuardrailFlagged float64 `json:"guardrail_flagged"`
	// Flagged - Requests whose answer the person who made them flagged. `null` without the `instance.ai_gateway.inference_log:read` scope.
	Flagged *float64 `json:"flagged,omitempty"`
	// LatencyMs - How long requests took. Percentiles are estimated from duration buckets and can be off by up to 10%.
	LatencyMs AiGatewayUsageBreakdownOutputPreviousTotalLatencyMs `json:"latency_ms"`
	// TimeToFirstTokenMs - How long streamed requests took to produce their first token
	TimeToFirstTokenMs AiGatewayUsageBreakdownOutputPreviousTotalTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayUsageBreakdownOutput represents the ai gateway usage breakdown output type.
type AiGatewayUsageBreakdownOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// From - The start of the range, inclusive
	From time.Time `json:"from"`
	// To - The end of the range, exclusive. Moved back to now when it was later.
	To time.Time `json:"to"`
	// GroupBy - The dimension rows are grouped by. Null when usage is not grouped.
	GroupBy *string `json:"group_by,omitempty"`
	// Rows - The largest groups, ordered by order_by. Empty when usage is not grouped.
	Rows []AiGatewayUsageBreakdownOutputRows `json:"rows"`
	// Other - Every group past the limit, summed. Null when all groups fit in rows.
	Other *AiGatewayUsageBreakdownOutputOther `json:"other,omitempty"`
	// Total - All requests in the range
	Total AiGatewayUsageBreakdownOutputTotal `json:"total"`
	// PreviousTotal - All requests in the same-length range right before from. Only set with compare_to_previous.
	PreviousTotal *AiGatewayUsageBreakdownOutputPreviousTotal `json:"previous_total,omitempty"`
}

// MapAiGatewayUsageBreakdownOutputFromJSON deserializes JSON data into a AiGatewayUsageBreakdownOutput.
func MapAiGatewayUsageBreakdownOutputFromJSON(data []byte) (*AiGatewayUsageBreakdownOutput, error) {
	var v AiGatewayUsageBreakdownOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayUsageBreakdownOutputToJSON serializes a AiGatewayUsageBreakdownOutput to JSON.
func MapAiGatewayUsageBreakdownOutputToJSON(v *AiGatewayUsageBreakdownOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayUsageBreakdownQuery represents the ai gateway usage breakdown query type.
type AiGatewayUsageBreakdownQuery struct {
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
	// GroupBy - The dimension to group by: model, provider, provider_connection (`metorial` for the Metorial provider), token (`playground` for playground sessions), consumer, virtual_model, rule (`<virtual_model_id>:<rule_id>`), status, error_code, source, case_code (requires the `instance.ai_gateway.inference_log:read` scope), consumer_group or cost_center. The last three return no percentiles or time to first token. Omit for totals only.
	GroupBy *string `json:"group_by,omitempty"`
	// OrderBy - What the largest groups are picked by. Defaults to cost.
	OrderBy *string `json:"order_by,omitempty"`
	// Limit - How many groups to return, from 1 to 100. Defaults to 10.
	Limit *float64 `json:"limit,omitempty"`
	// CompareToPrevious - Also return previous_total: the totals of the same-length range right before from
	CompareToPrevious *bool `json:"compare_to_previous,omitempty"`
}

// MapAiGatewayUsageBreakdownQueryFromJSON deserializes JSON data into a AiGatewayUsageBreakdownQuery.
func MapAiGatewayUsageBreakdownQueryFromJSON(data []byte) (*AiGatewayUsageBreakdownQuery, error) {
	var v AiGatewayUsageBreakdownQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayUsageBreakdownQueryToJSON serializes a AiGatewayUsageBreakdownQuery to JSON.
func MapAiGatewayUsageBreakdownQueryToJSON(v *AiGatewayUsageBreakdownQuery) ([]byte, error) {
	return json.Marshal(v)
}
