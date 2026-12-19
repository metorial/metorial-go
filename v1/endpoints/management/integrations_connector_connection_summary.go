package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/integrations/connector/connectionsummary"
)

// IntegrationsConnectorConnectionSummaryEndpoint provides access to an integration connector holds the settings and usage of an integration that consumers connect to through portals. It exists once the integration is offered in a portal or its settings are changed.
type IntegrationsConnectorConnectionSummaryEndpoint struct {
	client *endpoint.Client
}

// NewIntegrationsConnectorConnectionSummaryEndpoint creates a new IntegrationsConnectorConnectionSummaryEndpoint.
func NewIntegrationsConnectorConnectionSummaryEndpoint(client *endpoint.Client) *IntegrationsConnectorConnectionSummaryEndpoint {
	return &IntegrationsConnectorConnectionSummaryEndpoint{client: client}
}

// Get retrieves how consumers use an integration across all portals: active connections, their accounts, accounts needing reauthentication and active service accounts. Dashboard only.
func (e *IntegrationsConnectorConnectionSummaryEndpoint) Get(instanceId string, integrationId string) (*connectionsummary.IntegrationsConnectorConnectionSummaryGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "connector", "connection-summary"},
	}
	var result connectionsummary.IntegrationsConnectorConnectionSummaryGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
