package catalog

import (
	"encoding/json"
)

// ConnectorsFlowCatalogGetOutputIntegrationProvidersToolsAnnotations - Behaviour hints, used by annotation filters.
type ConnectorsFlowCatalogGetOutputIntegrationProvidersToolsAnnotations struct {
	// ReadOnly - Tool only reads data. `null` when unknown.
	ReadOnly *bool `json:"read_only,omitempty"`
	// Destructive - Tool may delete or overwrite data. `null` when unknown.
	Destructive *bool `json:"destructive,omitempty"`
	// Idempotent - Repeating the call has no further effect. `null` when unknown.
	Idempotent *bool `json:"idempotent,omitempty"`
	// OpenWorld - Tool talks to systems outside the provider. `null` when unknown.
	OpenWorld *bool `json:"open_world,omitempty"`
}

// ConnectorsFlowCatalogGetOutputIntegrationProvidersTools represents the connectors flow catalog get output integration providers tools type.
type ConnectorsFlowCatalogGetOutputIntegrationProvidersTools struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Key - Stable key of the tool, prompt or resource template.
	Key string `json:"key"`
	// ExposedName - Name agents call it by unless a Provider block renames it. Differs from `key` for tools and prompts of remote MCP servers, which keep the server’s own name.
	ExposedName string `json:"exposed_name"`
	// Kind - Whether this is a tool, a prompt or a resource template.
	Kind string `json:"kind"`
	// Name - Display name. `null` when the provider sets none.
	Name *string `json:"name,omitempty"`
	// Description - Description from the provider. `null` when it has none.
	Description *string `json:"description,omitempty"`
	// Categories - Categories the provider assigns, used by category filters.
	Categories []string `json:"categories"`
	// Annotations - Behaviour hints, used by annotation filters.
	Annotations ConnectorsFlowCatalogGetOutputIntegrationProvidersToolsAnnotations `json:"annotations"`
}

// ConnectorsFlowCatalogGetOutputIntegrationProviders represents the connectors flow catalog get output integration providers type.
type ConnectorsFlowCatalogGetOutputIntegrationProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationProviderId - Integration provider a Provider block can point at.
	IntegrationProviderId string `json:"integration_provider_id"`
	// IntegrationId - Integration the integration provider belongs to.
	IntegrationId string `json:"integration_id"`
	// IntegrationName - Name of the integration the integration provider belongs to.
	IntegrationName string `json:"integration_name"`
	// Name - Display name of the integration provider. Suffixed with the integration’s name when two of the connector’s integrations use the same name.
	Name string `json:"name"`
	// Status - `archived` integration providers stay listed so flows that still use them report a problem.
	Status string `json:"status"`
	// Tools - Tools, prompts and resource templates the flow can select from.
	Tools []ConnectorsFlowCatalogGetOutputIntegrationProvidersTools `json:"tools"`
}

// ConnectorsFlowCatalogGetOutput represents the connectors flow catalog get output type.
type ConnectorsFlowCatalogGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// IntegrationProviders - Integration providers of the connector’s integrations, in member order, with what the flow can select from each. Live problems in an editor match the server when compiled against this list.
	IntegrationProviders []ConnectorsFlowCatalogGetOutputIntegrationProviders `json:"integration_providers"`
}

// MapConnectorsFlowCatalogGetOutputFromJSON deserializes JSON data into a ConnectorsFlowCatalogGetOutput.
func MapConnectorsFlowCatalogGetOutputFromJSON(data []byte) (*ConnectorsFlowCatalogGetOutput, error) {
	var v ConnectorsFlowCatalogGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCatalogGetOutputToJSON serializes a ConnectorsFlowCatalogGetOutput to JSON.
func MapConnectorsFlowCatalogGetOutputToJSON(v *ConnectorsFlowCatalogGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
