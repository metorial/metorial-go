package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/inferencelogs"
)

// AiGatewayInferenceLogsEndpoint provides access to a record of every request made through the AI gateway: the model and provider used, tokens, cost, timing and errors. Kept for the configured log retention.
type AiGatewayInferenceLogsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayInferenceLogsEndpoint creates a new AiGatewayInferenceLogsEndpoint.
func NewAiGatewayInferenceLogsEndpoint(client *endpoint.Client) *AiGatewayInferenceLogsEndpoint {
	return &AiGatewayInferenceLogsEndpoint{client: client}
}

// AiGatewayInferenceLogsEndpointListParams contains optional query parameters for List.
type AiGatewayInferenceLogsEndpointListParams struct {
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
	// Id - Only requests with one of these inference log IDs.
	Id *any `json:"id,omitempty"`
	// From - Only requests received at or after this time. Defaults to the start of log retention.
	From *string `json:"from,omitempty"`
	// To - Only requests received before this time. Defaults to now.
	To *string `json:"to,omitempty"`
	// RequestId - The request id the client sent in x-request-id, or an inference log's id. Every other filter is ignored when set.
	RequestId *string `json:"request_id,omitempty"`
}

// AiGatewayInferenceLogsEndpointGetParams contains optional query parameters for Get.
type AiGatewayInferenceLogsEndpointGetParams struct {
	// IncludeContent - Return the stored request and response bodies. They exist only for requests made while content logging was enabled, and until their retention ends.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// List returns inference logs, newest first, without request and response content. after pages towards older logs and before towards newer ones.
func (e *AiGatewayInferenceLogsEndpoint) List(instanceId string, params *AiGatewayInferenceLogsEndpointListParams) (*inferencelogs.AiGatewayInferenceLogsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "inference-logs"},
		Query: query,
	}
	var result inferencelogs.AiGatewayInferenceLogsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves an inference log by ID. Request and response content is only returned when include_content is set.
func (e *AiGatewayInferenceLogsEndpoint) Get(instanceId string, inferenceLogId string, params *AiGatewayInferenceLogsEndpointGetParams) (*inferencelogs.AiGatewayInferenceLogsGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "inference-logs", inferenceLogId},
		Query: query,
	}
	var result inferencelogs.AiGatewayInferenceLogsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes an inference log and its stored request and response content. Usage totals computed from the log change accordingly.
func (e *AiGatewayInferenceLogsEndpoint) Delete(instanceId string, inferenceLogId string) (*inferencelogs.AiGatewayInferenceLogsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "inference-logs", inferenceLogId},
	}
	var result inferencelogs.AiGatewayInferenceLogsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
