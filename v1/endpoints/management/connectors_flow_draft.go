package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/draft"
)

// ConnectorsFlowDraftEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowDraftEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowDraftEndpoint creates a new ConnectorsFlowDraftEndpoint.
func NewConnectorsFlowDraftEndpoint(client *endpoint.Client) *ConnectorsFlowDraftEndpoint {
	return &ConnectorsFlowDraftEndpoint{client: client}
}

// ConnectorsFlowDraftEndpointSetBody contains the request body for Set.
type ConnectorsFlowDraftEndpointSetBody struct {
	// Draft - Complete flow document. Replaces the current draft.
	Draft map[string]any `json:"draft"`
	// ExpectedRevision - Draft `revision` your change is based on. The request fails with `connector_flow_revision_conflict` if the draft changed since. Use `0` for an `implicit` flow.
	ExpectedRevision float64 `json:"expected_revision"`
}

// Set replaces the draft of a connector flow. Drafts with problems are saved and the problems returned; connections are unaffected until you publish.
func (e *ConnectorsFlowDraftEndpoint) Set(instanceId string, connectorId string, body *ConnectorsFlowDraftEndpointSetBody) (*draft.ConnectorsFlowDraftSetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "draft"},
		Body: body,
	}
	var result draft.ConnectorsFlowDraftSetOutput
	if err := e.client.Put(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
