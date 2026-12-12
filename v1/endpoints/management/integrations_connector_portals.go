package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/integrations/connector/portals"
)

// IntegrationsConnectorPortalsEndpoint provides access to an integration connector holds the settings and usage of an integration that consumers connect to through portals. It exists once the integration is offered in a portal or its settings are changed.
type IntegrationsConnectorPortalsEndpoint struct {
	client *endpoint.Client
}

// NewIntegrationsConnectorPortalsEndpoint creates a new IntegrationsConnectorPortalsEndpoint.
func NewIntegrationsConnectorPortalsEndpoint(client *endpoint.Client) *IntegrationsConnectorPortalsEndpoint {
	return &IntegrationsConnectorPortalsEndpoint{client: client}
}

// IntegrationsConnectorPortalsEndpointListParams contains optional query parameters for List.
type IntegrationsConnectorPortalsEndpointListParams struct {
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

// List returns a paginated list of the portals the integration is listed in, with the access rules and connection count of each. Empty while the integration has no connector.
func (e *IntegrationsConnectorPortalsEndpoint) List(instanceId string, integrationId string, params *IntegrationsConnectorPortalsEndpointListParams) (*portals.IntegrationsConnectorPortalsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "integrations", integrationId, "connector", "portals"},
		Query: query,
	}
	var result portals.IntegrationsConnectorPortalsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
