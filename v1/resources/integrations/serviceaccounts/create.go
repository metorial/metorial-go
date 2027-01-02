package serviceaccounts

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsCreateOutput represents the integrations service accounts create output type.
type IntegrationsServiceAccountsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the service account. Consumers can no longer use it.
	Status string `json:"status"`
	// AuthStatus - `needs_reauth` when the shared credentials stopped working. Reauthenticate the service account to fix it.
	AuthStatus string `json:"auth_status"`
	// Name - Display name. Consumers see it as the account’s label.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability string `json:"availability"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another.
	IsDefault bool `json:"is_default"`
	// IntegrationId - Integration the service account connects to.
	IntegrationId string `json:"integration_id"`
	// IntegrationInstanceId - Integration instance holding the shared credentials.
	IntegrationInstanceId string `json:"integration_instance_id"`
	// ProviderAuthConfigId - Auth config the service account signs in with. `null` when it signs in to several providers or to none.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// CreatedByActorId - Actor that created the service account. `null` when unknown.
	CreatedByActorId *string `json:"created_by_actor_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapIntegrationsServiceAccountsCreateOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsCreateOutput.
func MapIntegrationsServiceAccountsCreateOutputFromJSON(data []byte) (*IntegrationsServiceAccountsCreateOutput, error) {
	var v IntegrationsServiceAccountsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsCreateOutputToJSON serializes a IntegrationsServiceAccountsCreateOutput to JSON.
func MapIntegrationsServiceAccountsCreateOutputToJSON(v *IntegrationsServiceAccountsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsCreateBody represents the integrations service accounts create body type.
type IntegrationsServiceAccountsCreateBody struct {
	// IntegrationInstanceId - Active integration instance that holds the shared credentials. It can’t belong to a consumer connection, a magic MCP server or another service account.
	IntegrationInstanceId *string `json:"integration_instance_id,omitempty"`
	// ProviderAuthConfigId - Auth config that holds the shared credentials, for one of the integration’s providers. An integration instance is created for it and archived with the service account. The auth config itself is kept.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// Name - Display name. Consumers see it as the account’s label.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability string `json:"availability"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another. Requires `availability` `everyone`. The previous default service account stops being the default.
	IsDefault *bool `json:"is_default,omitempty"`
}

// MapIntegrationsServiceAccountsCreateBodyFromJSON deserializes JSON data into a IntegrationsServiceAccountsCreateBody.
func MapIntegrationsServiceAccountsCreateBodyFromJSON(data []byte) (*IntegrationsServiceAccountsCreateBody, error) {
	var v IntegrationsServiceAccountsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsCreateBodyToJSON serializes a IntegrationsServiceAccountsCreateBody to JSON.
func MapIntegrationsServiceAccountsCreateBodyToJSON(v *IntegrationsServiceAccountsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
