package serviceaccounts

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// IntegrationsServiceAccountsUpdateOutput represents the integrations service accounts update output type.
type IntegrationsServiceAccountsUpdateOutput struct {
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

// MapIntegrationsServiceAccountsUpdateOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsUpdateOutput.
func MapIntegrationsServiceAccountsUpdateOutputFromJSON(data []byte) (*IntegrationsServiceAccountsUpdateOutput, error) {
	var v IntegrationsServiceAccountsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsUpdateOutputToJSON serializes a IntegrationsServiceAccountsUpdateOutput to JSON.
func MapIntegrationsServiceAccountsUpdateOutputToJSON(v *IntegrationsServiceAccountsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsUpdateBody represents the integrations service accounts update body type.
type IntegrationsServiceAccountsUpdateBody struct {
	// Name - Display name. Consumers see it as the account’s label.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability *string `json:"availability,omitempty"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another. Requires `availability` `everyone`. The previous default service account stops being the default.
	IsDefault *bool `json:"is_default,omitempty"`
}

// MapIntegrationsServiceAccountsUpdateBodyFromJSON deserializes JSON data into a IntegrationsServiceAccountsUpdateBody.
func MapIntegrationsServiceAccountsUpdateBodyFromJSON(data []byte) (*IntegrationsServiceAccountsUpdateBody, error) {
	var v IntegrationsServiceAccountsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsUpdateBodyToJSON serializes a IntegrationsServiceAccountsUpdateBody to JSON.
func MapIntegrationsServiceAccountsUpdateBodyToJSON(v *IntegrationsServiceAccountsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
