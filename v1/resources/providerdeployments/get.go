package providerdeployments

import (
	"encoding/json"
	"time"
)

// ProviderDeploymentsGetOutputToolFilter represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ProviderDeploymentsGetOutputToolFilter struct {
	Type                *string `json:"type,omitempty"`
	IgnoreParentFilters *bool   `json:"ignore_parent_filters,omitempty"`
	Filters             *[]any  `json:"filters,omitempty"`
}

// ProviderDeploymentsGetOutputHealth - Result of the latest health check. `null` until a check has run.
type ProviderDeploymentsGetOutputHealth struct {
	// Status - `degraded` when the provider responds but with problems. `unsupported` when the provider cannot be checked.
	Status string `json:"status"`
	// CheckedAt - When the latest health check ran.
	CheckedAt *time.Time `json:"checked_at,omitempty"`
}

// ProviderDeploymentsGetOutputLockedVersion represents the provider deployments get output locked version type.
type ProviderDeploymentsGetOutputLockedVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Version - Release label for the version.
	Version string `json:"version"`
	// ProviderId - Provider this version belongs to.
	ProviderId string `json:"provider_id"`
	// IsCurrent - The version deployments follow unless locked to another.
	IsCurrent bool `json:"is_current"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// SpecificationId - Specification this version belongs to.
	SpecificationId *string `json:"specification_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// ProviderDeploymentsGetOutputDefaultConfig represents the provider deployments get output default config type.
type ProviderDeploymentsGetOutputDefaultConfig struct {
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

// ProviderDeploymentsGetOutput represents the provider deployments get output type.
type ProviderDeploymentsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - Archived once the deployment is archived. Archived deployments stay listable.
	Status string `json:"status"`
	// IsDefault - Used when a request doesn't name a deployment.
	IsDefault bool `json:"is_default"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// ToolFilter - Tool filter configuration
	ToolFilter ProviderDeploymentsGetOutputToolFilter `json:"tool_filter"`
	// ProviderId - Provider this deployment belongs to.
	ProviderId string `json:"provider_id"`
	// HealthChecksEnabled - When `false`, Metorial never checks this deployment, and running a health check is rejected.
	HealthChecksEnabled bool `json:"health_checks_enabled"`
	// Health - Result of the latest health check. `null` until a check has run.
	Health        *ProviderDeploymentsGetOutputHealth        `json:"health,omitempty"`
	LockedVersion *ProviderDeploymentsGetOutputLockedVersion `json:"locked_version,omitempty"`
	DefaultConfig *ProviderDeploymentsGetOutputDefaultConfig `json:"default_config,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapProviderDeploymentsGetOutputFromJSON deserializes JSON data into a ProviderDeploymentsGetOutput.
func MapProviderDeploymentsGetOutputFromJSON(data []byte) (*ProviderDeploymentsGetOutput, error) {
	var v ProviderDeploymentsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsGetOutputToJSON serializes a ProviderDeploymentsGetOutput to JSON.
func MapProviderDeploymentsGetOutputToJSON(v *ProviderDeploymentsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
