package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/cache"
)

// AiGatewayCacheEndpoint provides access to the response cache holds model responses the AI gateway stored while response caching is enabled. Repeated identical requests are answered from it without calling the model.
type AiGatewayCacheEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayCacheEndpoint creates a new AiGatewayCacheEndpoint.
func NewAiGatewayCacheEndpoint(client *endpoint.Client) *AiGatewayCacheEndpoint {
	return &AiGatewayCacheEndpoint{client: client}
}

// AiGatewayCacheEndpointPurgeBody contains the request body for Purge.
type AiGatewayCacheEndpointPurgeBody struct {
	// TokenId - Only remove responses stored for requests made with this gateway token. With the `instance` cache scope, responses are shared across tokens and attributed to the token that first stored them.
	TokenId *string `json:"token_id,omitempty"`
}

// Purge removes stored responses, so the next matching requests call the model again. Removes every stored response in the instance unless a token is given.
func (e *AiGatewayCacheEndpoint) Purge(instanceId string, body *AiGatewayCacheEndpointPurgeBody) (*cache.AiGatewayCachePurgeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "cache", "purge"},
		Body: body,
	}
	var result cache.AiGatewayCachePurgeOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
