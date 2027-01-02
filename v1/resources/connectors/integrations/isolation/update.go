package isolation

import (
	"encoding/json"
)

// ConnectorsIntegrationsIsolationUpdateOutputSharedWith represents the connectors integrations isolation update output shared with type.
type ConnectorsIntegrationsIsolationUpdateOutputSharedWith struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsIntegrationsIsolationUpdateOutput represents the connectors integrations isolation update output type.
type ConnectorsIntegrationsIsolationUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector that includes the integration.
	ConnectorId string `json:"connector_id"`
	// IntegrationId - Integration the connector includes. Changes when isolating or sharing replaces it.
	IntegrationId string `json:"integration_id"`
	// IsIsolated - `true` when only this connector uses the integration, so its settings, service accounts and connections aren’t shared.
	IsIsolated bool `json:"is_isolated"`
	// ChangeReplacesIntegration - `true` when changing `is_isolated` gives the connector another integration, so consumers have to connect again. `false` when the integration and its accounts stay.
	ChangeReplacesIntegration bool `json:"change_replaces_integration"`
	// SharedWith - Other active connectors that changes to the integration also affect. While isolated, the ones the connector would share with again.
	SharedWith []ConnectorsIntegrationsIsolationUpdateOutputSharedWith `json:"shared_with"`
}

// MapConnectorsIntegrationsIsolationUpdateOutputFromJSON deserializes JSON data into a ConnectorsIntegrationsIsolationUpdateOutput.
func MapConnectorsIntegrationsIsolationUpdateOutputFromJSON(data []byte) (*ConnectorsIntegrationsIsolationUpdateOutput, error) {
	var v ConnectorsIntegrationsIsolationUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsIntegrationsIsolationUpdateOutputToJSON serializes a ConnectorsIntegrationsIsolationUpdateOutput to JSON.
func MapConnectorsIntegrationsIsolationUpdateOutputToJSON(v *ConnectorsIntegrationsIsolationUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsIntegrationsIsolationUpdateBody represents the connectors integrations isolation update body type.
type ConnectorsIntegrationsIsolationUpdateBody struct {
	// IsIsolated - `true` gives the connector its own settings and accounts for the integration. `false` returns it to a shared integration with the same providers, if one exists.
	IsIsolated bool `json:"is_isolated"`
}

// MapConnectorsIntegrationsIsolationUpdateBodyFromJSON deserializes JSON data into a ConnectorsIntegrationsIsolationUpdateBody.
func MapConnectorsIntegrationsIsolationUpdateBodyFromJSON(data []byte) (*ConnectorsIntegrationsIsolationUpdateBody, error) {
	var v ConnectorsIntegrationsIsolationUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsIntegrationsIsolationUpdateBodyToJSON serializes a ConnectorsIntegrationsIsolationUpdateBody to JSON.
func MapConnectorsIntegrationsIsolationUpdateBodyToJSON(v *ConnectorsIntegrationsIsolationUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
