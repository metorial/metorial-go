package serviceaccounts

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsAddProviderOutputAccessOwnerOrganizationMember - Organization member associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// IntegrationsServiceAccountsAddProviderOutputAccessOwnerConsumer - Consumer and profile associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputAccessOwner - The actor that owns this resource, if any.
type IntegrationsServiceAccountsAddProviderOutputAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *IntegrationsServiceAccountsAddProviderOutputAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *IntegrationsServiceAccountsAddProviderOutputAccessOwnerConsumer `json:"consumer,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputAccess - Resource ownership and access settings.
type IntegrationsServiceAccountsAddProviderOutputAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *IntegrationsServiceAccountsAddProviderOutputAccessOwner `json:"owner,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByOrganizationMember - Organization member associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByConsumer - Consumer and profile associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedBy - Who set up the instance. `null` when it was created with an API key or by the system.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedBy struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedByConsumer `json:"consumer,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerOrganizationMember - Organization member associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerOrganizationMember struct {
	// Id - Identifier of the organization member who owns the resource.
	Id string `json:"id"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerConsumer - Consumer and profile associated with this owner.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerConsumer struct {
	// Id - Identifier of the owning consumer.
	Id string `json:"id"`
	// ProfileId - Identifier of the owning consumer profile.
	ProfileId string `json:"profile_id"`
	// PortalId - Identifier of the consumer profile’s portal, if any.
	PortalId *string `json:"portal_id,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwner - The actor that owns this resource, if any.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwner struct {
	// Type - Type of the owning actor.
	Type string `json:"type"`
	// Name - Display name of the owning actor.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the owning actor, if available.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address of the owning actor, if available.
	Email *string `json:"email,omitempty"`
	// OrganizationMember - Organization member associated with this owner.
	OrganizationMember *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerOrganizationMember `json:"organization_member,omitempty"`
	// Consumer - Consumer and profile associated with this owner.
	Consumer *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwnerConsumer `json:"consumer,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccess - Resource ownership and access settings.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccess struct {
	// Source - Integration resource source, or null when the resource is not from Explorer.
	Source *string `json:"source,omitempty"`
	// Type - Whether usage is public or locked to the owner under the project ownership rules.
	Type string `json:"type"`
	// Visibility - Whether visibility is unrestricted or limited to the owner under the project ownership rules.
	Visibility string `json:"visibility"`
	// Owner - The actor that owns this resource, if any.
	Owner *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccessOwner `json:"owner,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceImplementation - What backs this instance. `null` for a standalone instance.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceImplementation struct {
	// Type - Which kind of backing this is.
	Type string `json:"type"`
	// MagicMcpServerId - Magic MCP server backing this instance.
	MagicMcpServerId string `json:"magic_mcp_server_id"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProvider represents the integrations service accounts add provider output integration instance providers provider type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProvider struct {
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

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderProviderVersion - Version this snapshot was taken from.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderProviderVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Index - Position of this version, starting at 0.
	Index float64 `json:"index"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderConfig represents the integrations service accounts add provider output integration instance providers integration provider config type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderConfig struct {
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

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProvider represents the integrations service accounts add provider output integration instance providers integration provider type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProvider struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ProviderVersion - Version this snapshot was taken from.
	ProviderVersion IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderProviderVersion `json:"provider_version"`
	// Status - `archived` once you archive the integration provider.
	Status string `json:"status"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ToolFilter - Tool filter configuration
	ToolFilter *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderToolFilter `json:"tool_filter,omitempty"`
	// ProviderId - Provider this snapshot was taken from.
	ProviderId string `json:"provider_id"`
	// DeploymentId - Deployment this snapshot was taken from.
	DeploymentId string `json:"deployment_id"`
	// AuthMethodId - Auth method at snapshot time. `null` when none was set.
	AuthMethodId *string `json:"auth_method_id,omitempty"`
	// AuthCredentialsId - Credentials at snapshot time. `null` when none were set.
	AuthCredentialsId *string                                                                                            `json:"auth_credentials_id,omitempty"`
	Config            *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProviderConfig `json:"config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersConfig represents the integrations service accounts add provider output integration instance providers config type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersConfig struct {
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

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersAuthConfig represents the integrations service accounts add provider output integration instance providers auth config type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersAuthConfig struct {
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

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProfile - External account the current auth config belongs to. `null` when the entry has no auth config.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProfile struct {
	// Status - `pending` while the account is still being looked up. `unsupported` when the provider exposes no account details, as with API keys. `null` until the account has been checked.
	Status *string `json:"status,omitempty"`
	// Uid - Stable ID of the external account at the provider. Stays the same when the email or name changes.
	Uid *string `json:"uid,omitempty"`
	// Email - Email address of the external account, if the provider shares it.
	Email *string `json:"email,omitempty"`
	// Name - Display name of the external account, if the provider shares it.
	Name *string `json:"name,omitempty"`
	// ImageUrl - Avatar image URL of the external account, if the provider shares it.
	ImageUrl *string `json:"image_url,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProviders represents the integrations service accounts add provider output integration instance providers type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once the entry is archived.
	Status string `json:"status"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// IntegrationId - Integration the instance belongs to.
	IntegrationId string `json:"integration_id"`
	// IntegrationInstanceId - Integration instance this entry belongs to.
	IntegrationInstanceId string `json:"integration_instance_id"`
	// ToolFilter - Tool filter configuration
	ToolFilter *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersToolFilter `json:"tool_filter,omitempty"`
	// IsOverrideToolFilter - Replaces the integration tool filters instead of combining with them.
	IsOverrideToolFilter bool                                                                                        `json:"is_override_tool_filter"`
	Provider             IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProvider            `json:"provider"`
	IntegrationProvider  IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersIntegrationProvider `json:"integration_provider"`
	Config               *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersConfig             `json:"config,omitempty"`
	AuthConfig           *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersAuthConfig         `json:"auth_config,omitempty"`
	// Profile - External account the current auth config belongs to. `null` when the entry has no auth config.
	Profile *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProvidersProfile `json:"profile,omitempty"`
	// CallbackInstanceId - The active callback instance registered for this integration instance provider, if its integration provider has callbacks enabled.
	CallbackInstanceId *string `json:"callback_instance_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutputIntegrationInstance represents the integrations service accounts add provider output integration instance type.
type IntegrationsServiceAccountsAddProviderOutputIntegrationInstance struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `draft` when created. `archived` once you archive the instance.
	Status string `json:"status"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// IntegrationId - Integration this instance belongs to.
	IntegrationId string `json:"integration_id"`
	// Purpose - What the instance is used for. `standard` for instances you create. `consumer_connection` for a portal user’s own connection. `service_account` for a shared account that portal users connect through. `magic_mcp_backing` and `adapter_backing` for hidden instances behind a magic MCP server or an adapter.
	Purpose string `json:"purpose"`
	// Origin - Where the instance was created. `null` for instances created before this was recorded.
	Origin *string `json:"origin,omitempty"`
	// CreatedBy - Who set up the instance. `null` when it was created with an API key or by the system.
	CreatedBy *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceCreatedBy `json:"created_by,omitempty"`
	// IdentityActorId - Identity actor the instance connects as. `null` when none is set.
	IdentityActorId *string `json:"identity_actor_id,omitempty"`
	// IdentityId - Identity the instance connects as. `null` when none is set.
	IdentityId *string `json:"identity_id,omitempty"`
	// Access - Resource ownership and access settings.
	Access IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceAccess `json:"access"`
	// Implementation - What backs this instance. `null` for a standalone instance.
	Implementation *IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceImplementation `json:"implementation,omitempty"`
	// Providers - Providers set up on this instance.
	Providers []IntegrationsServiceAccountsAddProviderOutputIntegrationInstanceProviders `json:"providers"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	// LastUsedAt - When a session last sent a message through the instance, accurate to about 10 minutes. `null` if it has not been used.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// IntegrationsServiceAccountsAddProviderOutput represents the integrations service accounts add provider output type.
type IntegrationsServiceAccountsAddProviderOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `pending` until every provider is configured. `successful` once every provider is configured. `expired` past `expires_at` without completion.
	Status string `json:"status"`
	// Url - Hosted setup page URL.
	Url string `json:"url"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// Configuration - Configuration for the setup flow. `null` when none was set.
	Configuration *map[string]any `json:"configuration,omitempty"`
	// RedirectUrl - Where to send the user once setup completes. `null` when none was given.
	RedirectUrl *string `json:"redirect_url,omitempty"`
	// IntegrationId - Integration being set up.
	IntegrationId string `json:"integration_id"`
	// Access - Resource ownership and access settings.
	Access              IntegrationsServiceAccountsAddProviderOutputAccess              `json:"access"`
	IntegrationInstance IntegrationsServiceAccountsAddProviderOutputIntegrationInstance `json:"integration_instance"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ExpiresAt - When the session expires. Past this time the session reads as `expired`.
	ExpiresAt time.Time `json:"expires_at"`
}

// MapIntegrationsServiceAccountsAddProviderOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsAddProviderOutput.
func MapIntegrationsServiceAccountsAddProviderOutputFromJSON(data []byte) (*IntegrationsServiceAccountsAddProviderOutput, error) {
	var v IntegrationsServiceAccountsAddProviderOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsAddProviderOutputToJSON serializes a IntegrationsServiceAccountsAddProviderOutput to JSON.
func MapIntegrationsServiceAccountsAddProviderOutputToJSON(v *IntegrationsServiceAccountsAddProviderOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsAddProviderBody represents the integrations service accounts add provider body type.
type IntegrationsServiceAccountsAddProviderBody struct {
	// IntegrationProviderId - Integration provider to add to the service account.
	IntegrationProviderId string `json:"integration_provider_id"`
	// RedirectUrl - Where to send the user once setup completes.
	RedirectUrl *string `json:"redirect_url,omitempty"`
}

// MapIntegrationsServiceAccountsAddProviderBodyFromJSON deserializes JSON data into a IntegrationsServiceAccountsAddProviderBody.
func MapIntegrationsServiceAccountsAddProviderBodyFromJSON(data []byte) (*IntegrationsServiceAccountsAddProviderBody, error) {
	var v IntegrationsServiceAccountsAddProviderBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsAddProviderBodyToJSON serializes a IntegrationsServiceAccountsAddProviderBody to JSON.
func MapIntegrationsServiceAccountsAddProviderBodyToJSON(v *IntegrationsServiceAccountsAddProviderBody) ([]byte, error) {
	return json.Marshal(v)
}
