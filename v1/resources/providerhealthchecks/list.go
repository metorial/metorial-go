package providerhealthchecks

import (
	"encoding/json"
	"time"
)

// ProviderHealthChecksListOutputItemsError - Why the check failed. `null` when no error occurred.
type ProviderHealthChecksListOutputItemsError struct {
	// Code - Machine-readable error code.
	Code string `json:"code"`
	// Message - Error message, as reported by the provider where available.
	Message string `json:"message"`
	// Hint - Suggested fix for the error. `null` when there is none.
	Hint *string `json:"hint,omitempty"`
}

// ProviderHealthChecksListOutputItems represents the provider health checks list output items type.
type ProviderHealthChecksListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - `connection` checks connect to the provider with the deployment and its connected account. `provider` checks only verify that the provider can be reached.
	Type string `json:"type"`
	// Trigger - `tool` when an MCP client ran the check through the integration check tool, `api` when it was run through the API or dashboard, `scheduled` when Metorial ran it automatically.
	Trigger string `json:"trigger"`
	// Status - `degraded` when the provider responds but with problems, for example a server without tools. `unsupported` when the provider cannot be checked.
	Status string `json:"status"`
	// Method - How the provider was checked. `null` for providers built into Metorial, which need no check, and when the check failed before contacting the provider.
	Method *string `json:"method,omitempty"`
	// Verified - `credentials` when the provider accepted the connected account, `reachability` when only the provider responded, `runtime` when only the integration itself started. `null` when nothing was verified.
	Verified *string `json:"verified,omitempty"`
	// Message - Human-readable summary of the result.
	Message *string `json:"message,omitempty"`
	// Error - Why the check failed. `null` when no error occurred.
	Error *ProviderHealthChecksListOutputItemsError `json:"error,omitempty"`
	// ToolCount - Number of tools the server listed. Only set for MCP server checks.
	ToolCount *float64 `json:"tool_count,omitempty"`
	// DurationMs - How long the check took, in milliseconds.
	DurationMs float64 `json:"duration_ms"`
	// ProviderId - Provider that was checked.
	ProviderId string `json:"provider_id"`
	// ProviderDeploymentId - Provider deployment that was checked.
	ProviderDeploymentId string `json:"provider_deployment_id"`
	// ProviderConfigId - Config the check connected with. `null` for `provider` checks, which use no config.
	ProviderConfigId *string `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Auth config whose credentials were used. `null` when the check used no credentials.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ProviderHealthChecksListOutputPagination represents the provider health checks list output pagination type.
type ProviderHealthChecksListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ProviderHealthChecksListOutput represents the provider health checks list output type.
type ProviderHealthChecksListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                   `json:"object"`
	Items      []ProviderHealthChecksListOutputItems    `json:"items"`
	Pagination ProviderHealthChecksListOutputPagination `json:"pagination"`
}

// MapProviderHealthChecksListOutputFromJSON deserializes JSON data into a ProviderHealthChecksListOutput.
func MapProviderHealthChecksListOutputFromJSON(data []byte) (*ProviderHealthChecksListOutput, error) {
	var v ProviderHealthChecksListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderHealthChecksListOutputToJSON serializes a ProviderHealthChecksListOutput to JSON.
func MapProviderHealthChecksListOutputToJSON(v *ProviderHealthChecksListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderHealthChecksListQuery represents the provider health checks list query type.
type ProviderHealthChecksListQuery struct {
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
	// ProviderDeploymentId - Only return health checks of these provider deployments.
	ProviderDeploymentId *any `json:"provider_deployment_id,omitempty"`
	// Type - Only return health checks of these types.
	Type *any `json:"type,omitempty"`
	// Status - Only return health checks with one of these statuses.
	Status *any `json:"status,omitempty"`
}

// MapProviderHealthChecksListQueryFromJSON deserializes JSON data into a ProviderHealthChecksListQuery.
func MapProviderHealthChecksListQueryFromJSON(data []byte) (*ProviderHealthChecksListQuery, error) {
	var v ProviderHealthChecksListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderHealthChecksListQueryToJSON serializes a ProviderHealthChecksListQuery to JSON.
func MapProviderHealthChecksListQueryToJSON(v *ProviderHealthChecksListQuery) ([]byte, error) {
	return json.Marshal(v)
}
