package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/flow"
)

// ConnectorsFlowEndpoint provides access to a connector flow decides which tools, prompts and resources of a connector’s integrations each audience sees, and which checks run on calls. Every connector has one; while it is basic, consumers get every tool of every integration.
type ConnectorsFlowEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsFlowEndpoint creates a new ConnectorsFlowEndpoint.
func NewConnectorsFlowEndpoint(client *endpoint.Client) *ConnectorsFlowEndpoint {
	return &ConnectorsFlowEndpoint{client: client}
}

// ConnectorsFlowEndpointPreviewEntitlementBody contains the request body for PreviewEntitlement.
type ConnectorsFlowEndpointPreviewEntitlementBody struct {
	// ConsumerProfileId - Consumer to preview, with their current group memberships. Omit when you pass `consumer_group_ids`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// ConsumerGroupIds - Consumer groups of one portal to preview a member of. The portal’s default groups are added. Omit when you pass `consumer_profile_id`.
	ConsumerGroupIds *[]string `json:"consumer_group_ids,omitempty"`
}

// ConnectorsFlowEndpointPublishBody contains the request body for Publish.
type ConnectorsFlowEndpointPublishBody struct {
	// ExpectedRevision - Draft `revision` your change is based on. The request fails with `connector_flow_revision_conflict` if the draft changed since. Use `0` for an `implicit` flow.
	ExpectedRevision float64 `json:"expected_revision"`
	// Message - Message stored with the commit, such as what changed and why.
	Message *string `json:"message,omitempty"`
	// ConfirmBreaking - Set to `true` to publish changes that remove or rename tools or audiences. Without it, a breaking change fails with `breaking_changes_unconfirmed` and the diff.
	ConfirmBreaking *bool `json:"confirm_breaking,omitempty"`
	// AdoptAudienceIds - Audiences that return with grants from an earlier version, at most 100. Listing one confirms those grants apply again. Without it, publishing fails with `audience_adoption_required`.
	AdoptAudienceIds *[]string `json:"adopt_audience_ids,omitempty"`
}

// ConnectorsFlowEndpointRollbackBody contains the request body for Rollback.
type ConnectorsFlowEndpointRollbackBody struct {
	// ConnectorFlowVersionId - Version to publish again.
	ConnectorFlowVersionId string `json:"connector_flow_version_id"`
	// Message - Message stored with the commit, such as what changed and why.
	Message *string `json:"message,omitempty"`
	// ConfirmBreaking - Set to `true` to publish changes that remove or rename tools or audiences. Without it, a breaking change fails with `breaking_changes_unconfirmed` and the diff.
	ConfirmBreaking *bool `json:"confirm_breaking,omitempty"`
	// AdoptAudienceIds - Audiences that return with grants from an earlier version, at most 100. Listing one confirms those grants apply again. Without it, publishing fails with `audience_adoption_required`.
	AdoptAudienceIds *[]string `json:"adopt_audience_ids,omitempty"`
}

// Get retrieves the flow of a connector, including the draft, its problems and the published version. A basic flow returns the generated draft.
func (e *ConnectorsFlowEndpoint) Get(instanceId string, connectorId string) (*flow.ConnectorsFlowGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow"},
	}
	var result flow.ConnectorsFlowGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// PreviewEntitlement shows which providers a consumer, or a member of exactly the given groups, would be asked to connect under the saved draft, with their credential options. Nothing is published or stored.
func (e *ConnectorsFlowEndpoint) PreviewEntitlement(instanceId string, connectorId string, body *ConnectorsFlowEndpointPreviewEntitlementBody) (*flow.ConnectorsFlowPreviewEntitlementOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "preview-entitlement"},
		Body: body,
	}
	var result flow.ConnectorsFlowPreviewEntitlementOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Publish publishes the draft as a new version through a `publish` commit. The version then serves new connections, and integration providers the flow does not use stop being exposed. A draft with code blocks returns a `pending` commit while its code builds; poll the version until it is `ready` or `failed`. Fails with `connector_flow_has_problems` while the draft has errors, with `breaking_changes_unconfirmed` for unconfirmed breaking changes, and with `audience_adoption_required` when an audience returns with earlier grants.
func (e *ConnectorsFlowEndpoint) Publish(instanceId string, connectorId string, body *ConnectorsFlowEndpointPublishBody) (*flow.ConnectorsFlowPublishOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "publish"},
		Body: body,
	}
	var result flow.ConnectorsFlowPublishOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Rollback makes an earlier version the published one again through a `rollback` commit. The draft is unchanged. Fails when the version never finished publishing or uses integration providers that were archived since, and needs the same confirmations as publishing.
func (e *ConnectorsFlowEndpoint) Rollback(instanceId string, connectorId string, body *ConnectorsFlowEndpointRollbackBody) (*flow.ConnectorsFlowRollbackOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "rollback"},
		Body: body,
	}
	var result flow.ConnectorsFlowRollbackOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Reset switches the flow back to basic: consumers get every tool of every integration of the connector again. The draft is discarded; versions and commits are kept.
func (e *ConnectorsFlowEndpoint) Reset(instanceId string, connectorId string) (*flow.ConnectorsFlowResetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId, "flow", "reset"},
	}
	var result flow.ConnectorsFlowResetOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
