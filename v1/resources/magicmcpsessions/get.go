package magicmcpsessions

import (
	"encoding/json"
	"time"
)

// MagicMcpSessionsGetOutputMagicMcpServerEndpoints represents the magic mcp sessions get output magic mcp server endpoints type.
type MagicMcpSessionsGetOutputMagicMcpServerEndpoints struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Alias - Connection slug for the server.
	Alias string `json:"alias"`
	// Url - Connection URL for the server.
	Url string `json:"url"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersProvider represents the magic mcp sessions get output magic mcp server providers provider type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersProvider struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Slug - URL-safe name for the provider.
	Slug string `json:"slug"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersDeployment represents the magic mcp sessions get output magic mcp server providers deployment type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersDeployment struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// IsDefault - Used when a request doesn't name a deployment.
	IsDefault bool `json:"is_default"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ProviderId - Provider this deployment belongs to.
	ProviderId string `json:"provider_id"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputSchema represents the magic mcp sessions get output magic mcp server providers auth method input schema type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the required auth input fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodOutputSchema represents the magic mcp sessions get output magic mcp server providers auth method output schema type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodOutputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the auth output fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodCredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodCredentialsSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining non-sensitive configuration fields for OAuth app credentials.
	Schema map[string]any `json:"schema"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritanceSources represents the magic mcp sessions get output magic mcp server providers auth method input inheritance sources type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritanceSources struct {
	// From - Upstream resource that supplies the inherited values.
	From string `json:"from"`
	// Fields - Map from target field key to upstream source field key.
	Fields map[string]string `json:"fields"`
	// RequiredSourceFields - Source fields that must be defined for this inheritance source to apply.
	RequiredSourceFields []string `json:"required_source_fields"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritance represents the magic mcp sessions get output magic mcp server providers auth method input inheritance type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Sources - Ordered upstream sources tried from highest to lowest precedence.
	Sources []MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritanceSources `json:"sources"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodScopes represents the magic mcp sessions get output magic mcp server providers auth method scopes type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodScopes struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - The scope value sent to the provider.
	Scope string `json:"scope"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethod represents the magic mcp sessions get output magic mcp server providers auth method type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethod struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - How the user authenticates with the provider.
	Type string `json:"type"`
	// Key - Stable key for the auth method.
	Key string `json:"key"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Capabilities - Capabilities of this auth method in the provider version the deployment currently uses: its locked version, otherwise the provider's current version. The other fields describe the pinned auth method and may come from an older specification.
	Capabilities map[string]any                                                          `json:"capabilities"`
	InputSchema  *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputSchema  `json:"input_schema,omitempty"`
	OutputSchema *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodOutputSchema `json:"output_schema,omitempty"`
	// CredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
	CredentialsSchema *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodCredentialsSchema `json:"credentials_schema,omitempty"`
	// InputInheritance - Rules describing which auth input fields can be inherited from provider configs or OAuth app credentials.
	InputInheritance []MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodInputInheritance `json:"input_inheritance"`
	// Scopes - Available OAuth scopes
	Scopes *[]MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethodScopes `json:"scopes,omitempty"`
	// Adapters - Adapter IDs this auth method can be used with
	Adapters *[]string `json:"adapters,omitempty"`
	// ProviderId - Provider this auth method belongs to.
	ProviderId string `json:"provider_id"`
	// ProviderSpecificationId - Specification this auth method belongs to.
	ProviderSpecificationId string `json:"provider_specification_id"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthCredentials represents the magic mcp sessions get output magic mcp server providers auth credentials type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthCredentials struct {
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

// MagicMcpSessionsGetOutputMagicMcpServerProvidersConfig represents the magic mcp sessions get output magic mcp server providers config type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersConfig struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// IsDefault - The deployment falls back to this config when none is specified.
	IsDefault bool `json:"is_default"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ProviderId - Provider this config belongs to.
	ProviderId string `json:"provider_id"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthConfig represents the magic mcp sessions get output magic mcp server providers auth config type.
type MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthConfig struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// IsDefault - Used when a request doesn't name an auth config.
	IsDefault bool `json:"is_default"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ProviderId - Provider this auth config belongs to.
	ProviderId string `json:"provider_id"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpServerProviders represents the magic mcp sessions get output magic mcp server providers type.
type MagicMcpSessionsGetOutputMagicMcpServerProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you remove the provider from the server.
	Status string `json:"status"`
	// MagicMcpServerId - Server the provider belongs to.
	MagicMcpServerId string `json:"magic_mcp_server_id"`
	// ProviderManagementMode - Whether the provider is managed here or inherited.
	ProviderManagementMode string `json:"provider_management_mode"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ToolFilter - Tool filter configuration
	ToolFilter      *MagicMcpSessionsGetOutputMagicMcpServerProvidersToolFilter      `json:"tool_filter,omitempty"`
	Provider        MagicMcpSessionsGetOutputMagicMcpServerProvidersProvider         `json:"provider"`
	Deployment      MagicMcpSessionsGetOutputMagicMcpServerProvidersDeployment       `json:"deployment"`
	AuthMethod      *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthMethod      `json:"auth_method,omitempty"`
	AuthCredentials *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthCredentials `json:"auth_credentials,omitempty"`
	Config          *MagicMcpSessionsGetOutputMagicMcpServerProvidersConfig          `json:"config,omitempty"`
	AuthConfig      *MagicMcpSessionsGetOutputMagicMcpServerProvidersAuthConfig      `json:"auth_config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServerAccessOwner - The actor that owns this resource, if any.
type MagicMcpSessionsGetOutputMagicMcpServerAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpSessionsGetOutputMagicMcpServerAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServerAccess - Resource ownership and access settings.
type MagicMcpSessionsGetOutputMagicMcpServerAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpSessionsGetOutputMagicMcpServerAccessOwner `json:"owner,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpServer represents the magic mcp sessions get output magic mcp server type.
type MagicMcpSessionsGetOutputMagicMcpServer struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `disabled` while the project doesn’t allow portal users to create their own servers; its URL rejects requests until the setting is turned on again. `archived` once you delete the server. Archived servers stay listable.
	Status string `json:"status"`
	// Source - How this Magic MCP server was created or configured
	Source string `json:"source"`
	// ProviderManagementMode - Whether providers are managed on the server or inherited.
	ProviderManagementMode string `json:"provider_management_mode"`
	// Endpoints - Connection targets for the server.
	Endpoints []MagicMcpSessionsGetOutputMagicMcpServerEndpoints `json:"endpoints"`
	// ConnectorId - Connector the server is built from. `null` for servers not built from a connector.
	ConnectorId *string `json:"connector_id,omitempty"`
	// ProviderTemplateId - Deprecated name of `connector_id`.
	ProviderTemplateId *string `json:"provider_template_id,omitempty"`
	// IntegrationId - Integration the server is built from. `null` for servers configured provider by provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Providers - Providers the server connects through.
	Providers []MagicMcpSessionsGetOutputMagicMcpServerProviders `json:"providers"`
	// ProviderAuthConfigId - Auth config the server signs in with. `null` without one, when the integration behind the server has no provider or several, and on servers nested in a magic MCP session.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// Access - Resource ownership and access settings.
	Access MagicMcpSessionsGetOutputMagicMcpServerAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointMembersMagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
type MagicMcpSessionsGetOutputMagicMcpEndpointMembersMagicMcpServer struct {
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

// MagicMcpSessionsGetOutputMagicMcpEndpointMembersConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
type MagicMcpSessionsGetOutputMagicMcpEndpointMembersConnectionAccount struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - `personal` accounts were connected by the consumer. `service_account` accounts are shared credentials an admin set up for the connector.
	Type string `json:"type"`
	// Status - `needs_reauth` when the credentials stopped working. Tools of the account fail until the consumer reconnects it.
	Status string `json:"status"`
	// Label - Name to show for the account. `null` when neither the consumer nor the connected service named it.
	Label *string `json:"label,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointMembers represents the magic mcp sessions get output magic mcp endpoint members type.
type MagicMcpSessionsGetOutputMagicMcpEndpointMembers struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Type - What the member routes to. `magic_mcp_server` members route to a magic MCP server, `connection_account` members to one connected account.
	Type string `json:"type"`
	// MagicMcpServer - Server the member routes to. `null` unless `type` is `magic_mcp_server`.
	MagicMcpServer *MagicMcpSessionsGetOutputMagicMcpEndpointMembersMagicMcpServer `json:"magic_mcp_server,omitempty"`
	// ConnectionAccount - Connected account the member routes to. `null` unless `type` is `connection_account`.
	ConnectionAccount *MagicMcpSessionsGetOutputMagicMcpEndpointMembersConnectionAccount `json:"connection_account,omitempty"`
	// ToolFilters - Limits which of the member's tools the endpoint exposes. `null` exposes all of them.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointSkillSelection represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpSessionsGetOutputMagicMcpEndpointSkillSelection struct {
	// Type - Only the listed skills and the skills in the listed groups are exposed.
	Type *string `json:"type,omitempty"`
	// SkillIds - IDs of the selected skills.
	SkillIds *[]string `json:"skill_ids,omitempty"`
	// SkillGroupIds - IDs of the selected skill groups.
	SkillGroupIds *[]string `json:"skill_group_ids,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwner - The actor that owns this resource, if any.
type MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpointAccess - Resource ownership and access settings.
type MagicMcpSessionsGetOutputMagicMcpEndpointAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpSessionsGetOutputMagicMcpEndpointAccessOwner `json:"owner,omitempty"`
}

// MagicMcpSessionsGetOutputMagicMcpEndpoint represents the magic mcp sessions get output magic mcp endpoint type.
type MagicMcpSessionsGetOutputMagicMcpEndpoint struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you delete the endpoint. Archived endpoints stay listable.
	Status string `json:"status"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Url - Connection URL for the endpoint.
	Url string `json:"url"`
	// Members - What the endpoint routes to, in the order they were added.
	Members []MagicMcpSessionsGetOutputMagicMcpEndpointMembers `json:"members"`
	// Servers - Servers the endpoint routes to. The `magic_mcp_server` entries of `members`.
	Servers []map[string]any `json:"servers"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// EnableSkillEditing - Whether consumers connecting through this endpoint with a consumer magic MCP token get tools to read and edit the skills they have access to. The tools are hidden while skills are disabled for the instance.
	EnableSkillEditing bool `json:"enable_skill_editing"`
	// EnableSkillResources - Whether consumers connecting through this endpoint with a consumer magic MCP token can read the skills they have access to over MCP, as skill:// resources with skills/list and skills/get. Skills are hidden while skills are disabled for the instance.
	EnableSkillResources bool `json:"enable_skill_resources"`
	// SkillSelection - Which skills the endpoint exposes, both as skill resources and through the skill editing tools.
	SkillSelection MagicMcpSessionsGetOutputMagicMcpEndpointSkillSelection `json:"skill_selection"`
	// Access - Resource ownership and access settings.
	Access MagicMcpSessionsGetOutputMagicMcpEndpointAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MagicMcpSessionsGetOutput represents the magic mcp sessions get output type.
type MagicMcpSessionsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id               string                                     `json:"id"`
	MagicMcpServer   *MagicMcpSessionsGetOutputMagicMcpServer   `json:"magic_mcp_server,omitempty"`
	MagicMcpEndpoint *MagicMcpSessionsGetOutputMagicMcpEndpoint `json:"magic_mcp_endpoint,omitempty"`
	// ConsumerProfileId - Consumer profile the session connects as, if any.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// ConsumerIntegrationIds - Consumer integrations the session connects with.
	ConsumerIntegrationIds []string `json:"consumer_integration_ids"`
	// SessionId - Session backing the connection.
	SessionId string `json:"session_id"`
	// ExpiresAt - When the session expires. `null` if it never expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapMagicMcpSessionsGetOutputFromJSON deserializes JSON data into a MagicMcpSessionsGetOutput.
func MapMagicMcpSessionsGetOutputFromJSON(data []byte) (*MagicMcpSessionsGetOutput, error) {
	var v MagicMcpSessionsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpSessionsGetOutputToJSON serializes a MagicMcpSessionsGetOutput to JSON.
func MapMagicMcpSessionsGetOutputToJSON(v *MagicMcpSessionsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
