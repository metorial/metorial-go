package providerhealthchecks

import (
	"encoding/json"
	"time"
)

// ProviderHealthChecksCreateOutputError - Why the check failed. `null` when no error occurred.
type ProviderHealthChecksCreateOutputError struct {
	// Code - Machine-readable error code.
	Code string `json:"code"`
	// Message - Error message, as reported by the provider where available.
	Message string `json:"message"`
	// Hint - Suggested fix for the error. `null` when there is none.
	Hint *string `json:"hint,omitempty"`
}

// ProviderHealthChecksCreateOutput represents the provider health checks create output type.
type ProviderHealthChecksCreateOutput struct {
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
	Error *ProviderHealthChecksCreateOutputError `json:"error,omitempty"`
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

// MapProviderHealthChecksCreateOutputFromJSON deserializes JSON data into a ProviderHealthChecksCreateOutput.
func MapProviderHealthChecksCreateOutputFromJSON(data []byte) (*ProviderHealthChecksCreateOutput, error) {
	var v ProviderHealthChecksCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderHealthChecksCreateOutputToJSON serializes a ProviderHealthChecksCreateOutput to JSON.
func MapProviderHealthChecksCreateOutputToJSON(v *ProviderHealthChecksCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderHealthChecksCreateBody represents the provider health checks create body type.
type ProviderHealthChecksCreateBody struct {
	// ProviderDeploymentId - Provider deployment to check.
	ProviderDeploymentId string `json:"provider_deployment_id"`
	// ProviderConfigId - Config to check with. Defaults to the provider deployment's default config.
	ProviderConfigId *string `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Auth config whose credentials to check. Defaults to the provider deployment's default auth config.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
}

// MapProviderHealthChecksCreateBodyFromJSON deserializes JSON data into a ProviderHealthChecksCreateBody.
func MapProviderHealthChecksCreateBodyFromJSON(data []byte) (*ProviderHealthChecksCreateBody, error) {
	var v ProviderHealthChecksCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderHealthChecksCreateBodyToJSON serializes a ProviderHealthChecksCreateBody to JSON.
func MapProviderHealthChecksCreateBodyToJSON(v *ProviderHealthChecksCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
