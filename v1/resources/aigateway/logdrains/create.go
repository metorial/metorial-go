package logdrains

import (
	"encoding/json"
	"time"
)

// AiGatewayLogDrainsCreateOutputFilterGuardrail - Only requests where a guardrail took action
type AiGatewayLogDrainsCreateOutputFilterGuardrail struct {
	// Check - The guardrail check that ran
	Check *string `json:"check,omitempty"`
	// Action - What the guardrail did
	Action *string `json:"action,omitempty"`
}

// AiGatewayLogDrainsCreateOutputFilter - Which requests the drain receives. Null fields do not narrow the selection; every request is sent when all are null.
type AiGatewayLogDrainsCreateOutputFilter struct {
	// TokenIds - Only requests made with these AI gateway tokens
	TokenIds *[]string `json:"token_ids,omitempty"`
	// ConsumerIds - Only requests made with tokens of these consumers
	ConsumerIds *[]string `json:"consumer_ids,omitempty"`
	// Models - Only requests for these models, by slug
	Models *[]string `json:"models,omitempty"`
	// VirtualModelIds - Only requests routed by these virtual models
	VirtualModelIds *[]string `json:"virtual_model_ids,omitempty"`
	// RuleIds - Only requests routed by these virtual model rules
	RuleIds *[]string `json:"rule_ids,omitempty"`
	// Providers - Only requests served by these providers, by slug
	Providers *[]string `json:"providers,omitempty"`
	// ProviderConnectionIds - Only requests served through these provider connections
	ProviderConnectionIds *[]string `json:"provider_connection_ids,omitempty"`
	// ConnectionOwner - Only requests served through your own provider connections (customer) or through Metorial (platform)
	ConnectionOwner *string `json:"connection_owner,omitempty"`
	// Statuses - Only requests that ended with these statuses
	Statuses *[]string `json:"statuses,omitempty"`
	// Sources - Only requests from these sources
	Sources *[]string `json:"sources,omitempty"`
	// CacheHit - Only requests that were, or were not, served from the cache
	CacheHit *bool `json:"cache_hit,omitempty"`
	// Guardrail - Only requests where a guardrail took action
	Guardrail *AiGatewayLogDrainsCreateOutputFilterGuardrail `json:"guardrail,omitempty"`
}

// AiGatewayLogDrainsCreateOutput represents the ai gateway log drains create output type.
type AiGatewayLogDrainsCreateOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The log drain's unique identifier
	Id string `json:"id"`
	// Name - The log drain's name
	Name string `json:"name"`
	// Provider - Where the drain sends inference logs
	Provider string `json:"provider"`
	// Config - Provider-specific settings that are not secret. webhook: url. otlp: endpoint, protocol and headerNames, the names of the headers sent with every request. datadog: site, service and tags. splunk: url, index and source. s3: bucket, region, prefix and endpoint.
	Config map[string]any `json:"config"`
	// SecretHint - The last characters of the secret, or the role for S3 drains that assume one, to recognize it by. The secret itself is never returned.
	SecretHint *string `json:"secret_hint,omitempty"`
	// SigningSecret - The secret webhook drains sign their requests with. Only returned when the drain is created and when the secret is rotated.
	SigningSecret *string `json:"signing_secret,omitempty"`
	// Filter - Which requests the drain receives. Null fields do not narrow the selection; every request is sent when all are null.
	Filter AiGatewayLogDrainsCreateOutputFilter `json:"filter"`
	// IncludeContent - Whether the drain receives prompts and completions. Without it, logs only carry metadata, usage and cost.
	IncludeContent bool `json:"include_content"`
	// Status - Whether logs are delivered. active: logs are delivered. paused_by_user: you paused the drain. paused_by_error: delivery kept failing, see status_message; resume the drain once the destination works again.
	Status string `json:"status"`
	// StatusMessage - Why delivery was paused, e.g. the error the destination returned
	StatusMessage *string `json:"status_message,omitempty"`
	// LastDeliveredAt - When logs were last delivered to the destination
	LastDeliveredAt *time.Time `json:"last_delivered_at,omitempty"`
	// LagSeconds - How far delivery is behind, in seconds. Null until the drain has delivered logs.
	LagSeconds *float64  `json:"lag_seconds,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// MapAiGatewayLogDrainsCreateOutputFromJSON deserializes JSON data into a AiGatewayLogDrainsCreateOutput.
func MapAiGatewayLogDrainsCreateOutputFromJSON(data []byte) (*AiGatewayLogDrainsCreateOutput, error) {
	var v AiGatewayLogDrainsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLogDrainsCreateOutputToJSON serializes a AiGatewayLogDrainsCreateOutput to JSON.
func MapAiGatewayLogDrainsCreateOutputToJSON(v *AiGatewayLogDrainsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLogDrainsCreateBodyFilterGuardrail - Only requests where a guardrail took action
type AiGatewayLogDrainsCreateBodyFilterGuardrail struct {
	// Check - The guardrail check that ran
	Check *string `json:"check,omitempty"`
	// Action - What the guardrail did
	Action *string `json:"action,omitempty"`
}

// AiGatewayLogDrainsCreateBodyFilter - Which requests the drain receives. Omitted fields do not narrow the selection. Replaces the existing filter when updated.
type AiGatewayLogDrainsCreateBodyFilter struct {
	// TokenIds - Only requests made with these AI gateway tokens
	TokenIds *[]string `json:"token_ids,omitempty"`
	// ConsumerIds - Only requests made with tokens of these consumers
	ConsumerIds *[]string `json:"consumer_ids,omitempty"`
	// Models - Only requests for these models, by slug
	Models *[]string `json:"models,omitempty"`
	// VirtualModelIds - Only requests routed by these virtual models
	VirtualModelIds *[]string `json:"virtual_model_ids,omitempty"`
	// RuleIds - Only requests routed by these virtual model rules
	RuleIds *[]string `json:"rule_ids,omitempty"`
	// Providers - Only requests served by these providers, by slug
	Providers *[]string `json:"providers,omitempty"`
	// ProviderConnectionIds - Only requests served through these provider connections
	ProviderConnectionIds *[]string `json:"provider_connection_ids,omitempty"`
	// ConnectionOwner - Only requests served through your own provider connections (customer) or through Metorial (platform)
	ConnectionOwner *string `json:"connection_owner,omitempty"`
	// Statuses - Only requests that ended with these statuses
	Statuses *[]string `json:"statuses,omitempty"`
	// Sources - Only requests from these sources
	Sources *[]string `json:"sources,omitempty"`
	// CacheHit - Only requests that were, or were not, served from the cache
	CacheHit *bool `json:"cache_hit,omitempty"`
	// Guardrail - Only requests where a guardrail took action
	Guardrail *AiGatewayLogDrainsCreateBodyFilterGuardrail `json:"guardrail,omitempty"`
}

// AiGatewayLogDrainsCreateBody represents the ai gateway log drains create body type.
type AiGatewayLogDrainsCreateBody struct {
	// Name - A name for the drain
	Name string `json:"name"`
	// Provider - Where the drain sends inference logs
	Provider string `json:"provider"`
	// Config - Provider-specific settings that are not secret. webhook: { "url" }. otlp: { "endpoint", "protocol": "http/protobuf" | "http/json" }. datadog: { "site", "service"?, "tags"? }. splunk: { "url", "index"?, "source"? } with the HEC endpoint as url. s3: { "bucket", "region", "prefix"?, "endpoint"? }, with endpoint for S3-compatible stores such as R2. URLs must be publicly reachable.
	Config map[string]any `json:"config"`
	// Secret - Credentials for the destination, never returned. otlp: { "headers": { "<name>": "<value>" } }. datadog: { "apiKey" }. splunk: { "token" }. s3: { "accessKeyId", "secretAccessKey" } or { "roleArn", "externalId"? }. Webhook drains generate their own signing secret and take none.
	Secret *map[string]any `json:"secret,omitempty"`
	// Filter - Which requests the drain receives. Omitted fields do not narrow the selection. Replaces the existing filter when updated.
	Filter *AiGatewayLogDrainsCreateBodyFilter `json:"filter,omitempty"`
	// IncludeContent - Whether the drain receives prompts and completions, where content logging kept them. Turning it on requires access to inference logs.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// MapAiGatewayLogDrainsCreateBodyFromJSON deserializes JSON data into a AiGatewayLogDrainsCreateBody.
func MapAiGatewayLogDrainsCreateBodyFromJSON(data []byte) (*AiGatewayLogDrainsCreateBody, error) {
	var v AiGatewayLogDrainsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLogDrainsCreateBodyToJSON serializes a AiGatewayLogDrainsCreateBody to JSON.
func MapAiGatewayLogDrainsCreateBodyToJSON(v *AiGatewayLogDrainsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
