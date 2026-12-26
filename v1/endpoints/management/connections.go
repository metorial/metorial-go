package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connections"
)

// ConnectionsEndpoint provides access to a connection holds the accounts one portal consumer connected for an integration. The consumer’s agents use these accounts to run the integration’s tools.
type ConnectionsEndpoint struct {
	client *endpoint.Client
}

// NewConnectionsEndpoint creates a new ConnectionsEndpoint.
func NewConnectionsEndpoint(client *endpoint.Client) *ConnectionsEndpoint {
	return &ConnectionsEndpoint{client: client}
}

// ConnectionsEndpointListParams contains optional query parameters for List.
type ConnectionsEndpointListParams struct {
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
	// Status - Only return connections with one of these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
	// IntegrationId - Only return connections to one of these integrations.
	IntegrationId *any `json:"integration_id,omitempty"`
	// PortalId - Only return connections made in one of these portals.
	PortalId *any `json:"portal_id,omitempty"`
	// ConsumerId - Only return connections of one of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// ConsumerProfileId - Only return connections of one of these consumer profiles.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerGroupId - Only return connections of consumers in one of these consumer groups.
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// AccountType - Only return connections with at least one account of one of these types.
	AccountType *any `json:"account_type,omitempty"`
	// NeedsReauth - `true` returns only connections with an account whose credentials stopped working. `false` returns only connections without one.
	NeedsReauth *bool `json:"needs_reauth,omitempty"`
	// Search - Search by consumer name or email, account label, or connected profile email or name.
	Search *string `json:"search,omitempty"`
}

// List returns a paginated list of connections across all consumers, portals and integrations.
func (e *ConnectionsEndpoint) List(instanceId string, params *ConnectionsEndpointListParams) (*connections.ConnectionsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connections"},
		Query: query,
	}
	var result connections.ConnectionsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a connection, including archived ones.
func (e *ConnectionsEndpoint) Get(instanceId string, connectionId string) (*connections.ConnectionsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connections", connectionId},
	}
	var result connections.ConnectionsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete archives a connection and all of its accounts, and removes the accounts from the consumer’s agents. The consumer can connect the integration again.
func (e *ConnectionsEndpoint) Delete(instanceId string, connectionId string) (*connections.ConnectionsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connections", connectionId},
	}
	var result connections.ConnectionsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
