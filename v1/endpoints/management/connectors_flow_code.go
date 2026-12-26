package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/code"
)

// ConnectorsFlowCodeEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowCodeEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowCodeEndpoint creates a new ConnectorsFlowCodeEndpoint.
func NewConnectorsFlowCodeEndpoint(client *endpoint.Client) *ConnectorsFlowCodeEndpoint {
	return &ConnectorsFlowCodeEndpoint{client: client}
}

// ConnectorsFlowCodeEndpointDescribeBody contains the request body for Describe.
type ConnectorsFlowCodeEndpointDescribeBody struct {
	// Source - Source of a Virtual Tools, Access Check, Transform or Filter Tools block.
	Source string `json:"source"`
}

// Describe loads the source of a code block and returns what it registers, or why it fails to load. Nothing is saved; use it to check code before saving it to the draft.
func (e *ConnectorsFlowCodeEndpoint) Describe(instanceId string, connectorId string, body *ConnectorsFlowCodeEndpointDescribeBody) (*code.ConnectorsFlowCodeDescribeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "code", "describe"},
		Body: body,
	}
	var result code.ConnectorsFlowCodeDescribeOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
