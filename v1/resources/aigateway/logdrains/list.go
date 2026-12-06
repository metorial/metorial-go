package logdrains

import (
	"encoding/json"
	"time"
)

// AiGatewayLogDrainsListOutputItemsFilterGuardrail - Only requests where a guardrail took action
type AiGatewayLogDrainsListOutputItemsFilterGuardrail struct {
	// Check - The guardrail check that ran
	Check *string `json:"check,omitempty"`
	// Action - What the guardrail did
	Action *string `json:"action,omitempty"`
}

// AiGatewayLogDrainsListOutputItemsFilter - Which requests the drain receives. Null fields do not narrow the selection; every request is sent when all are null.
type AiGatewayLogDrainsListOutputItemsFilter struct {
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
	Guardrail *AiGatewayLogDrainsListOutputItemsFilterGuardrail `json:"guardrail,omitempty"`
}

// AiGatewayLogDrainsListOutputItems represents the ai gateway log drains list output items type.
type AiGatewayLogDrainsListOutputItems struct {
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
	Filter AiGatewayLogDrainsListOutputItemsFilter `json:"filter"`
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

// AiGatewayLogDrainsListOutputPagination represents the ai gateway log drains list output pagination type.
type AiGatewayLogDrainsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayLogDrainsListOutput represents the ai gateway log drains list output type.
type AiGatewayLogDrainsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                 `json:"object"`
	Items      []AiGatewayLogDrainsListOutputItems    `json:"items"`
	Pagination AiGatewayLogDrainsListOutputPagination `json:"pagination"`
}

// MapAiGatewayLogDrainsListOutputFromJSON deserializes JSON data into a AiGatewayLogDrainsListOutput.
func MapAiGatewayLogDrainsListOutputFromJSON(data []byte) (*AiGatewayLogDrainsListOutput, error) {
	var v AiGatewayLogDrainsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLogDrainsListOutputToJSON serializes a AiGatewayLogDrainsListOutput to JSON.
func MapAiGatewayLogDrainsListOutputToJSON(v *AiGatewayLogDrainsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayLogDrainsListQuery represents the ai gateway log drains list query type.
type AiGatewayLogDrainsListQuery struct {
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

// MapAiGatewayLogDrainsListQueryFromJSON deserializes JSON data into a AiGatewayLogDrainsListQuery.
func MapAiGatewayLogDrainsListQueryFromJSON(data []byte) (*AiGatewayLogDrainsListQuery, error) {
	var v AiGatewayLogDrainsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayLogDrainsListQueryToJSON serializes a AiGatewayLogDrainsListQuery to JSON.
func MapAiGatewayLogDrainsListQueryToJSON(v *AiGatewayLogDrainsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
