package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/catalog"
)

// ConnectorsFlowCatalogEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowCatalogEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowCatalogEndpoint creates a new ConnectorsFlowCatalogEndpoint.
func NewConnectorsFlowCatalogEndpoint(client *endpoint.Client) *ConnectorsFlowCatalogEndpoint {
	return &ConnectorsFlowCatalogEndpoint{client: client}
}

// Get retrieves the integration providers of the connector’s integrations a flow can use, with the tools, prompts and resource templates each one offers. Flows are compiled against this list.
func (e *ConnectorsFlowCatalogEndpoint) Get(instanceId string, connectorId string) (*catalog.ConnectorsFlowCatalogGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "catalog"},
	}
	var result catalog.ConnectorsFlowCatalogGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
