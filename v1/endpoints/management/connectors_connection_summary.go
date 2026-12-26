package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/connectionsummary"
)

// ConnectorsConnectionSummaryEndpoint provides access to a connector is what you offer consumers: one or more integrations, who can use them, and the flow that shapes their tools. Accounts belong to integrations, so a consumer connects once and every connector that includes the integration uses that account.
type ConnectorsConnectionSummaryEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsConnectionSummaryEndpoint creates a new ConnectorsConnectionSummaryEndpoint.
func NewConnectorsConnectionSummaryEndpoint(client *endpoint.Client) *ConnectorsConnectionSummaryEndpoint {
	return &ConnectorsConnectionSummaryEndpoint{client: client}
}

// Get retrieves how many consumer profiles the connector gives tools, with the connections, accounts and service accounts of each of its integrations. Dashboard only.
func (e *ConnectorsConnectionSummaryEndpoint) Get(instanceId string, connectorId string) (*connectionsummary.ConnectorsConnectionSummaryGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "connection-summary"},
	}
	var result connectionsummary.ConnectorsConnectionSummaryGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
