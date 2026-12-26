package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/audiencegrants"
)

// ConnectorsAudienceGrantsEndpoint provides access to an audience grant puts a consumer group into an audience of a connector’s flow. Members get the providers and tools behind that audience’s Audience blocks.
type ConnectorsAudienceGrantsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsAudienceGrantsEndpoint creates a new ConnectorsAudienceGrantsEndpoint.
func NewConnectorsAudienceGrantsEndpoint(client *endpoint.Client) *ConnectorsAudienceGrantsEndpoint {
	return &ConnectorsAudienceGrantsEndpoint{client: client}
}

// ConnectorsAudienceGrantsEndpointListParams contains optional query parameters for List.
type ConnectorsAudienceGrantsEndpointListParams struct {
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
	// AudienceId - Only return grants for one of these audiences, at most 100.
	AudienceId *any `json:"audience_id,omitempty"`
}

// ConnectorsAudienceGrantsEndpointCreateBody contains the request body for Create.
type ConnectorsAudienceGrantsEndpointCreateBody struct {
	// AudienceId - Node ID of the Audience block in the connector’s flow.
	AudienceId string `json:"audience_id"`
	// ConsumerGroupId - Consumer group to grant.
	ConsumerGroupId string `json:"consumer_group_id"`
}

// List returns a paginated list of a connector’s audience grants.
func (e *ConnectorsAudienceGrantsEndpoint) List(instanceId string, connectorId string, params *ConnectorsAudienceGrantsEndpointListParams) (*audiencegrants.ConnectorsAudienceGrantsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "audience-grants"},
		Query: query,
	}
	var result audiencegrants.ConnectorsAudienceGrantsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves an audience grant.
func (e *ConnectorsAudienceGrantsEndpoint) Get(instanceId string, connectorId string, grantId string) (*audiencegrants.ConnectorsAudienceGrantsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "audience-grants", grantId},
	}
	var result audiencegrants.ConnectorsAudienceGrantsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create grants a consumer group membership in an audience. The audience doesn’t have to be published yet; members get access through the grant once a published version has it. Granting the same group again returns the existing grant.
func (e *ConnectorsAudienceGrantsEndpoint) Create(instanceId string, connectorId string, body *ConnectorsAudienceGrantsEndpointCreateBody) (*audiencegrants.ConnectorsAudienceGrantsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "audience-grants"},
		Body: body,
	}
	var result audiencegrants.ConnectorsAudienceGrantsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete permanently deletes an audience grant. Members that were only in the audience through it lose its providers and tools.
func (e *ConnectorsAudienceGrantsEndpoint) Delete(instanceId string, connectorId string, grantId string) (*audiencegrants.ConnectorsAudienceGrantsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "audience-grants", grantId},
	}
	var result audiencegrants.ConnectorsAudienceGrantsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
