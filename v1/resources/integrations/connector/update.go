package connector

import (
	"encoding/json"
	"time"
)

// IntegrationsConnectorUpdateOutput represents the integrations connector update output type.
type IntegrationsConnectorUpdateOutput struct {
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

// MapIntegrationsConnectorUpdateOutputFromJSON deserializes JSON data into a IntegrationsConnectorUpdateOutput.
func MapIntegrationsConnectorUpdateOutputFromJSON(data []byte) (*IntegrationsConnectorUpdateOutput, error) {
	var v IntegrationsConnectorUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorUpdateOutputToJSON serializes a IntegrationsConnectorUpdateOutput to JSON.
func MapIntegrationsConnectorUpdateOutputToJSON(v *IntegrationsConnectorUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsConnectorUpdateBody represents the integrations connector update body type.
type IntegrationsConnectorUpdateBody struct {
	// AllowPersonalConnections - When `false`, consumers can only use service accounts. Turning it off requires an active default service account available to everyone.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
}

// MapIntegrationsConnectorUpdateBodyFromJSON deserializes JSON data into a IntegrationsConnectorUpdateBody.
func MapIntegrationsConnectorUpdateBodyFromJSON(data []byte) (*IntegrationsConnectorUpdateBody, error) {
	var v IntegrationsConnectorUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorUpdateBodyToJSON serializes a IntegrationsConnectorUpdateBody to JSON.
func MapIntegrationsConnectorUpdateBodyToJSON(v *IntegrationsConnectorUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
