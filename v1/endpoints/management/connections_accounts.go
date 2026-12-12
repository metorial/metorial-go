package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connections/accounts"
)

// ConnectionsAccountsEndpoint provides access to a connection holds the accounts one portal consumer connected for an integration. The consumer’s agents use these accounts to run the integration’s tools.
type ConnectionsAccountsEndpoint struct {
	client *endpoint.Client
}

// NewConnectionsAccountsEndpoint creates a new ConnectionsAccountsEndpoint.
func NewConnectionsAccountsEndpoint(client *endpoint.Client) *ConnectionsAccountsEndpoint {
	return &ConnectionsAccountsEndpoint{client: client}
}

// Delete archives a connection account and removes it from the consumer’s agents. Its credentials are revoked once no other account uses them.
func (e *ConnectionsAccountsEndpoint) Delete(instanceId string, connectionId string, accountId string) (*accounts.ConnectionsAccountsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connections", connectionId, "accounts", accountId},
	}
	var result accounts.ConnectionsAccountsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
