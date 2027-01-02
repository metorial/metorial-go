package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/exports"
)

// AiGatewayExportsEndpoint provides access to an AI gateway export is a CSV or JSONL file of inference logs or usage for a fixed time range. The file is written in the background and deleted with the export after 7 days.
type AiGatewayExportsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayExportsEndpoint creates a new AiGatewayExportsEndpoint.
func NewAiGatewayExportsEndpoint(client *endpoint.Client) *AiGatewayExportsEndpoint {
	return &AiGatewayExportsEndpoint{client: client}
}

// AiGatewayExportsEndpointCreateBody contains the request body for Create.
type AiGatewayExportsEndpointCreateBody struct {
	// Kind - logs exports one row per request. usage exports totals per group, or per time bucket when interval is set.
	Kind string `json:"kind"`
	// Format - csv or jsonl, which has one JSON object per line
	Format string `json:"format"`
	// From - Start of the range, inclusive. Defaults to 7 days before to, and is moved forward to the start of log retention.
	From *string `json:"from,omitempty"`
	// To - End of the range, exclusive. Defaults to now and cannot be later.
	To *string `json:"to,omitempty"`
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
	// GroupBy - Usage exports only. One row per value of this dimension; status and error_code cannot be combined with interval. case_code and cost_allocation require the `instance.ai_gateway.inference_log:read` scope. cost_allocation has one row per case code, consumer group and cost center. Reports on case codes, consumer groups or cost centers return up to 10,000 rows, others up to 100. The rest is summed in one last row.
	GroupBy *string `json:"group_by,omitempty"`
	// Interval - Usage exports only. One row per time bucket of this width, aligned to UTC. Omit for totals over the whole range.
	Interval *string `json:"interval,omitempty"`
	// IncludeContent - JSONL log exports only. Adds the stored request and response bodies to each row, where content logging kept them.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// AiGatewayExportsEndpointListParams contains optional query parameters for List.
type AiGatewayExportsEndpointListParams struct {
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
	// Id - Only exports with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// Create creates an export and starts writing its file. Poll until `completed`, then create a download link. Log exports, case codes and filtering by flagged answers require inference log access. At most 3 exports per instance can be in progress.
func (e *AiGatewayExportsEndpoint) Create(instanceId string, body *AiGatewayExportsEndpointCreateBody) (*exports.AiGatewayExportsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "exports"},
		Body: body,
	}
	var result exports.AiGatewayExportsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns unexpired exports, newest first. Exports filtered by flagged answers are visible only with inference log access.
func (e *AiGatewayExportsEndpoint) List(instanceId string, params *AiGatewayExportsEndpointListParams) (*exports.AiGatewayExportsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "exports"},
		Query: query,
	}
	var result exports.AiGatewayExportsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves an AI gateway export. Exports filtered by flagged answers are visible only with inference log access.
func (e *AiGatewayExportsEndpoint) Get(instanceId string, exportId string) (*exports.AiGatewayExportsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "exports", exportId},
	}
	var result exports.AiGatewayExportsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateDownloadLink creates a new download link for a `completed` export. The link expires after 1 hour. Log exports, case codes and filtering by flagged answers require inference log access.
func (e *AiGatewayExportsEndpoint) CreateDownloadLink(instanceId string, exportId string) (*exports.AiGatewayExportsCreateDownloadLinkOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "exports", exportId, "download-link"},
	}
	var result exports.AiGatewayExportsCreateDownloadLinkOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
