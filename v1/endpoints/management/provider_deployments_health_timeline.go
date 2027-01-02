package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/providerdeployments/healthtimeline"
)

// ProviderDeploymentsHealthTimelineEndpoint provides access to provider deployment metrics are time series of how a provider deployment performs: the latency and errors of its tool calls, and the results of the checks Metorial runs every 15 minutes.
type ProviderDeploymentsHealthTimelineEndpoint struct {
	client *endpoint.Client
}

// NewProviderDeploymentsHealthTimelineEndpoint creates a new ProviderDeploymentsHealthTimelineEndpoint.
func NewProviderDeploymentsHealthTimelineEndpoint(client *endpoint.Client) *ProviderDeploymentsHealthTimelineEndpoint {
	return &ProviderDeploymentsHealthTimelineEndpoint{client: client}
}

// ProviderDeploymentsHealthTimelineEndpointGetParams contains optional query parameters for Get.
type ProviderDeploymentsHealthTimelineEndpointGetParams struct {
	// From - Start of the period. Defaults to 24 hours before `to`.
	From *string `json:"from,omitempty"`
	// To - End of the period. Defaults to now.
	To *string `json:"to,omitempty"`
}

// Get returns the results of Metorial's checks over time, per provider version the provider deployment uses. The period spans at most 90 days and is cut to your instance's log retention.
func (e *ProviderDeploymentsHealthTimelineEndpoint) Get(instanceId string, providerDeploymentId string, params *ProviderDeploymentsHealthTimelineEndpointGetParams) (*healthtimeline.ProviderDeploymentsHealthTimelineGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "provider-deployments", providerDeploymentId, "health-timeline"},
		Query: query,
	}
	var result healthtimeline.ProviderDeploymentsHealthTimelineGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
