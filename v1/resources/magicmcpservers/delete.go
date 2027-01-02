package magicmcpservers

import (
	"encoding/json"
	"time"
)

// MagicMcpServersDeleteOutputEndpoints represents the magic mcp servers delete output endpoints type.
type MagicMcpServersDeleteOutputEndpoints struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Alias - Connection slug for the server.
	Alias string `json:"alias"`
	// Url - Connection URL for the server.
	Url string `json:"url"`
}

// MagicMcpServersDeleteOutputProvidersToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpServersDeleteOutputProvidersToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// MagicMcpServersDeleteOutputProvidersProvider represents the magic mcp servers delete output providers provider type.
type MagicMcpServersDeleteOutputProvidersProvider struct {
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

// MagicMcpServersDeleteOutputProvidersDeployment represents the magic mcp servers delete output providers deployment type.
type MagicMcpServersDeleteOutputProvidersDeployment struct {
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

// MagicMcpServersDeleteOutputProvidersAuthMethodInputSchema represents the magic mcp servers delete output providers auth method input schema type.
type MagicMcpServersDeleteOutputProvidersAuthMethodInputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the required auth input fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersDeleteOutputProvidersAuthMethodOutputSchema represents the magic mcp servers delete output providers auth method output schema type.
type MagicMcpServersDeleteOutputProvidersAuthMethodOutputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the auth output fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersDeleteOutputProvidersAuthMethodCredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
type MagicMcpServersDeleteOutputProvidersAuthMethodCredentialsSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining non-sensitive configuration fields for OAuth app credentials.
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritanceSources represents the magic mcp servers delete output providers auth method input inheritance sources type.
type MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritanceSources struct {
	// From - Upstream resource that supplies the inherited values.
	From string `json:"from"`
	// Fields - Map from target field key to upstream source field key.
	Fields map[string]string `json:"fields"`
	// RequiredSourceFields - Source fields that must be defined for this inheritance source to apply.
	RequiredSourceFields []string `json:"required_source_fields"`
}

// MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritance represents the magic mcp servers delete output providers auth method input inheritance type.
type MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Sources - Ordered upstream sources tried from highest to lowest precedence.
	Sources []MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritanceSources `json:"sources"`
}

// MagicMcpServersDeleteOutputProvidersAuthMethodScopes represents the magic mcp servers delete output providers auth method scopes type.
type MagicMcpServersDeleteOutputProvidersAuthMethodScopes struct {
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

// MagicMcpServersDeleteOutputProvidersAuthMethod represents the magic mcp servers delete output providers auth method type.
type MagicMcpServersDeleteOutputProvidersAuthMethod struct {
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
	Capabilities map[string]any                                              `json:"capabilities"`
	InputSchema  *MagicMcpServersDeleteOutputProvidersAuthMethodInputSchema  `json:"input_schema,omitempty"`
	OutputSchema *MagicMcpServersDeleteOutputProvidersAuthMethodOutputSchema `json:"output_schema,omitempty"`
	// CredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
	CredentialsSchema *MagicMcpServersDeleteOutputProvidersAuthMethodCredentialsSchema `json:"credentials_schema,omitempty"`
	// InputInheritance - Rules describing which auth input fields can be inherited from provider configs or OAuth app credentials.
	InputInheritance []MagicMcpServersDeleteOutputProvidersAuthMethodInputInheritance `json:"input_inheritance"`
	// Scopes - Available OAuth scopes
	Scopes *[]MagicMcpServersDeleteOutputProvidersAuthMethodScopes `json:"scopes,omitempty"`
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

// MagicMcpServersDeleteOutputProvidersAuthCredentials represents the magic mcp servers delete output providers auth credentials type.
type MagicMcpServersDeleteOutputProvidersAuthCredentials struct {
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

// MagicMcpServersDeleteOutputProvidersConfig represents the magic mcp servers delete output providers config type.
type MagicMcpServersDeleteOutputProvidersConfig struct {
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

// MagicMcpServersDeleteOutputProvidersAuthConfig represents the magic mcp servers delete output providers auth config type.
type MagicMcpServersDeleteOutputProvidersAuthConfig struct {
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

// MagicMcpServersDeleteOutputProviders represents the magic mcp servers delete output providers type.
type MagicMcpServersDeleteOutputProviders struct {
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
	ToolFilter      *MagicMcpServersDeleteOutputProvidersToolFilter      `json:"tool_filter,omitempty"`
	Provider        MagicMcpServersDeleteOutputProvidersProvider         `json:"provider"`
	Deployment      MagicMcpServersDeleteOutputProvidersDeployment       `json:"deployment"`
	AuthMethod      *MagicMcpServersDeleteOutputProvidersAuthMethod      `json:"auth_method,omitempty"`
	AuthCredentials *MagicMcpServersDeleteOutputProvidersAuthCredentials `json:"auth_credentials,omitempty"`
	Config          *MagicMcpServersDeleteOutputProvidersConfig          `json:"config,omitempty"`
	AuthConfig      *MagicMcpServersDeleteOutputProvidersAuthConfig      `json:"auth_config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MagicMcpServersDeleteOutputAccessOwnerOrganizationMember - Organization member associated with this owner.
type MagicMcpServersDeleteOutputAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// MagicMcpServersDeleteOutputAccessOwnerConsumer - Consumer and profile associated with this owner.
type MagicMcpServersDeleteOutputAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// MagicMcpServersDeleteOutputAccessOwner - The actor that owns this resource, if any.
type MagicMcpServersDeleteOutputAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *MagicMcpServersDeleteOutputAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *MagicMcpServersDeleteOutputAccessOwnerConsumer `json:"consumer,omitempty"`
}

// MagicMcpServersDeleteOutputAccess - Resource ownership and access settings.
type MagicMcpServersDeleteOutputAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *MagicMcpServersDeleteOutputAccessOwner `json:"owner,omitempty"`
}

// MagicMcpServersDeleteOutput represents the magic mcp servers delete output type.
type MagicMcpServersDeleteOutput struct {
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
	Endpoints []MagicMcpServersDeleteOutputEndpoints `json:"endpoints"`
	// ConnectorId - Connector the server is built from. `null` for servers not built from a connector.
	ConnectorId *string `json:"connector_id,omitempty"`
	// ProviderTemplateId - Deprecated name of `connector_id`.
	ProviderTemplateId *string `json:"provider_template_id,omitempty"`
	// IntegrationId - Integration the server is built from. `null` for servers configured provider by provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Providers - Providers the server connects through.
	Providers []MagicMcpServersDeleteOutputProviders `json:"providers"`
	// ProviderAuthConfigId - Auth config the server signs in with. `null` without one, when the integration behind the server has no provider or several, and on servers nested in a magic MCP session.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// Access - Resource ownership and access settings.
	Access MagicMcpServersDeleteOutputAccess `json:"access"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapMagicMcpServersDeleteOutputFromJSON deserializes JSON data into a MagicMcpServersDeleteOutput.
func MapMagicMcpServersDeleteOutputFromJSON(data []byte) (*MagicMcpServersDeleteOutput, error) {
	var v MagicMcpServersDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpServersDeleteOutputToJSON serializes a MagicMcpServersDeleteOutput to JSON.
func MapMagicMcpServersDeleteOutputToJSON(v *MagicMcpServersDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
