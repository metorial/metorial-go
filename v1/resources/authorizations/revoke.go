package authorizations

import (
	"encoding/json"
	"time"
)

// AuthorizationsRevokeOutputApp - App that was granted access. `null` unless `kind` is `oauth`.
type AuthorizationsRevokeOutputApp struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// LogoUrl - Logo the app registered.
	LogoUrl *string `json:"logo_url,omitempty"`
	// ClientUri - Homepage the app registered.
	ClientUri *string `json:"client_uri,omitempty"`
}

// AuthorizationsRevokeOutputDevice - Device the access is used from. `null` when the device isn’t known.
type AuthorizationsRevokeOutputDevice struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Os - Operating system the device reported.
	Os string `json:"os"`
}

// AuthorizationsRevokeOutputToken - Token the access uses. Only set when `kind` is `portal_token` or `device_install`; revoking the authorization deletes it.
type AuthorizationsRevokeOutputToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
}

// AuthorizationsRevokeOutputServer - Magic MCP server the app can reach. `null` when the app’s access is described by `access`.
type AuthorizationsRevokeOutputServer struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
}

// AuthorizationsRevokeOutputAccessAccountsAccountProfile - Identity reported by the connected service. `null` when the service reports none.
type AuthorizationsRevokeOutputAccessAccountsAccountProfile struct {
	// Email - Email address of the connected account.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the connected account.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL.
	ImageUrl *string `json:"image_url,omitempty"`
}

// AuthorizationsRevokeOutputAccessAccountsAccountServiceAccount - Service account this account connects through. `null` for `personal` accounts.
type AuthorizationsRevokeOutputAccessAccountsAccountServiceAccount struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AuthorizationsRevokeOutputAccessAccountsAccount - The account and the identity it signed in as.
type AuthorizationsRevokeOutputAccessAccountsAccount struct {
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
	Profile *AuthorizationsRevokeOutputAccessAccountsAccountProfile `json:"profile,omitempty"`
	// IsProfilePending - `true` while the identity of the connected account is still being looked up.
	IsProfilePending bool `json:"is_profile_pending"`
	// IsIdentified - `true` when the service reported who signed in, so `connect` renews this account when that identity signs in again. If `false`, ask the user and pass `add_account` or `reauthenticate`.
	IsIdentified bool `json:"is_identified"`
	// NeedsScopeUpgrade - `true` when a provider update requests more permissions than the account granted. The account keeps working with its current permissions; reauthenticating it grants the new ones.
	NeedsScopeUpgrade bool `json:"needs_scope_upgrade"`
	// ServiceAccount - Service account this account connects through. `null` for `personal` accounts.
	ServiceAccount *AuthorizationsRevokeOutputAccessAccountsAccountServiceAccount `json:"service_account,omitempty"`
	// ProviderId - Integration provider the account authenticates with.
	ProviderId string `json:"provider_id"`
	// LastUsedAt - When a tool of the account last ran. `null` if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AuthorizationsRevokeOutputAccessAccounts represents the authorizations revoke output access accounts type.
type AuthorizationsRevokeOutputAccessAccounts struct {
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
	Account AuthorizationsRevokeOutputAccessAccountsAccount `json:"account"`
	// ToolFilters - Limits which of the account's tools the app can use. `null` allows all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// AuthorizationsRevokeOutputAccessServersServer - The server the app can use.
type AuthorizationsRevokeOutputAccessServersServer struct {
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

// AuthorizationsRevokeOutputAccessServers represents the authorizations revoke output access servers type.
type AuthorizationsRevokeOutputAccessServers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Server - The server the app can use.
	Server AuthorizationsRevokeOutputAccessServersServer `json:"server"`
	// ToolFilters - Limits which of the server's tools the app can use. `null` allows all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// AuthorizationsRevokeOutputAccessSkillsSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type AuthorizationsRevokeOutputAccessSkillsSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// AuthorizationsRevokeOutputAccessSkills - Skills the app can use.
type AuthorizationsRevokeOutputAccessSkills struct {
	// ResourcesEnabled - Whether the app can read the selected skills.
	ResourcesEnabled bool `json:"resources_enabled"`
	// EditingEnabled - Whether the app gets tools to edit the selected skills.
	EditingEnabled bool `json:"editing_enabled"`
	// Selection - Which skills the endpoint exposes, both as skill resources and through the skill editing tools.
	Selection AuthorizationsRevokeOutputAccessSkillsSelection `json:"selection"`
}

// AuthorizationsRevokeOutputAccess - What the app can use: connected accounts, shared servers and skills. `null` when access is limited to `server`.
type AuthorizationsRevokeOutputAccess struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IsEditable - `true` when the consumer can change this access. `false` for access an admin manages, and once the authorization is revoked or expired.
	IsEditable bool `json:"is_editable"`
	// Accounts - Connected accounts the app can use, in the order they were added.
	Accounts []AuthorizationsRevokeOutputAccessAccounts `json:"accounts"`
	// Servers - Servers the app can use that aren’t tied to one of the consumer’s accounts, such as servers shared by an admin.
	Servers []AuthorizationsRevokeOutputAccessServers `json:"servers"`
	// Skills - Skills the app can use.
	Skills AuthorizationsRevokeOutputAccessSkills `json:"skills"`
}

// AuthorizationsRevokeOutputAgentClient - Agent client the app connects as. `null` until the app first connects.
type AuthorizationsRevokeOutputAgentClient struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AuthorizationsRevokeOutput represents the authorizations revoke output type.
type AuthorizationsRevokeOutput struct {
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
	App *AuthorizationsRevokeOutputApp `json:"app,omitempty"`
	// Device - Device the access is used from. `null` when the device isn’t known.
	Device *AuthorizationsRevokeOutputDevice `json:"device,omitempty"`
	// Token - Token the access uses. Only set when `kind` is `portal_token` or `device_install`; revoking the authorization deletes it.
	Token *AuthorizationsRevokeOutputToken `json:"token,omitempty"`
	// Server - Magic MCP server the app can reach. `null` when the app’s access is described by `access`.
	Server *AuthorizationsRevokeOutputServer `json:"server,omitempty"`
	// Access - What the app can use: connected accounts, shared servers and skills. `null` when access is limited to `server`.
	Access *AuthorizationsRevokeOutputAccess `json:"access,omitempty"`
	// AgentClient - Agent client the app connects as. `null` until the app first connects.
	AgentClient *AuthorizationsRevokeOutputAgentClient `json:"agent_client,omitempty"`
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

// MapAuthorizationsRevokeOutputFromJSON deserializes JSON data into a AuthorizationsRevokeOutput.
func MapAuthorizationsRevokeOutputFromJSON(data []byte) (*AuthorizationsRevokeOutput, error) {
	var v AuthorizationsRevokeOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAuthorizationsRevokeOutputToJSON serializes a AuthorizationsRevokeOutput to JSON.
func MapAuthorizationsRevokeOutputToJSON(v *AuthorizationsRevokeOutput) ([]byte, error) {
	return json.Marshal(v)
}
