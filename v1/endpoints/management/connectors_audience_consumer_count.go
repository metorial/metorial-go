package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/connectors/audienceconsumercount"
)

// ConnectorsAudienceConsumerCountEndpoint provides access to connector access summarizes who a connector reaches in your portals: how many consumers an audience covers and which groups lack a credential for a provider.
type ConnectorsAudienceConsumerCountEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsAudienceConsumerCountEndpoint creates a new ConnectorsAudienceConsumerCountEndpoint.
func NewConnectorsAudienceConsumerCountEndpoint(client *endpoint.Client) *ConnectorsAudienceConsumerCountEndpoint {
	return &ConnectorsAudienceConsumerCountEndpoint{client: client}
}

// ConnectorsAudienceConsumerCountEndpointGetParams contains optional query parameters for Get.
type ConnectorsAudienceConsumerCountEndpointGetParams struct {
	// AudienceId - Audiences to count, at most 100. With several, only consumers in all of them are counted.
	AudienceId any `json:"audience_id"`
}

// Get returns how many active consumers belong to every one of the given audiences through their audience grants.
func (e *ConnectorsAudienceConsumerCountEndpoint) Get(instanceId string, connectorId string, params *ConnectorsAudienceConsumerCountEndpointGetParams) (*audienceconsumercount.ConnectorsAudienceConsumerCountGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors", connectorId, "audience-consumer-count"},
		Query: query,
	}
	var result audienceconsumercount.ConnectorsAudienceConsumerCountGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
