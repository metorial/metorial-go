package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/versions"
)

// ConnectorsFlowVersionsEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowVersionsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowVersionsEndpoint creates a new ConnectorsFlowVersionsEndpoint.
func NewConnectorsFlowVersionsEndpoint(client *endpoint.Client) *ConnectorsFlowVersionsEndpoint {
	return &ConnectorsFlowVersionsEndpoint{client: client}
}

// ConnectorsFlowVersionsEndpointListParams contains optional query parameters for List.
type ConnectorsFlowVersionsEndpointListParams struct {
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

// List returns a paginated list of the versions of a connector flow, including versions still building and ones that failed to publish.
func (e *ConnectorsFlowVersionsEndpoint) List(instanceId string, connectorId string, params *ConnectorsFlowVersionsEndpointListParams) (*versions.ConnectorsFlowVersionsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "flow", "versions"},
		Query: query,
	}
	var result versions.ConnectorsFlowVersionsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a version of a connector flow, including its flow document and the state of its code builds.
func (e *ConnectorsFlowVersionsEndpoint) Get(instanceId string, connectorId string, flowVersionId string) (*versions.ConnectorsFlowVersionsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "versions", flowVersionId},
	}
	var result versions.ConnectorsFlowVersionsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Restore replaces the draft with the flow document of a published version. Publish the draft afterwards to serve it, or roll back to serve the version unchanged.
func (e *ConnectorsFlowVersionsEndpoint) Restore(instanceId string, connectorId string, flowVersionId string) (*versions.ConnectorsFlowVersionsRestoreOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "versions", flowVersionId, "restore"},
	}
	var result versions.ConnectorsFlowVersionsRestoreOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
