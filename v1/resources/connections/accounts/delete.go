package accounts

import (
	"encoding/json"
	"time"
)

// ConnectionsAccountsDeleteOutputProfile - Identity reported by the connected service. `null` for service accounts and when the service reports none.
type ConnectionsAccountsDeleteOutputProfile struct {
	// Uid - Stable ID of the connected account at the connected service. Reconnecting the same account keeps it.
	Uid *string `json:"uid,omitempty"`
	// Email - Email address of the connected account.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the connected account.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL.
	ImageUrl *string `json:"image_url,omitempty"`
}

// ConnectionsAccountsDeleteOutputServiceAccount - Service account this account connects through. `null` for `personal` accounts.
type ConnectionsAccountsDeleteOutputServiceAccount struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectionsAccountsDeleteOutputIntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
type ConnectionsAccountsDeleteOutputIntegrationInstance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Purpose - What the integration instance is used for.
	Purpose *string `json:"purpose,omitempty"`
	// Status - Status of the integration instance.
	Status *string `json:"status,omitempty"`
}

// ConnectionsAccountsDeleteOutputSources represents the connections accounts delete output sources type.
type ConnectionsAccountsDeleteOutputSources struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `current` for the credentials in use. `superseded` once the account was reconnected with newer credentials. `archived` once the account was archived.
	Status string `json:"status"`
	// IntegrationInstanceId - Integration instance that holds these credentials.
	IntegrationInstanceId string `json:"integration_instance_id"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// SupersededAt - When newer credentials replaced these. `null` while current.
	SupersededAt *time.Time `json:"superseded_at,omitempty"`
}

// ConnectionsAccountsDeleteOutput represents the connections accounts delete output type.
type ConnectionsAccountsDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - `personal` accounts were connected by the consumer. `service_account` accounts are shared credentials an admin set up for the connector.
	Type string `json:"type"`
	// Status - `needs_reauth` when the credentials stopped working or a provider update changed how the integration signs in. Tools of the account fail until the consumer reconnects it. An admin has to reconnect a `service_account` account.
	Status string `json:"status"`
	// Label - Name to show for the account: `custom_label`, else the profile email or name, else the service account name. `null` when none of these is known.
	Label *string `json:"label,omitempty"`
	// CustomLabel - Name the consumer gave the account. `null` until one is set.
	CustomLabel *string `json:"custom_label,omitempty"`
	// Profile - Identity reported by the connected service. `null` for service accounts and when the service reports none.
	Profile *ConnectionsAccountsDeleteOutputProfile `json:"profile,omitempty"`
	// IsProfilePending - `true` while the identity of the connected account is still being looked up.
	IsProfilePending bool `json:"is_profile_pending"`
	// IsIdentified - `true` when the service reported who signed in, so `connect` renews this account when that identity signs in again. If `false`, ask the user and pass `add_account` or `reauthenticate`.
	IsIdentified bool `json:"is_identified"`
	// NeedsScopeUpgrade - `true` when a provider update requests more permissions than the account granted. The account keeps working with its current permissions; reauthenticating it grants the new ones.
	NeedsScopeUpgrade bool `json:"needs_scope_upgrade"`
	// ServiceAccount - Service account this account connects through. `null` for `personal` accounts.
	ServiceAccount *ConnectionsAccountsDeleteOutputServiceAccount `json:"service_account,omitempty"`
	// ProviderId - Integration provider the account authenticates with.
	ProviderId string `json:"provider_id"`
	// LastUsedAt - When a tool of the account last ran. `null` if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// IntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
	IntegrationInstance *ConnectionsAccountsDeleteOutputIntegrationInstance `json:"integration_instance,omitempty"`
	// Sources - Every set of credentials the account was connected with, newest first. Personal accounts only.
	Sources []ConnectionsAccountsDeleteOutputSources `json:"sources"`
}

// MapConnectionsAccountsDeleteOutputFromJSON deserializes JSON data into a ConnectionsAccountsDeleteOutput.
func MapConnectionsAccountsDeleteOutputFromJSON(data []byte) (*ConnectionsAccountsDeleteOutput, error) {
	var v ConnectionsAccountsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectionsAccountsDeleteOutputToJSON serializes a ConnectionsAccountsDeleteOutput to JSON.
func MapConnectionsAccountsDeleteOutputToJSON(v *ConnectionsAccountsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
