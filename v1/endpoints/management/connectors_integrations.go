package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/integrations"
)

// ConnectorsIntegrationsEndpoint provides access to a connector is what you offer consumers: one or more integrations, who can use them, and the flow that shapes their tools. Accounts belong to integrations, so a consumer connects once and every connector that includes the integration uses that account.
type ConnectorsIntegrationsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsIntegrationsEndpoint creates a new ConnectorsIntegrationsEndpoint.
func NewConnectorsIntegrationsEndpoint(client *endpoint.Client) *ConnectorsIntegrationsEndpoint {
	return &ConnectorsIntegrationsEndpoint{client: client}
}

// ConnectorsIntegrationsEndpointSetBody contains the request body for Set.
type ConnectorsIntegrationsEndpointSetBody struct {
	// IntegrationIds - Integrations the connector includes, in order, from 1 to 20. The first is the connector’s `integration_id`. More than one fails with a 403 unless connectors with several integrations are enabled for the instance.
	IntegrationIds []string `json:"integration_ids"`
}

// Set replaces the integrations a connector includes. Consumers keep their accounts: accounts belong to integrations, and those of a removed integration stay usable by other connectors that include it.
func (e *ConnectorsIntegrationsEndpoint) Set(instanceId string, connectorId string, body *ConnectorsIntegrationsEndpointSetBody) (*integrations.ConnectorsIntegrationsSetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "integrations"},
		Body: body,
	}
	var result integrations.ConnectorsIntegrationsSetOutput
	if err := e.client.Put(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
