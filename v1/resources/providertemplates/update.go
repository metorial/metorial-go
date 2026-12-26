package providertemplates

import (
	"encoding/json"
	"time"
)

// ProviderTemplatesUpdateOutput represents the provider templates update output type.
type ProviderTemplatesUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the template.
	Status string `json:"status"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// IntegrationId - First integration of this connector. See `integration_ids` for every integration it includes.
	IntegrationId *string `json:"integration_id,omitempty"`
	// IntegrationIds - Every integration this connector includes, in order.
	IntegrationIds []string `json:"integration_ids"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they use the template’s service accounts instead.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapProviderTemplatesUpdateOutputFromJSON deserializes JSON data into a ProviderTemplatesUpdateOutput.
func MapProviderTemplatesUpdateOutputFromJSON(data []byte) (*ProviderTemplatesUpdateOutput, error) {
	var v ProviderTemplatesUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderTemplatesUpdateOutputToJSON serializes a ProviderTemplatesUpdateOutput to JSON.
func MapProviderTemplatesUpdateOutputToJSON(v *ProviderTemplatesUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderTemplatesUpdateBody represents the provider templates update body type.
type ProviderTemplatesUpdateBody struct {
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the record.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// AllowPersonalConnections - When `false`, consumers can no longer connect their own accounts and use the default service account instead. Requires a default service account. Existing personal accounts keep working.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
}

// MapProviderTemplatesUpdateBodyFromJSON deserializes JSON data into a ProviderTemplatesUpdateBody.
func MapProviderTemplatesUpdateBodyFromJSON(data []byte) (*ProviderTemplatesUpdateBody, error) {
	var v ProviderTemplatesUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderTemplatesUpdateBodyToJSON serializes a ProviderTemplatesUpdateBody to JSON.
func MapProviderTemplatesUpdateBodyToJSON(v *ProviderTemplatesUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
