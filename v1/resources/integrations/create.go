package integrations

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// IntegrationsCreateOutputConfiguration - Which settings integration instances may customize.
type IntegrationsCreateOutputConfiguration struct {
	// CanAttachCustomToolFilters - Lets integration instances attach their own tool filters.
	CanAttachCustomToolFilters bool `json:"can_attach_custom_tool_filters"`
	// CanAttachCustomProviderConfig - Lets integration instances use their own provider configs.
	CanAttachCustomProviderConfig bool `json:"can_attach_custom_provider_config"`
	// CanOverrideToolFilters - Lets integration instances ignore the integration tool filters.
	CanOverrideToolFilters bool `json:"can_override_tool_filters"`
	// EnableCallbackTools - Reserved for callback event tools, which are currently unavailable. Has no effect.
	EnableCallbackTools bool `json:"enable_callback_tools"`
	// UseIntegrationNameInToolNames - Names session providers after the integration instead of the provider. `null` uses the default.
	UseIntegrationNameInToolNames *bool `json:"use_integration_name_in_tool_names,omitempty"`
}

// IntegrationsCreateOutputImplementation represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type IntegrationsCreateOutputImplementation struct {
	// Type - Which kind of backing this is.
	Type *string `json:"type,omitempty"`
	// ProviderTemplateId - Provider template this integration is built on.
	ProviderTemplateId *string `json:"provider_template_id,omitempty"`
	// MagicMcpServerId - Magic MCP server this integration is built on.
	MagicMcpServerId *string `json:"magic_mcp_server_id,omitempty"`
}

// IntegrationsCreateOutputProviderToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type IntegrationsCreateOutputProviderToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// IntegrationsCreateOutputProviderConfig represents the integrations create output provider config type.
type IntegrationsCreateOutputProviderConfig struct {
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

// IntegrationsCreateOutputProviderCallbacks - Provider callback state for this integration provider
type IntegrationsCreateOutputProviderCallbacks struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Status - Enabling registers a callback against every matching integration instance. Disabling tears it down again. Only providers whose type reports `triggers.status` as `enabled` can enable callbacks.
	Status string `json:"status"`
	// CallbackId - The active callback, once it has been created. Null while callbacks are disabled.
	CallbackId *string `json:"callback_id,omitempty"`
}

// IntegrationsCreateOutputProvider - The only provider in this integration. `null` when it has none or several.
type IntegrationsCreateOutputProvider struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the integration provider.
	Status string `json:"status"`
	// IntegrationId - Integration this provider belongs to.
	IntegrationId string `json:"integration_id"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ToolFilter - Tool filter configuration
	ToolFilter *IntegrationsCreateOutputProviderToolFilter `json:"tool_filter,omitempty"`
	// ProviderId - Provider added to the integration.
	ProviderId string `json:"provider_id"`
	// DeploymentId - Deployment the provider runs with.
	DeploymentId string `json:"deployment_id"`
	// ProviderVersionId - Provider version the deployment is pinned to. `null` while it follows the current version.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
	// AuthMethodId - Auth method the provider runs with. `null` when none is set.
	AuthMethodId *string `json:"auth_method_id,omitempty"`
	// AuthMethodKey - Key of the auth method the provider runs with. Unlike the ID, it stays the same across provider versions. `null` when none is set.
	AuthMethodKey *string `json:"auth_method_key,omitempty"`
	// AuthCredentialsId - Credentials the provider runs with. `null` when none are set.
	AuthCredentialsId *string                                 `json:"auth_credentials_id,omitempty"`
	Config            *IntegrationsCreateOutputProviderConfig `json:"config,omitempty"`
	// Callbacks - Provider callback state for this integration provider
	Callbacks IntegrationsCreateOutputProviderCallbacks `json:"callbacks"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// IntegrationsCreateOutputProvidersToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type IntegrationsCreateOutputProvidersToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// IntegrationsCreateOutputProvidersConfig represents the integrations create output providers config type.
type IntegrationsCreateOutputProvidersConfig struct {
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

// IntegrationsCreateOutputProvidersCallbacks - Provider callback state for this integration provider
type IntegrationsCreateOutputProvidersCallbacks struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Status - Enabling registers a callback against every matching integration instance. Disabling tears it down again. Only providers whose type reports `triggers.status` as `enabled` can enable callbacks.
	Status string `json:"status"`
	// CallbackId - The active callback, once it has been created. Null while callbacks are disabled.
	CallbackId *string `json:"callback_id,omitempty"`
}

// IntegrationsCreateOutputProviders represents the integrations create output providers type.
type IntegrationsCreateOutputProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the integration provider.
	Status string `json:"status"`
	// IntegrationId - Integration this provider belongs to.
	IntegrationId string `json:"integration_id"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ToolFilter - Tool filter configuration
	ToolFilter *IntegrationsCreateOutputProvidersToolFilter `json:"tool_filter,omitempty"`
	// ProviderId - Provider added to the integration.
	ProviderId string `json:"provider_id"`
	// DeploymentId - Deployment the provider runs with.
	DeploymentId string `json:"deployment_id"`
	// ProviderVersionId - Provider version the deployment is pinned to. `null` while it follows the current version.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
	// AuthMethodId - Auth method the provider runs with. `null` when none is set.
	AuthMethodId *string `json:"auth_method_id,omitempty"`
	// AuthMethodKey - Key of the auth method the provider runs with. Unlike the ID, it stays the same across provider versions. `null` when none is set.
	AuthMethodKey *string `json:"auth_method_key,omitempty"`
	// AuthCredentialsId - Credentials the provider runs with. `null` when none are set.
	AuthCredentialsId *string                                  `json:"auth_credentials_id,omitempty"`
	Config            *IntegrationsCreateOutputProvidersConfig `json:"config,omitempty"`
	// Callbacks - Provider callback state for this integration provider
	Callbacks IntegrationsCreateOutputProvidersCallbacks `json:"callbacks"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// IntegrationsCreateOutput represents the integrations create output type.
type IntegrationsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the integration.
	Status string `json:"status"`
	// Slug - URL-safe name, unique across Metorial.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// IsIsolated - `true` when the integration is reserved for one connector and can’t be added to another.
	IsIsolated bool `json:"is_isolated"`
	// Configuration - Which settings integration instances may customize.
	Configuration IntegrationsCreateOutputConfiguration `json:"configuration"`
	// Implementation - What this integration is built on. `null` for a standalone integration.
	Implementation *IntegrationsCreateOutputImplementation `json:"implementation,omitempty"`
	// Provider - The only provider in this integration. `null` when it has none or several.
	Provider *IntegrationsCreateOutputProvider `json:"provider,omitempty"`
	// Providers - Providers in this integration, with the deployment, credentials, and tool filters each runs with.
	Providers []IntegrationsCreateOutputProviders `json:"providers"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapIntegrationsCreateOutputFromJSON deserializes JSON data into a IntegrationsCreateOutput.
func MapIntegrationsCreateOutputFromJSON(data []byte) (*IntegrationsCreateOutput, error) {
	var v IntegrationsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsCreateOutputToJSON serializes a IntegrationsCreateOutput to JSON.
func MapIntegrationsCreateOutputToJSON(v *IntegrationsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsCreateBodyProvider - Provider to add. A deployment for it is created too, and archived with the integration unless something else uses it.
type IntegrationsCreateBodyProvider struct {
	// ProviderId - ID or slug of the provider to add.
	ProviderId string `json:"provider_id"`
	// ProviderVersionId - Provider version to pin. `null` follows the current version, which is also the default on create.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
	// ProviderAuthMethodId - ID or key of the auth method the provider runs with. `null` picks one that fits, which is also the default on create.
	ProviderAuthMethodId *string `json:"provider_auth_method_id,omitempty"`
	// ProviderAuthCredentialsId - Credentials the provider runs with. `null` uses the default ones, if there are any.
	ProviderAuthCredentialsId *string `json:"provider_auth_credentials_id,omitempty"`
	// ProviderConfigId - Provider config the provider runs with. `null` clears it.
	ProviderConfigId *string `json:"provider_config_id,omitempty"`
	// ToolFilters - Limits which tools the provider can call. Omitted allows all tools.
	ToolFilters *any `json:"tool_filters,omitempty"`
}

// IntegrationsCreateBody represents the integrations create body type.
type IntegrationsCreateBody struct {
	// Name - Display name for the integration.
	Name string `json:"name"`
	// IsIsolated - Reserves the integration for one connector. Adding it to a second connector fails. Defaults to `false`.
	IsIsolated *bool `json:"is_isolated,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the integration.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// UseIntegrationNameInToolNames - Names session providers after the integration instead of the provider. `null` uses the default.
	UseIntegrationNameInToolNames *nullable.Nullable[bool] `json:"use_integration_name_in_tool_names,omitempty"`
	// CanAttachCustomToolFilters - Lets integration instances attach their own tool filters.
	CanAttachCustomToolFilters *bool `json:"can_attach_custom_tool_filters,omitempty"`
	// CanAttachCustomProviderConfig - Lets integration instances use their own provider configs.
	CanAttachCustomProviderConfig *bool `json:"can_attach_custom_provider_config,omitempty"`
	// CanOverrideToolFilters - Lets integration instances ignore the integration tool filters.
	CanOverrideToolFilters *bool `json:"can_override_tool_filters,omitempty"`
	// EnableCallbackTools - Reserved for callback event tools, which are currently unavailable. Has no effect.
	EnableCallbackTools *bool `json:"enable_callback_tools,omitempty"`
	// Provider - Provider to add. A deployment for it is created too, and archived with the integration unless something else uses it.
	Provider *IntegrationsCreateBodyProvider `json:"provider,omitempty"`
}

// MapIntegrationsCreateBodyFromJSON deserializes JSON data into a IntegrationsCreateBody.
func MapIntegrationsCreateBodyFromJSON(data []byte) (*IntegrationsCreateBody, error) {
	var v IntegrationsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsCreateBodyToJSON serializes a IntegrationsCreateBody to JSON.
func MapIntegrationsCreateBodyToJSON(v *IntegrationsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
