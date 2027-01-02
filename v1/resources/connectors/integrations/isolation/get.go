package isolation

import (
	"encoding/json"
)

// ConnectorsIntegrationsIsolationGetOutputSharedWith represents the connectors integrations isolation get output shared with type.
type ConnectorsIntegrationsIsolationGetOutputSharedWith struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsIntegrationsIsolationGetOutput represents the connectors integrations isolation get output type.
type ConnectorsIntegrationsIsolationGetOutput struct {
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
	SharedWith []ConnectorsIntegrationsIsolationGetOutputSharedWith `json:"shared_with"`
}

// MapConnectorsIntegrationsIsolationGetOutputFromJSON deserializes JSON data into a ConnectorsIntegrationsIsolationGetOutput.
func MapConnectorsIntegrationsIsolationGetOutputFromJSON(data []byte) (*ConnectorsIntegrationsIsolationGetOutput, error) {
	var v ConnectorsIntegrationsIsolationGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsIntegrationsIsolationGetOutputToJSON serializes a ConnectorsIntegrationsIsolationGetOutput to JSON.
func MapConnectorsIntegrationsIsolationGetOutputToJSON(v *ConnectorsIntegrationsIsolationGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
