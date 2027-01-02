package connections

import (
	"encoding/json"
	"time"
)

// ConnectionsListOutputItemsAccountsProfile - Identity reported by the connected service. `null` for service accounts and when the service reports none.
type ConnectionsListOutputItemsAccountsProfile struct {
	// Uid - Stable ID of the connected account at the connected service. Reconnecting the same account keeps it.
	Uid *string `json:"uid,omitempty"`
	// Email - Email address of the connected account.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the connected account.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL.
	ImageUrl *string `json:"image_url,omitempty"`
}

// ConnectionsListOutputItemsAccountsServiceAccount - Service account this account connects through. `null` for `personal` accounts.
type ConnectionsListOutputItemsAccountsServiceAccount struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectionsListOutputItemsAccountsIntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
type ConnectionsListOutputItemsAccountsIntegrationInstance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Purpose - What the integration instance is used for.
	Purpose *string `json:"purpose,omitempty"`
	// Status - Status of the integration instance.
	Status *string `json:"status,omitempty"`
}

// ConnectionsListOutputItemsAccountsSources represents the connections list output items accounts sources type.
type ConnectionsListOutputItemsAccountsSources struct {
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

// ConnectionsListOutputItemsAccounts represents the connections list output items accounts type.
type ConnectionsListOutputItemsAccounts struct {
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
	Profile *ConnectionsListOutputItemsAccountsProfile `json:"profile,omitempty"`
	// IsProfilePending - `true` while the identity of the connected account is still being looked up.
	IsProfilePending bool `json:"is_profile_pending"`
	// IsIdentified - `true` when the service reported who signed in, so `connect` renews this account when that identity signs in again. If `false`, ask the user and pass `add_account` or `reauthenticate`.
	IsIdentified bool `json:"is_identified"`
	// NeedsScopeUpgrade - `true` when a provider update requests more permissions than the account granted. The account keeps working with its current permissions; reauthenticating it grants the new ones.
	NeedsScopeUpgrade bool `json:"needs_scope_upgrade"`
	// ServiceAccount - Service account this account connects through. `null` for `personal` accounts.
	ServiceAccount *ConnectionsListOutputItemsAccountsServiceAccount `json:"service_account,omitempty"`
	// ProviderId - Integration provider the account authenticates with.
	ProviderId string `json:"provider_id"`
	// LastUsedAt - When a tool of the account last ran. `null` if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// IntegrationInstance - Integration instance whose credentials the account currently uses. `null` once the account is archived.
	IntegrationInstance *ConnectionsListOutputItemsAccountsIntegrationInstance `json:"integration_instance,omitempty"`
	// Sources - Every set of credentials the account was connected with, newest first. Personal accounts only.
	Sources []ConnectionsListOutputItemsAccountsSources `json:"sources"`
}

// ConnectionsListOutputItemsIntegration - Integration the connection connects to. `null` for connections to legacy provider deployments.
type ConnectionsListOutputItemsIntegration struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectionsListOutputItemsConsumerOrganizationMember - Organization member associated with this owner.
type ConnectionsListOutputItemsConsumerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// ConnectionsListOutputItemsConsumerConsumer - Consumer and profile associated with this owner.
type ConnectionsListOutputItemsConsumerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// ConnectionsListOutputItemsConsumer - Consumer who owns the connection, with the portal they connected from.
type ConnectionsListOutputItemsConsumer struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *ConnectionsListOutputItemsConsumerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *ConnectionsListOutputItemsConsumerConsumer `json:"consumer,omitempty"`
}

// ConnectionsListOutputItemsConsumerProfile - Consumer profile the connection belongs to.
type ConnectionsListOutputItemsConsumerProfile struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `deleted` once the consumer was removed. Their connections stay listed until archived.
	Status string `json:"status"`
	// DeletedAt - When this was deleted. `null` while active.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// ConnectionsListOutputItems represents the connections list output items type.
type ConnectionsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once the connection and all of its accounts were removed.
	Status string `json:"status"`
	// IntegrationId - Integration the connection connects to. `null` for connections to legacy provider deployments.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Accounts - Accounts connected to this integration, oldest first. Archived accounts are left out.
	Accounts []ConnectionsListOutputItemsAccounts `json:"accounts"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	// Integration - Integration the connection connects to. `null` for connections to legacy provider deployments.
	Integration *ConnectionsListOutputItemsIntegration `json:"integration,omitempty"`
	// Consumer - Consumer who owns the connection, with the portal they connected from.
	Consumer *ConnectionsListOutputItemsConsumer `json:"consumer,omitempty"`
	// ConsumerProfile - Consumer profile the connection belongs to.
	ConsumerProfile *ConnectionsListOutputItemsConsumerProfile `json:"consumer_profile,omitempty"`
}

// ConnectionsListOutputPagination represents the connections list output pagination type.
type ConnectionsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectionsListOutput represents the connections list output type.
type ConnectionsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                          `json:"object"`
	Items      []ConnectionsListOutputItems    `json:"items"`
	Pagination ConnectionsListOutputPagination `json:"pagination"`
}

// MapConnectionsListOutputFromJSON deserializes JSON data into a ConnectionsListOutput.
func MapConnectionsListOutputFromJSON(data []byte) (*ConnectionsListOutput, error) {
	var v ConnectionsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectionsListOutputToJSON serializes a ConnectionsListOutput to JSON.
func MapConnectionsListOutputToJSON(v *ConnectionsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectionsListQuery represents the connections list query type.
type ConnectionsListQuery struct {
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
	// Status - Only return connections with one of these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
	// IntegrationId - Only return connections to one of these integrations.
	IntegrationId *any `json:"integration_id,omitempty"`
	// PortalId - Only return connections made in one of these portals.
	PortalId *any `json:"portal_id,omitempty"`
	// ConsumerId - Only return connections of one of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// ConsumerProfileId - Only return connections of one of these consumer profiles.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerGroupId - Only return connections of consumers in one of these consumer groups.
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// AccountType - Only return connections with at least one account of one of these types.
	AccountType *any `json:"account_type,omitempty"`
	// NeedsReauth - `true` returns only connections with an account whose credentials stopped working. `false` returns only connections without one.
	NeedsReauth *bool `json:"needs_reauth,omitempty"`
	// Search - Search by consumer name or email, account label, or connected profile email or name.
	Search *string `json:"search,omitempty"`
}

// MapConnectionsListQueryFromJSON deserializes JSON data into a ConnectionsListQuery.
func MapConnectionsListQueryFromJSON(data []byte) (*ConnectionsListQuery, error) {
	var v ConnectionsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectionsListQueryToJSON serializes a ConnectionsListQuery to JSON.
func MapConnectionsListQueryToJSON(v *ConnectionsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
