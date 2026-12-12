package connector

import (
	"encoding/json"
	"time"
)

// IntegrationsConnectorGetOutput represents the integrations connector get output type.
type IntegrationsConnectorGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration these consumer settings belong to.
	IntegrationId string `json:"integration_id"`
	// Status - `archived` once the integration is deleted.
	Status string `json:"status"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they can only use service accounts.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapIntegrationsConnectorGetOutputFromJSON deserializes JSON data into a IntegrationsConnectorGetOutput.
func MapIntegrationsConnectorGetOutputFromJSON(data []byte) (*IntegrationsConnectorGetOutput, error) {
	var v IntegrationsConnectorGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorGetOutputToJSON serializes a IntegrationsConnectorGetOutput to JSON.
func MapIntegrationsConnectorGetOutputToJSON(v *IntegrationsConnectorGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
