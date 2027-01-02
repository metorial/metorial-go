package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/usage"
)

// AiGatewayUsageEndpoint provides access to requests, tokens, cost and latency of the AI gateway, in total, per group or over time. Built from inference logs, so it covers the configured log retention.
type AiGatewayUsageEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayUsageEndpoint creates a new AiGatewayUsageEndpoint.
func NewAiGatewayUsageEndpoint(client *endpoint.Client) *AiGatewayUsageEndpoint {
	return &AiGatewayUsageEndpoint{client: client}
}

// AiGatewayUsageEndpointBreakdownParams contains optional query parameters for Breakdown.
type AiGatewayUsageEndpointBreakdownParams struct {
	// From - Start of the range, inclusive
	From string `json:"from"`
	// To - End of the range, exclusive. Must be after from. Ranges reach back no further than log retention and at most 400 days.
	To string `json:"to"`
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

// AiGatewayUsageEndpointTimelineParams contains optional query parameters for Timeline.
type AiGatewayUsageEndpointTimelineParams struct {
	// From - Start of the range, inclusive
	From string `json:"from"`
	// To - End of the range, exclusive. Must be after from. Ranges reach back no further than log retention and at most 400 days.
	To string `json:"to"`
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

// Breakdown returns usage totals for a range, optionally grouped by a dimension such as model or token. Groups past the limit are summed into other.
func (e *AiGatewayUsageEndpoint) Breakdown(instanceId string, params *AiGatewayUsageEndpointBreakdownParams) (*usage.AiGatewayUsageBreakdownOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "usage", "breakdown"},
		Query: query,
	}
	var result usage.AiGatewayUsageBreakdownOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Timeline returns usage in fixed-width buckets aligned to UTC, oldest first, optionally split into series by a dimension. A range can span at most 1500 buckets.
func (e *AiGatewayUsageEndpoint) Timeline(instanceId string, params *AiGatewayUsageEndpointTimelineParams) (*usage.AiGatewayUsageTimelineOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "usage", "timeline"},
		Query: query,
	}
	var result usage.AiGatewayUsageTimelineOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
