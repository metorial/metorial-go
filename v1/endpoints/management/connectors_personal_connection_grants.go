package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/personalconnectiongrants"
)

// ConnectorsPersonalConnectionGrantsEndpoint provides access to a personal connection grant lets a consumer group connect their own accounts to a connector’s integrations. Grants apply while the connector’s personal connection availability is `granted`.
type ConnectorsPersonalConnectionGrantsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsPersonalConnectionGrantsEndpoint creates a new ConnectorsPersonalConnectionGrantsEndpoint.
func NewConnectorsPersonalConnectionGrantsEndpoint(client *endpoint.Client) *ConnectorsPersonalConnectionGrantsEndpoint {
	return &ConnectorsPersonalConnectionGrantsEndpoint{client: client}
}

// ConnectorsPersonalConnectionGrantsEndpointListParams contains optional query parameters for List.
type ConnectorsPersonalConnectionGrantsEndpointListParams struct {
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

// ConnectorsPersonalConnectionGrantsEndpointCreateBody contains the request body for Create.
type ConnectorsPersonalConnectionGrantsEndpointCreateBody struct {
	// ConsumerGroupId - Consumer group to grant. Pass this or `consumer_profile_id`.
	ConsumerGroupId *string `json:"consumer_group_id,omitempty"`
	// ConsumerProfileId - Consumer to grant. Pass this or `consumer_group_id`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
}

// List returns a paginated list of a connector’s personal connection grants.
func (e *ConnectorsPersonalConnectionGrantsEndpoint) List(instanceId string, connectorId string, params *ConnectorsPersonalConnectionGrantsEndpointListParams) (*personalconnectiongrants.ConnectorsPersonalConnectionGrantsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "personal-connection-grants"},
		Query: query,
	}
	var result personalconnectiongrants.ConnectorsPersonalConnectionGrantsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a personal connection grant.
func (e *ConnectorsPersonalConnectionGrantsEndpoint) Get(instanceId string, connectorId string, grantId string) (*personalconnectiongrants.ConnectorsPersonalConnectionGrantsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "personal-connection-grants", grantId},
	}
	var result personalconnectiongrants.ConnectorsPersonalConnectionGrantsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create lets a consumer group, or a single consumer, connect their own accounts. Granting the same target again returns the existing grant.
func (e *ConnectorsPersonalConnectionGrantsEndpoint) Create(instanceId string, connectorId string, body *ConnectorsPersonalConnectionGrantsEndpointCreateBody) (*personalconnectiongrants.ConnectorsPersonalConnectionGrantsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "personal-connection-grants"},
		Body: body,
	}
	var result personalconnectiongrants.ConnectorsPersonalConnectionGrantsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes a personal connection grant. While availability is `granted`, members that only had it through this grant can no longer connect their own accounts.
func (e *ConnectorsPersonalConnectionGrantsEndpoint) Delete(instanceId string, connectorId string, grantId string) (*personalconnectiongrants.ConnectorsPersonalConnectionGrantsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "personal-connection-grants", grantId},
	}
	var result personalconnectiongrants.ConnectorsPersonalConnectionGrantsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
