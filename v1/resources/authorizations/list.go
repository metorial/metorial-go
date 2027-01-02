package authorizations

import (
	"encoding/json"
	"time"
)

// AuthorizationsListOutputItemsApp - App that was granted access. `null` unless `kind` is `oauth`.
type AuthorizationsListOutputItemsApp struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// LogoUrl - Logo the app registered.
	LogoUrl *string `json:"logo_url,omitempty"`
	// ClientUri - Homepage the app registered.
	ClientUri *string `json:"client_uri,omitempty"`
}

// AuthorizationsListOutputItemsDevice - Device the access is used from. `null` when the device isn’t known.
type AuthorizationsListOutputItemsDevice struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Os - Operating system the device reported.
	Os string `json:"os"`
}

// AuthorizationsListOutputItemsToken - Token the access uses. Only set when `kind` is `portal_token` or `device_install`; revoking the authorization deletes it.
type AuthorizationsListOutputItemsToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
}

// AuthorizationsListOutputItemsServer - Magic MCP server the app can reach. `null` when the app’s access is described by `access`.
type AuthorizationsListOutputItemsServer struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
}

// AuthorizationsListOutputItemsAccessAccountsAccountProfile - Identity reported by the connected service. `null` when the service reports none.
type AuthorizationsListOutputItemsAccessAccountsAccountProfile struct {
	// Email - Email address of the connected account.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the connected account.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL.
	ImageUrl *string `json:"image_url,omitempty"`
}

// AuthorizationsListOutputItemsAccessAccountsAccountServiceAccount - Service account this account connects through. `null` for `personal` accounts.
type AuthorizationsListOutputItemsAccessAccountsAccountServiceAccount struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AuthorizationsListOutputItemsAccessAccountsAccount - The account and the identity it signed in as.
type AuthorizationsListOutputItemsAccessAccountsAccount struct {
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
	// Profile - Identity reported by the connected service. `null` when the service reports none.
	Profile *AuthorizationsListOutputItemsAccessAccountsAccountProfile `json:"profile,omitempty"`
	// IsProfilePending - `true` while the identity of the connected account is still being looked up.
	IsProfilePending bool `json:"is_profile_pending"`
	// IsIdentified - `true` when the service reported who signed in, so `connect` renews this account when that identity signs in again. If `false`, ask the user and pass `add_account` or `reauthenticate`.
	IsIdentified bool `json:"is_identified"`
	// NeedsScopeUpgrade - `true` when a provider update requests more permissions than the account granted. The account keeps working with its current permissions; reauthenticating it grants the new ones.
	NeedsScopeUpgrade bool `json:"needs_scope_upgrade"`
	// ServiceAccount - Service account this account connects through. `null` for `personal` accounts.
	ServiceAccount *AuthorizationsListOutputItemsAccessAccountsAccountServiceAccount `json:"service_account,omitempty"`
	// ProviderId - Integration provider the account authenticates with.
	ProviderId string `json:"provider_id"`
	// LastUsedAt - When a tool of the account last ran. `null` if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AuthorizationsListOutputItemsAccessAccounts represents the authorizations list output items access accounts type.
type AuthorizationsListOutputItemsAccessAccounts struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectionId - Connection the account belongs to.
	ConnectionId string `json:"connection_id"`
	// ConnectorId - Connector the app uses the account through. `null` when the account was granted without one.
	ConnectorId *string `json:"connector_id,omitempty"`
	// IntegrationId - Integration the account connects to. `null` for accounts of legacy provider deployments.
	IntegrationId *string `json:"integration_id,omitempty"`
	// IntegrationName - Name of the integration, kept after it was archived. `null` when it is no longer known.
	IntegrationName *string `json:"integration_name,omitempty"`
	// Account - The account and the identity it signed in as.
	Account AuthorizationsListOutputItemsAccessAccountsAccount `json:"account"`
	// ToolFilters - Limits which of the account's tools the app can use. `null` allows all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// AuthorizationsListOutputItemsAccessServersServer - The server the app can use.
type AuthorizationsListOutputItemsAccessServersServer struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `disabled` while the project doesn’t allow portal users to create their own servers. `archived` once the server is deleted.
	Status string `json:"status"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
}

// AuthorizationsListOutputItemsAccessServers represents the authorizations list output items access servers type.
type AuthorizationsListOutputItemsAccessServers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Server - The server the app can use.
	Server AuthorizationsListOutputItemsAccessServersServer `json:"server"`
	// ToolFilters - Limits which of the server's tools the app can use. `null` allows all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// AuthorizationsListOutputItemsAccessSkillsSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type AuthorizationsListOutputItemsAccessSkillsSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// AuthorizationsListOutputItemsAccessSkills - Skills the app can use.
type AuthorizationsListOutputItemsAccessSkills struct {
	// ResourcesEnabled - Whether the app can read the selected skills.
	ResourcesEnabled bool `json:"resources_enabled"`
	// EditingEnabled - Whether the app gets tools to edit the selected skills.
	EditingEnabled bool `json:"editing_enabled"`
	// Selection - Which skills the endpoint exposes, both as skill resources and through the skill editing tools.
	Selection AuthorizationsListOutputItemsAccessSkillsSelection `json:"selection"`
}

// AuthorizationsListOutputItemsAccess - What the app can use: connected accounts, shared servers and skills. `null` when access is limited to `server`.
type AuthorizationsListOutputItemsAccess struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IsEditable - `true` when the consumer can change this access. `false` for access an admin manages, and once the authorization is revoked or expired.
	IsEditable bool `json:"is_editable"`
	// Accounts - Connected accounts the app can use, in the order they were added.
	Accounts []AuthorizationsListOutputItemsAccessAccounts `json:"accounts"`
	// Servers - Servers the app can use that aren’t tied to one of the consumer’s accounts, such as servers shared by an admin.
	Servers []AuthorizationsListOutputItemsAccessServers `json:"servers"`
	// Skills - Skills the app can use.
	Skills AuthorizationsListOutputItemsAccessSkills `json:"skills"`
}

// AuthorizationsListOutputItemsAgentClient - Agent client the app connects as. `null` until the app first connects.
type AuthorizationsListOutputItemsAgentClient struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AuthorizationsListOutputItems represents the authorizations list output items type.
type AuthorizationsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - `oauth` for an app connected through OAuth, `device_install` for a desktop app install, and `portal_token` for a token created on the portal.
	Kind string `json:"kind"`
	// Status - `expired` once the token or refresh token lapses without being renewed. `revoked` after the consumer or an admin revokes access.
	Status string `json:"status"`
	// ConsumerProfileId - Consumer profile that granted access.
	ConsumerProfileId string `json:"consumer_profile_id"`
	// App - App that was granted access. `null` unless `kind` is `oauth`.
	App *AuthorizationsListOutputItemsApp `json:"app,omitempty"`
	// Device - Device the access is used from. `null` when the device isn’t known.
	Device *AuthorizationsListOutputItemsDevice `json:"device,omitempty"`
	// Token - Token the access uses. Only set when `kind` is `portal_token` or `device_install`; revoking the authorization deletes it.
	Token *AuthorizationsListOutputItemsToken `json:"token,omitempty"`
	// Server - Magic MCP server the app can reach. `null` when the app’s access is described by `access`.
	Server *AuthorizationsListOutputItemsServer `json:"server,omitempty"`
	// Access - What the app can use: connected accounts, shared servers and skills. `null` when access is limited to `server`.
	Access *AuthorizationsListOutputItemsAccess `json:"access,omitempty"`
	// AgentClient - Agent client the app connects as. `null` until the app first connects.
	AgentClient *AuthorizationsListOutputItemsAgentClient `json:"agent_client,omitempty"`
	// RedirectHost - Host of the redirect URI the app used when access was granted.
	RedirectHost *string `json:"redirect_host,omitempty"`
	// AuthorizedAt - When the consumer last granted access.
	AuthorizedAt time.Time `json:"authorized_at"`
	// LastRefreshedAt - When the app last renewed its token. `null` if it never has.
	LastRefreshedAt *time.Time `json:"last_refreshed_at,omitempty"`
	// LastUsedAt - When the app last called a tool or listed tools, updated at most every 5 minutes. `null` if it hasn’t been used.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// RevokedAt - When access was revoked. `null` while not revoked.
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AuthorizationsListOutputPagination represents the authorizations list output pagination type.
type AuthorizationsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AuthorizationsListOutput represents the authorizations list output type.
type AuthorizationsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                             `json:"object"`
	Items      []AuthorizationsListOutputItems    `json:"items"`
	Pagination AuthorizationsListOutputPagination `json:"pagination"`
}

// MapAuthorizationsListOutputFromJSON deserializes JSON data into a AuthorizationsListOutput.
func MapAuthorizationsListOutputFromJSON(data []byte) (*AuthorizationsListOutput, error) {
	var v AuthorizationsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAuthorizationsListOutputToJSON serializes a AuthorizationsListOutput to JSON.
func MapAuthorizationsListOutputToJSON(v *AuthorizationsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AuthorizationsListQuery represents the authorizations list query type.
type AuthorizationsListQuery struct {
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
	// ConsumerProfileId - Only return authorizations granted by these consumer profiles.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerClientId - Only return authorizations granted to these apps.
	ConsumerClientId *any `json:"consumer_client_id,omitempty"`
	// DeviceId - Only return authorizations used from these consumer devices.
	DeviceId *any `json:"device_id,omitempty"`
	// EndpointId - Only return authorizations that reach these magic MCP endpoints.
	EndpointId *any `json:"endpoint_id,omitempty"`
	// Status - Only return authorizations with these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
	// ConsumerId - Only return authorizations granted by any profile of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
}

// MapAuthorizationsListQueryFromJSON deserializes JSON data into a AuthorizationsListQuery.
func MapAuthorizationsListQueryFromJSON(data []byte) (*AuthorizationsListQuery, error) {
	var v AuthorizationsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAuthorizationsListQueryToJSON serializes a AuthorizationsListQuery to JSON.
func MapAuthorizationsListQueryToJSON(v *AuthorizationsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
