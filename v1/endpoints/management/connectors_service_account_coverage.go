package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/serviceaccountcoverage"
)

// ConnectorsServiceAccountCoverageEndpoint provides access to connector access summarizes who a connector reaches in your portals: how many consumers an audience covers and which groups lack a credential for a provider.
type ConnectorsServiceAccountCoverageEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsServiceAccountCoverageEndpoint creates a new ConnectorsServiceAccountCoverageEndpoint.
func NewConnectorsServiceAccountCoverageEndpoint(client *endpoint.Client) *ConnectorsServiceAccountCoverageEndpoint {
	return &ConnectorsServiceAccountCoverageEndpoint{client: client}
}

// ConnectorsServiceAccountCoverageEndpointListParams contains optional query parameters for List.
type ConnectorsServiceAccountCoverageEndpointListParams struct {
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

// List returns a paginated list of active service accounts with the providers the published flow gives the consumer groups that can use them, and those the service account has no credentials for.
func (e *ConnectorsServiceAccountCoverageEndpoint) List(instanceId string, connectorId string, params *ConnectorsServiceAccountCoverageEndpointListParams) (*serviceaccountcoverage.ConnectorsServiceAccountCoverageListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "service-account-coverage"},
		Query: query,
	}
	var result serviceaccountcoverage.ConnectorsServiceAccountCoverageListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
