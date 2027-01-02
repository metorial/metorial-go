package connections

import (
	"encoding/json"
	"time"
)

// ConnectionsGetOutputAccountsProfile - Identity reported by the connected service. `null` for service accounts and when the service reports none.
type ConnectionsGetOutputAccountsProfile struct {
	// Uid - Stable ID of the connected account at the connected service. Reconnecting the same account keeps it.
	Uid *string `json:"uid,omitempty"`
	// Email - Email address of the connected account.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the connected account.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL.
	ImageUrl *string `json:"image_url,omitempty"`
}

// ConnectionsGetOutputAccountsServiceAccount - Service account this account connects through. `null` for `personal` accounts.
type ConnectionsGetOutputAccountsServiceAccount struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectionsGetOutputAccountsIntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
type ConnectionsGetOutputAccountsIntegrationInstance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Purpose - What the integration instance is used for.
	Purpose *string `json:"purpose,omitempty"`
	// Status - Status of the integration instance.
	Status *string `json:"status,omitempty"`
}

// ConnectionsGetOutputAccountsSources represents the connections get output accounts sources type.
type ConnectionsGetOutputAccountsSources struct {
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

// ConnectionsGetOutputAccounts represents the connections get output accounts type.
type ConnectionsGetOutputAccounts struct {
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
	Profile *ConnectionsGetOutputAccountsProfile `json:"profile,omitempty"`
	// IsProfilePending - `true` while the identity of the connected account is still being looked up.
	IsProfilePending bool `json:"is_profile_pending"`
	// IsIdentified - `true` when the service reported who signed in, so `connect` renews this account when that identity signs in again. If `false`, ask the user and pass `add_account` or `reauthenticate`.
	IsIdentified bool `json:"is_identified"`
	// NeedsScopeUpgrade - `true` when a provider update requests more permissions than the account granted. The account keeps working with its current permissions; reauthenticating it grants the new ones.
	NeedsScopeUpgrade bool `json:"needs_scope_upgrade"`
	// ServiceAccount - Service account this account connects through. `null` for `personal` accounts.
	ServiceAccount *ConnectionsGetOutputAccountsServiceAccount `json:"service_account,omitempty"`
	// ProviderId - Integration provider the account authenticates with.
	ProviderId string `json:"provider_id"`
	// LastUsedAt - When a tool of the account last ran. `null` if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// IntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
	IntegrationInstance *ConnectionsGetOutputAccountsIntegrationInstance `json:"integration_instance,omitempty"`
	// Sources - Every set of credentials the account was connected with, newest first. Personal accounts only.
	Sources []ConnectionsGetOutputAccountsSources `json:"sources"`
}

// ConnectionsGetOutputIntegration - Integration the connection connects to. `null` for connections to legacy provider deployments.
type ConnectionsGetOutputIntegration struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectionsGetOutputConsumerOrganizationMember - Organization member associated with this owner.
type ConnectionsGetOutputConsumerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// ConnectionsGetOutputConsumerConsumer - Consumer and profile associated with this owner.
type ConnectionsGetOutputConsumerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// ConnectionsGetOutputConsumer - Consumer who owns the connection, with the portal they connected from.
type ConnectionsGetOutputConsumer struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *ConnectionsGetOutputConsumerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *ConnectionsGetOutputConsumerConsumer `json:"consumer,omitempty"`
}

// ConnectionsGetOutputConsumerProfile - Consumer profile the connection belongs to.
type ConnectionsGetOutputConsumerProfile struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `deleted` once the consumer was removed. Their connections stay listed until archived.
	Status string `json:"status"`
	// DeletedAt - When this was deleted. `null` while active.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// ConnectionsGetOutput represents the connections get output type.
type ConnectionsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once the connection and all of its accounts were removed.
	Status string `json:"status"`
	// IntegrationId - Integration the connection connects to. `null` for connections to legacy provider deployments.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Accounts - Accounts connected to this integration, oldest first. Archived accounts are left out.
	Accounts []ConnectionsGetOutputAccounts `json:"accounts"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	// Integration - Integration the connection connects to. `null` for connections to legacy provider deployments.
	Integration *ConnectionsGetOutputIntegration `json:"integration,omitempty"`
	// Consumer - Consumer who owns the connection, with the portal they connected from.
	Consumer *ConnectionsGetOutputConsumer `json:"consumer,omitempty"`
	// ConsumerProfile - Consumer profile the connection belongs to.
	ConsumerProfile *ConnectionsGetOutputConsumerProfile `json:"consumer_profile,omitempty"`
}

// MapConnectionsGetOutputFromJSON deserializes JSON data into a ConnectionsGetOutput.
func MapConnectionsGetOutputFromJSON(data []byte) (*ConnectionsGetOutput, error) {
	var v ConnectionsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectionsGetOutputToJSON serializes a ConnectionsGetOutput to JSON.
func MapConnectionsGetOutputToJSON(v *ConnectionsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
