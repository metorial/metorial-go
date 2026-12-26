package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/providerdeployments/latency"
)

// ProviderDeploymentsLatencyEndpoint provides access to provider deployment metrics are time series of how a provider deployment performs: the latency and errors of its tool calls, and the results of the checks Metorial runs every 15 minutes.
type ProviderDeploymentsLatencyEndpoint struct {
	client *endpoint.Client
}

// NewProviderDeploymentsLatencyEndpoint creates a new ProviderDeploymentsLatencyEndpoint.
func NewProviderDeploymentsLatencyEndpoint(client *endpoint.Client) *ProviderDeploymentsLatencyEndpoint {
	return &ProviderDeploymentsLatencyEndpoint{client: client}
}

// ProviderDeploymentsLatencyEndpointGetParams contains optional query parameters for Get.
type ProviderDeploymentsLatencyEndpointGetParams struct {
	// From - Start of the period. Defaults to 24 hours before `to`.
	From *string `json:"from,omitempty"`
	// To - End of the period. Defaults to now.
	To *string `json:"to,omitempty"`
	// ProviderVersionId - Only count tool calls served by this provider version.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
}

// Get returns the latency and error rate of the provider deployment's tool calls over time and per tool. The period spans at most 90 days and is cut to your instance's log retention.
func (e *ProviderDeploymentsLatencyEndpoint) Get(instanceId string, providerDeploymentId string, params *ProviderDeploymentsLatencyEndpointGetParams) (*latency.ProviderDeploymentsLatencyGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "provider-deployments", providerDeploymentId, "latency"},
		Query: query,
	}
	var result latency.ProviderDeploymentsLatencyGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
