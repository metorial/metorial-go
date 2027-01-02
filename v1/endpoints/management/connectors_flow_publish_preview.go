package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/publishpreview"
)

// ConnectorsFlowPublishPreviewEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowPublishPreviewEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowPublishPreviewEndpoint creates a new ConnectorsFlowPublishPreviewEndpoint.
func NewConnectorsFlowPublishPreviewEndpoint(client *endpoint.Client) *ConnectorsFlowPublishPreviewEndpoint {
	return &ConnectorsFlowPublishPreviewEndpoint{client: client}
}

// Get shows what publishing the saved draft would change and which problems would block it, without publishing anything.
func (e *ConnectorsFlowPublishPreviewEndpoint) Get(instanceId string, connectorId string) (*publishpreview.ConnectorsFlowPublishPreviewGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "publish-preview"},
	}
	var result publishpreview.ConnectorsFlowPublishPreviewGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
