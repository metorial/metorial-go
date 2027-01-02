package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/commits"
)

// ConnectorsFlowCommitsEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowCommitsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowCommitsEndpoint creates a new ConnectorsFlowCommitsEndpoint.
func NewConnectorsFlowCommitsEndpoint(client *endpoint.Client) *ConnectorsFlowCommitsEndpoint {
	return &ConnectorsFlowCommitsEndpoint{client: client}
}

// ConnectorsFlowCommitsEndpointListParams contains optional query parameters for List.
type ConnectorsFlowCommitsEndpointListParams struct {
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

// List returns a paginated list of commits of a connector flow, including failed ones.
func (e *ConnectorsFlowCommitsEndpoint) List(instanceId string, connectorId string, params *ConnectorsFlowCommitsEndpointListParams) (*commits.ConnectorsFlowCommitsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "flow", "commits"},
		Query: query,
	}
	var result commits.ConnectorsFlowCommitsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a commit of a connector flow.
func (e *ConnectorsFlowCommitsEndpoint) Get(instanceId string, connectorId string, flowCommitId string) (*commits.ConnectorsFlowCommitsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "commits", flowCommitId},
	}
	var result commits.ConnectorsFlowCommitsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
