package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/integrations/isolation"
)

// ConnectorsIntegrationsIsolationEndpoint provides access to a connector is what you offer consumers: one or more integrations, who can use them, and the flow that shapes their tools. Accounts belong to integrations, so a consumer connects once and every connector that includes the integration uses that account.
type ConnectorsIntegrationsIsolationEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsIntegrationsIsolationEndpoint creates a new ConnectorsIntegrationsIsolationEndpoint.
func NewConnectorsIntegrationsIsolationEndpoint(client *endpoint.Client) *ConnectorsIntegrationsIsolationEndpoint {
	return &ConnectorsIntegrationsIsolationEndpoint{client: client}
}

// ConnectorsIntegrationsIsolationEndpointUpdateBody contains the request body for Update.
type ConnectorsIntegrationsIsolationEndpointUpdateBody struct {
	// IsIsolated - `true` gives the connector its own settings and accounts for the integration. `false` returns it to a shared integration with the same providers, if one exists.
	IsIsolated bool `json:"is_isolated"`
}

// Get retrieves whether a connector shares one of its integrations, and with which other connectors.
func (e *ConnectorsIntegrationsIsolationEndpoint) Get(instanceId string, connectorId string, integrationId string) (*isolation.ConnectorsIntegrationsIsolationGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "integrations", integrationId, "isolation"},
	}
	var result isolation.ConnectorsIntegrationsIsolationGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update isolates one of a connector’s integrations, or shares it again. If other connectors use the integration, isolating replaces it with a copy that has no accounts. Sharing again archives the copy. Other connectors aren’t changed.
func (e *ConnectorsIntegrationsIsolationEndpoint) Update(instanceId string, connectorId string, integrationId string, body *ConnectorsIntegrationsIsolationEndpointUpdateBody) (*isolation.ConnectorsIntegrationsIsolationUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "integrations", integrationId, "isolation"},
		Body: body,
	}
	var result isolation.ConnectorsIntegrationsIsolationUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
