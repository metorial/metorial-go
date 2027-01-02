package providers

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// MagicMcpServersProvidersUpdateOutputToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type MagicMcpServersProvidersUpdateOutputToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// MagicMcpServersProvidersUpdateOutputProvider represents the magic mcp servers providers update output provider type.
type MagicMcpServersProvidersUpdateOutputProvider struct {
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

// MagicMcpServersProvidersUpdateOutputDeployment represents the magic mcp servers providers update output deployment type.
type MagicMcpServersProvidersUpdateOutputDeployment struct {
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

// MagicMcpServersProvidersUpdateOutputAuthMethodInputSchema represents the magic mcp servers providers update output auth method input schema type.
type MagicMcpServersProvidersUpdateOutputAuthMethodInputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the required auth input fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersProvidersUpdateOutputAuthMethodOutputSchema represents the magic mcp servers providers update output auth method output schema type.
type MagicMcpServersProvidersUpdateOutputAuthMethodOutputSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining the auth output fields
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersProvidersUpdateOutputAuthMethodCredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
type MagicMcpServersProvidersUpdateOutputAuthMethodCredentialsSchema struct {
	Type string `json:"type"`
	// Schema - JSON Schema defining non-sensitive configuration fields for OAuth app credentials.
	Schema map[string]any `json:"schema"`
}

// MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritanceSources represents the magic mcp servers providers update output auth method input inheritance sources type.
type MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritanceSources struct {
	// From - Upstream resource that supplies the inherited values.
	From string `json:"from"`
	// Fields - Map from target field key to upstream source field key.
	Fields map[string]string `json:"fields"`
	// RequiredSourceFields - Source fields that must be defined for this inheritance source to apply.
	RequiredSourceFields []string `json:"required_source_fields"`
}

// MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritance represents the magic mcp servers providers update output auth method input inheritance type.
type MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritance struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Sources - Ordered upstream sources tried from highest to lowest precedence.
	Sources []MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritanceSources `json:"sources"`
}

// MagicMcpServersProvidersUpdateOutputAuthMethodScopes represents the magic mcp servers providers update output auth method scopes type.
type MagicMcpServersProvidersUpdateOutputAuthMethodScopes struct {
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

// MagicMcpServersProvidersUpdateOutputAuthMethod represents the magic mcp servers providers update output auth method type.
type MagicMcpServersProvidersUpdateOutputAuthMethod struct {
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
	InputSchema  *MagicMcpServersProvidersUpdateOutputAuthMethodInputSchema  `json:"input_schema,omitempty"`
	OutputSchema *MagicMcpServersProvidersUpdateOutputAuthMethodOutputSchema `json:"output_schema,omitempty"`
	// CredentialsSchema - Schema for additional OAuth app configuration fields. `null` when the auth method does not require credential configuration.
	CredentialsSchema *MagicMcpServersProvidersUpdateOutputAuthMethodCredentialsSchema `json:"credentials_schema,omitempty"`
	// InputInheritance - Rules describing which auth input fields can be inherited from provider configs or OAuth app credentials.
	InputInheritance []MagicMcpServersProvidersUpdateOutputAuthMethodInputInheritance `json:"input_inheritance"`
	// Scopes - Available OAuth scopes
	Scopes *[]MagicMcpServersProvidersUpdateOutputAuthMethodScopes `json:"scopes,omitempty"`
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

// MagicMcpServersProvidersUpdateOutputAuthCredentials represents the magic mcp servers providers update output auth credentials type.
type MagicMcpServersProvidersUpdateOutputAuthCredentials struct {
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

// MagicMcpServersProvidersUpdateOutputConfig represents the magic mcp servers providers update output config type.
type MagicMcpServersProvidersUpdateOutputConfig struct {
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

// MagicMcpServersProvidersUpdateOutputAuthConfig represents the magic mcp servers providers update output auth config type.
type MagicMcpServersProvidersUpdateOutputAuthConfig struct {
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

// MagicMcpServersProvidersUpdateOutput represents the magic mcp servers providers update output type.
type MagicMcpServersProvidersUpdateOutput struct {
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
	ToolFilter      *MagicMcpServersProvidersUpdateOutputToolFilter      `json:"tool_filter,omitempty"`
	Provider        MagicMcpServersProvidersUpdateOutputProvider         `json:"provider"`
	Deployment      MagicMcpServersProvidersUpdateOutputDeployment       `json:"deployment"`
	AuthMethod      *MagicMcpServersProvidersUpdateOutputAuthMethod      `json:"auth_method,omitempty"`
	AuthCredentials *MagicMcpServersProvidersUpdateOutputAuthCredentials `json:"auth_credentials,omitempty"`
	Config          *MagicMcpServersProvidersUpdateOutputConfig          `json:"config,omitempty"`
	AuthConfig      *MagicMcpServersProvidersUpdateOutputAuthConfig      `json:"auth_config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapMagicMcpServersProvidersUpdateOutputFromJSON deserializes JSON data into a MagicMcpServersProvidersUpdateOutput.
func MapMagicMcpServersProvidersUpdateOutputFromJSON(data []byte) (*MagicMcpServersProvidersUpdateOutput, error) {
	var v MagicMcpServersProvidersUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpServersProvidersUpdateOutputToJSON serializes a MagicMcpServersProvidersUpdateOutput to JSON.
func MapMagicMcpServersProvidersUpdateOutputToJSON(v *MagicMcpServersProvidersUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// MagicMcpServersProvidersUpdateBody represents the magic mcp servers providers update body type.
type MagicMcpServersProvidersUpdateBody struct {
	// ProviderDeploymentId - Deployment of the provider to use.
	ProviderDeploymentId *string `json:"provider_deployment_id,omitempty"`
	// ProviderConfigId - Configuration of the provider to use. `null` clears it.
	ProviderConfigId *nullable.Nullable[string] `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Auth configuration of the provider to use. `null` clears it.
	ProviderAuthConfigId *nullable.Nullable[string] `json:"provider_auth_config_id,omitempty"`
	// ToolFilters - Limits which tools the provider can call. Omitted allows all tools.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// MapMagicMcpServersProvidersUpdateBodyFromJSON deserializes JSON data into a MagicMcpServersProvidersUpdateBody.
func MapMagicMcpServersProvidersUpdateBodyFromJSON(data []byte) (*MagicMcpServersProvidersUpdateBody, error) {
	var v MagicMcpServersProvidersUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapMagicMcpServersProvidersUpdateBodyToJSON serializes a MagicMcpServersProvidersUpdateBody to JSON.
func MapMagicMcpServersProvidersUpdateBodyToJSON(v *MagicMcpServersProvidersUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
