package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/credentialcoverage"
)

// ConnectorsCredentialCoverageEndpoint provides access to connector access summarizes who a connector reaches in your portals: how many consumers an audience covers and which groups lack a credential for a provider.
type ConnectorsCredentialCoverageEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsCredentialCoverageEndpoint creates a new ConnectorsCredentialCoverageEndpoint.
func NewConnectorsCredentialCoverageEndpoint(client *endpoint.Client) *ConnectorsCredentialCoverageEndpoint {
	return &ConnectorsCredentialCoverageEndpoint{client: client}
}

// ConnectorsCredentialCoverageEndpointListParams contains optional query parameters for List.
type ConnectorsCredentialCoverageEndpointListParams struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
}

// List returns a paginated list of consumer groups that can see the connector, with the providers the published flow asks them to connect and those they have no service account or personal connection for.
func (e *ConnectorsCredentialCoverageEndpoint) List(instanceId string, connectorId string, params *ConnectorsCredentialCoverageEndpointListParams) (*credentialcoverage.ConnectorsCredentialCoverageListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "credential-coverage"},
		Query: query,
	}
	var result credentialcoverage.ConnectorsCredentialCoverageListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
