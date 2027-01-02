package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow/config"
)

// ConnectorsFlowConfigEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowConfigEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowConfigEndpoint creates a new ConnectorsFlowConfigEndpoint.
func NewConnectorsFlowConfigEndpoint(client *endpoint.Client) *ConnectorsFlowConfigEndpoint {
	return &ConnectorsFlowConfigEndpoint{client: client}
}

// ConnectorsFlowConfigEndpointSetBody contains the request body for Set.
type ConnectorsFlowConfigEndpointSetBody struct {
	// Config - Middleware, audiences and providers of a connector.
	Config map[string]any `json:"config"`
	// Publish - Set to `false` to only save the config as the draft. Defaults to `true`.
	Publish *bool `json:"publish,omitempty"`
	// DiscardDraft - Set to `true` to replace changes in the draft that aren’t published. Without it, they make the request fail with `connector_flow_draft_has_changes`.
	DiscardDraft *bool `json:"discard_draft,omitempty"`
	// Message - Message stored with the commit, such as what changed and why.
	Message *string `json:"message,omitempty"`
	// ConfirmBreaking - Set to `true` to publish changes that remove or rename tools or audiences. Without it, a breaking change fails with `breaking_changes_unconfirmed` and the diff.
	ConfirmBreaking *bool `json:"confirm_breaking,omitempty"`
	// AdoptAudiences - Keys of audiences that return with grants from an earlier version, at most 100. Listing one confirms those grants apply again. Without it, publishing fails with `audience_adoption_required`.
	AdoptAudiences *[]string `json:"adopt_audiences,omitempty"`
}

// ConnectorsFlowConfigEndpointPreviewBody contains the request body for Preview.
type ConnectorsFlowConfigEndpointPreviewBody struct {
	// Config - Middleware, audiences and providers of a connector.
	Config map[string]any `json:"config"`
	// IntegrationIds - Integrations the connector is going to have, at most 50. Defaults to the ones it has now.
	IntegrationIds *[]string `json:"integration_ids,omitempty"`
}

// Get retrieves the published flow of a connector as a config of middleware, audiences and providers. A flow drawn in the dashboard that a config can’t express returns `null` and the reasons.
func (e *ConnectorsFlowConfigEndpoint) Get(instanceId string, connectorId string) (*config.ConnectorsFlowConfigGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "config"},
	}
	var result config.ConnectorsFlowConfigGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Set replaces the flow of a connector with a config and publishes it. A config that equals the published flow changes nothing. With code in it, `version` is `building` until the code is built. If the call fails, nothing is saved.
func (e *ConnectorsFlowConfigEndpoint) Set(instanceId string, connectorId string, body *ConnectorsFlowConfigEndpointSetBody) (*config.ConnectorsFlowConfigSetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "config"},
		Body: body,
	}
	var result config.ConnectorsFlowConfigSetOutput
	if err := e.client.Put(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Preview shows what setting a config would change and which problems it has, without saving anything.
func (e *ConnectorsFlowConfigEndpoint) Preview(instanceId string, connectorId string, body *ConnectorsFlowConfigEndpointPreviewBody) (*config.ConnectorsFlowConfigPreviewOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "config", "preview"},
		Body: body,
	}
	var result config.ConnectorsFlowConfigPreviewOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
