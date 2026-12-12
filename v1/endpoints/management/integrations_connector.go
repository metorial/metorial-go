package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/integrations/connector"
)

// IntegrationsConnectorEndpoint provides access to an integration connector holds the settings and usage of an integration that consumers connect to through portals. It exists once the integration is offered in a portal or its settings are changed.
type IntegrationsConnectorEndpoint struct {
	client *endpoint.Client
}

// NewIntegrationsConnectorEndpoint creates a new IntegrationsConnectorEndpoint.
func NewIntegrationsConnectorEndpoint(client *endpoint.Client) *IntegrationsConnectorEndpoint {
	return &IntegrationsConnectorEndpoint{client: client}
}

// IntegrationsConnectorEndpointUpdateBody contains the request body for Update.
type IntegrationsConnectorEndpointUpdateBody struct {
	// AllowPersonalConnections - When `false`, consumers can only use service accounts. Turning it off requires an active default service account available to everyone.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
}

// Get retrieves the connector of an integration. Returns `connector_not_found` until the integration is offered in a portal or its connector settings are updated.
func (e *IntegrationsConnectorEndpoint) Get(instanceId string, integrationId string) (*connector.IntegrationsConnectorGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "connector"},
	}
	var result connector.IntegrationsConnectorGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates the connector of an integration, creating it if the integration has none yet. Omitted fields keep their current value.
func (e *IntegrationsConnectorEndpoint) Update(instanceId string, integrationId string, body *IntegrationsConnectorEndpointUpdateBody) (*connector.IntegrationsConnectorUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "connector"},
		Body: body,
	}
	var result connector.IntegrationsConnectorUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
