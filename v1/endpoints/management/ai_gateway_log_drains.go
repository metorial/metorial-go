package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/logdrains"
)

// AiGatewayLogDrainsEndpoint provides access to destinations the AI gateway streams inference logs to as requests complete: an HTTPS webhook, an OpenTelemetry collector, Datadog, Splunk or an S3 bucket. A drain receives requests made after it was created; use exports for earlier logs. An instance can have up to 5 drains.
type AiGatewayLogDrainsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayLogDrainsEndpoint creates a new AiGatewayLogDrainsEndpoint.
func NewAiGatewayLogDrainsEndpoint(client *endpoint.Client) *AiGatewayLogDrainsEndpoint {
	return &AiGatewayLogDrainsEndpoint{client: client}
}

// AiGatewayLogDrainsEndpointListParams contains optional query parameters for List.
type AiGatewayLogDrainsEndpointListParams struct {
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
	// Id - Only drains with one of these IDs.
	Id *any `json:"id,omitempty"`
	// Provider - Only drains to one of these providers
	Provider *any `json:"provider,omitempty"`
	// Status - Only drains with one of these statuses
	Status *any `json:"status,omitempty"`
}

// AiGatewayLogDrainsEndpointCreateBody contains the request body for Create.
type AiGatewayLogDrainsEndpointCreateBody struct {
	// Name - A name for the drain
	Name string `json:"name"`
	// Provider - Where the drain sends inference logs
	Provider string `json:"provider"`
	// Config - Provider-specific settings that are not secret. webhook: { "url" }. otlp: { "endpoint", "protocol": "http/protobuf" | "http/json" }. datadog: { "site", "service"?, "tags"? }. splunk: { "url", "index"?, "source"? } with the HEC endpoint as url. s3: { "bucket", "region", "prefix"?, "endpoint"? }, with endpoint for S3-compatible stores such as R2. URLs must be publicly reachable.
	Config map[string]any `json:"config"`
	// Secret - Credentials for the destination, never returned. otlp: { "headers": { "<name>": "<value>" } }. datadog: { "apiKey" }. splunk: { "token" }. s3: { "accessKeyId", "secretAccessKey" } or { "roleArn", "externalId"? }. Webhook drains generate their own signing secret and take none.
	Secret *map[string]any `json:"secret,omitempty"`
	// Filter - Which requests the drain receives. Omitted fields do not narrow the selection. Replaces the existing filter when updated.
	Filter *map[string]any `json:"filter,omitempty"`
	// IncludeContent - Whether the drain receives prompts and completions, where content logging kept them. Turning it on requires access to inference logs.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// AiGatewayLogDrainsEndpointUpdateBody contains the request body for Update.
type AiGatewayLogDrainsEndpointUpdateBody struct {
	// Name - A name for the drain
	Name *string `json:"name,omitempty"`
	// Config - Provider-specific settings that are not secret. webhook: { "url" }. otlp: { "endpoint", "protocol": "http/protobuf" | "http/json" }. datadog: { "site", "service"?, "tags"? }. splunk: { "url", "index"?, "source"? } with the HEC endpoint as url. s3: { "bucket", "region", "prefix"?, "endpoint"? }, with endpoint for S3-compatible stores such as R2. URLs must be publicly reachable.
	Config *map[string]any `json:"config,omitempty"`
	// Secret - A new secret that replaces the stored one, never returned. Not for webhook drains; rotate their signing secret instead.
	Secret *map[string]any `json:"secret,omitempty"`
	// Filter - Which requests the drain receives. Omitted fields do not narrow the selection. Replaces the existing filter when updated.
	Filter *map[string]any `json:"filter,omitempty"`
	// IncludeContent - Whether the drain receives prompts and completions, where content logging kept them. Turning it on requires access to inference logs.
	IncludeContent *bool `json:"include_content,omitempty"`
	// Status - paused stops delivery until the drain is set back to active
	Status *string `json:"status,omitempty"`
}

// List returns a paginated list of log drains. Deleted drains are not included.
func (e *AiGatewayLogDrainsEndpoint) List(instanceId string, params *AiGatewayLogDrainsEndpointListParams) (*logdrains.AiGatewayLogDrainsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "log-drains"},
		Query: query,
	}
	var result logdrains.AiGatewayLogDrainsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a log drain by ID. Its secret is never returned.
func (e *AiGatewayLogDrainsEndpoint) Get(instanceId string, logDrainId string) (*logdrains.AiGatewayLogDrainsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "log-drains", logDrainId},
	}
	var result logdrains.AiGatewayLogDrainsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a log drain. Webhook drains generate a signing secret, which is only returned in this response.
func (e *AiGatewayLogDrainsEndpoint) Create(instanceId string, body *AiGatewayLogDrainsEndpointCreateBody) (*logdrains.AiGatewayLogDrainsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "log-drains"},
		Body: body,
	}
	var result logdrains.AiGatewayLogDrainsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a log drain, pauses it or resumes it. Resuming also restarts a drain that was paused because delivery kept failing.
func (e *AiGatewayLogDrainsEndpoint) Update(instanceId string, logDrainId string, body *AiGatewayLogDrainsEndpointUpdateBody) (*logdrains.AiGatewayLogDrainsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "log-drains", logDrainId},
		Body: body,
	}
	var result logdrains.AiGatewayLogDrainsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RotateSecret replaces the signing secret of a webhook drain. The new secret is only returned in this response, and the old one stops working immediately.
func (e *AiGatewayLogDrainsEndpoint) RotateSecret(instanceId string, logDrainId string) (*logdrains.AiGatewayLogDrainsRotateSecretOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "log-drains", logDrainId, "rotate-secret"},
	}
	var result logdrains.AiGatewayLogDrainsRotateSecretOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a log drain. Delivery stops and its secret is discarded.
func (e *AiGatewayLogDrainsEndpoint) Delete(instanceId string, logDrainId string) (*logdrains.AiGatewayLogDrainsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "log-drains", logDrainId},
	}
	var result logdrains.AiGatewayLogDrainsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
