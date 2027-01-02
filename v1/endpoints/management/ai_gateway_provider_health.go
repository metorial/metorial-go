package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/providerhealth"
)

// AiGatewayProviderHealthEndpoint provides access to provider health shows how reliably and how fast your provider connections answer. It counts every try at a provider, including those a fallback made up for, and separates errors of the provider from errors in your setup or the request.
type AiGatewayProviderHealthEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayProviderHealthEndpoint creates a new AiGatewayProviderHealthEndpoint.
func NewAiGatewayProviderHealthEndpoint(client *endpoint.Client) *AiGatewayProviderHealthEndpoint {
	return &AiGatewayProviderHealthEndpoint{client: client}
}

// AiGatewayProviderHealthEndpointGetParams contains optional query parameters for Get.
type AiGatewayProviderHealthEndpointGetParams struct {
	// From - Inclusive start of the range. Use the start of a UTC hour.
	From string `json:"from"`
	// To - Exclusive end of the range. Use the start of a UTC hour. The range can span at most 90 days. Counts are kept for 400 days.
	To string `json:"to"`
	// Interval - Width of every bucket. Omit to pick the smallest one that gives at most 200 buckets. A range can span at most 1500 buckets.
	Interval *string `json:"interval,omitempty"`
	// ProviderConnectionId - Only tries that used these provider connections. Repeat the parameter to pass up to 50.
	ProviderConnectionId *any `json:"provider_connection_id,omitempty"`
}

// Get returns the health of your provider connections in total, per connection, per model and over time. The Metorial provider is not included.
func (e *AiGatewayProviderHealthEndpoint) Get(instanceId string, params *AiGatewayProviderHealthEndpointGetParams) (*providerhealth.AiGatewayProviderHealthGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "provider-health"},
		Query: query,
	}
	var result providerhealth.AiGatewayProviderHealthGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
