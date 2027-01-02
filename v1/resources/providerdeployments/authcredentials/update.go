package authcredentials

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// ProviderDeploymentsAuthCredentialsUpdateOutput represents the provider deployments auth credentials update output type.
type ProviderDeploymentsAuthCredentialsUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - Must be `oauth`.
	Type string `json:"type"`
	// Status - Archived once the credentials are archived. Archived credentials stay listable.
	Status string `json:"status"`
	// IsDefault - Used when a request doesn't name credentials.
	IsDefault bool `json:"is_default"`
	// IsManaged - Whether Metorial or the installation administrator manages these OAuth credentials.
	IsManaged bool `json:"is_managed"`
	// ManagedBy - Who manages these credentials: Metorial, or the administrator of this self-hosted installation. Null for credentials created in the project.
	ManagedBy *string `json:"managed_by,omitempty"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// Scopes - OAuth scopes requested with these credentials. Empty for remote MCP servers when every scope the server lists is requested.
	Scopes *[]string `json:"scopes,omitempty"`
	// ProviderId - Provider these credentials belong to.
	ProviderId string `json:"provider_id"`
	// ProviderAuthMethodId - Authentication method these credentials are linked to. `null` for legacy credentials without a linked method.
	ProviderAuthMethodId *string `json:"provider_auth_method_id,omitempty"`
	// AuthMethodKey - Stable key of the linked authentication method. `null` when no method is linked.
	AuthMethodKey *string `json:"auth_method_key,omitempty"`
	// Config - Non-sensitive OAuth app configuration values stored on these credentials. `null` when none are configured.
	Config *map[string]any `json:"config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapProviderDeploymentsAuthCredentialsUpdateOutputFromJSON deserializes JSON data into a ProviderDeploymentsAuthCredentialsUpdateOutput.
func MapProviderDeploymentsAuthCredentialsUpdateOutputFromJSON(data []byte) (*ProviderDeploymentsAuthCredentialsUpdateOutput, error) {
	var v ProviderDeploymentsAuthCredentialsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsAuthCredentialsUpdateOutputToJSON serializes a ProviderDeploymentsAuthCredentialsUpdateOutput to JSON.
func MapProviderDeploymentsAuthCredentialsUpdateOutputToJSON(v *ProviderDeploymentsAuthCredentialsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderDeploymentsAuthCredentialsUpdateBody represents the provider deployments auth credentials update body type.
type ProviderDeploymentsAuthCredentialsUpdateBody struct {
	// Name - Display name. `null` clears it.
	Name *nullable.Nullable[string] `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the provider auth credentials. Replaces existing metadata. `null` clears it.
	Metadata *nullable.Nullable[map[string]any] `json:"metadata,omitempty"`
	// ClientId - Client ID of your OAuth app. After a change, connected accounts must sign in again once their access token expires.
	ClientId *string `json:"client_id,omitempty"`
	// ClientSecret - Client secret of your OAuth app.
	ClientSecret *string `json:"client_secret,omitempty"`
	// Scopes - OAuth scopes to request. Replaces the current list. For remote MCP servers, an empty list requests every scope the server lists.
	Scopes *[]string `json:"scopes,omitempty"`
	// CredentialsConfig - Non-sensitive OAuth app configuration values. Updating these asynchronously propagates inherited values to downstream provider configs and auth configs.
	CredentialsConfig *map[string]any `json:"credentials_config,omitempty"`
}

// MapProviderDeploymentsAuthCredentialsUpdateBodyFromJSON deserializes JSON data into a ProviderDeploymentsAuthCredentialsUpdateBody.
func MapProviderDeploymentsAuthCredentialsUpdateBodyFromJSON(data []byte) (*ProviderDeploymentsAuthCredentialsUpdateBody, error) {
	var v ProviderDeploymentsAuthCredentialsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsAuthCredentialsUpdateBodyToJSON serializes a ProviderDeploymentsAuthCredentialsUpdateBody to JSON.
func MapProviderDeploymentsAuthCredentialsUpdateBodyToJSON(v *ProviderDeploymentsAuthCredentialsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
