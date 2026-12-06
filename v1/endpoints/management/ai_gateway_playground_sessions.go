package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/playground/sessions"
)

// AiGatewayPlaygroundSessionsEndpoint provides access to short-lived sessions for sending requests to the AI gateway from the dashboard, optionally through an unsaved virtual model draft or with forced signal values.
type AiGatewayPlaygroundSessionsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayPlaygroundSessionsEndpoint creates a new AiGatewayPlaygroundSessionsEndpoint.
func NewAiGatewayPlaygroundSessionsEndpoint(client *endpoint.Client) *AiGatewayPlaygroundSessionsEndpoint {
	return &AiGatewayPlaygroundSessionsEndpoint{client: client}
}

// AiGatewayPlaygroundSessionsEndpointCreateBody contains the request body for Create.
type AiGatewayPlaygroundSessionsEndpointCreateBody struct {
	// VirtualModelId - A virtual model whose requests should use the session's version, draft or forced signals. Requests for other models are routed as usual.
	VirtualModelId *string `json:"virtual_model_id,omitempty"`
	// VersionId - Route the virtual model with this version instead of its current one. Needs virtual_model_id.
	VersionId *string `json:"version_id,omitempty"`
	// DraftDefinition - Route the virtual model with this unsaved definition. Needs virtual_model_id and takes precedence over version_id.
	DraftDefinition *map[string]any `json:"draft_definition,omitempty"`
	// ForcedSignals - Signal values to use instead of asking the decision model, keyed by signal name, e.g. to see where `complexity` at its highest level routes. The decision model is not called when every signal is forced. Unknown signals, wrong types and unknown options or levels are rejected.
	ForcedSignals *map[string]any `json:"forced_signals,omitempty"`
	// Metadata - Request metadata to add to every request of the session, e.g. a stickiness key. Metadata sent with a request takes precedence.
	Metadata *map[string]string `json:"metadata,omitempty"`
}

// Create creates a token that is valid for 15 minutes and returns it with the inference URL to send requests to. Requests made with it go through limits, routing, billing and logging like any other and are logged with source `playground`. Create a new session to change the virtual model settings.
func (e *AiGatewayPlaygroundSessionsEndpoint) Create(instanceId string, body *AiGatewayPlaygroundSessionsEndpointCreateBody) (*sessions.AiGatewayPlaygroundSessionsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "playground", "sessions"},
		Body: body,
	}
	var result sessions.AiGatewayPlaygroundSessionsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
