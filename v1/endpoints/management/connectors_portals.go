package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/portals"
)

// ConnectorsPortalsEndpoint provides access to a connector is what you offer consumers: one or more integrations, who can use them, and the flow that shapes their tools. Accounts belong to integrations, so a consumer connects once and every connector that includes the integration uses that account.
type ConnectorsPortalsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsPortalsEndpoint creates a new ConnectorsPortalsEndpoint.
func NewConnectorsPortalsEndpoint(client *endpoint.Client) *ConnectorsPortalsEndpoint {
	return &ConnectorsPortalsEndpoint{client: client}
}

// ConnectorsPortalsEndpointListParams contains optional query parameters for List.
type ConnectorsPortalsEndpointListParams struct {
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

// List returns a paginated list of the portals the connector is listed in, with the access rules and connection count of each.
func (e *ConnectorsPortalsEndpoint) List(instanceId string, connectorId string, params *ConnectorsPortalsEndpointListParams) (*portals.ConnectorsPortalsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "portals"},
		Query: query,
	}
	var result portals.ConnectorsPortalsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
