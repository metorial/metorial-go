package providertemplates

import (
	"encoding/json"
	"time"
)

// ProviderTemplatesDeleteOutput represents the provider templates delete output type.
type ProviderTemplatesDeleteOutput struct {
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

// MapProviderTemplatesDeleteOutputFromJSON deserializes JSON data into a ProviderTemplatesDeleteOutput.
func MapProviderTemplatesDeleteOutputFromJSON(data []byte) (*ProviderTemplatesDeleteOutput, error) {
	var v ProviderTemplatesDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderTemplatesDeleteOutputToJSON serializes a ProviderTemplatesDeleteOutput to JSON.
func MapProviderTemplatesDeleteOutputToJSON(v *ProviderTemplatesDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
