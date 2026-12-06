package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/guardrails"
)

// AiGatewayGuardrailsEndpoint provides access to guardrails are checks the AI gateway runs on every request, which block, redact or flag personal data, credentials and terms you list. They are set in the AI gateway configuration and can be overridden per token.
type AiGatewayGuardrailsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayGuardrailsEndpoint creates a new AiGatewayGuardrailsEndpoint.
func NewAiGatewayGuardrailsEndpoint(client *endpoint.Client) *AiGatewayGuardrailsEndpoint {
	return &AiGatewayGuardrailsEndpoint{client: client}
}

// AiGatewayGuardrailsEndpointTestBody contains the request body for Test.
type AiGatewayGuardrailsEndpointTestBody struct {
	// Text - Text to check, up to 100,000 characters.
	Text string `json:"text"`
	// Policy - Checks that run on every request. Omit a check to turn it off. Matched values are never stored: inference logs only record which check matched, the kind of value and how often.
	Policy *map[string]any `json:"policy,omitempty"`
}

// Test runs guardrails on a text and returns what they would do to a request containing it. Nothing is sent to a model or logged. Uses the instance's guardrails unless a policy is given.
func (e *AiGatewayGuardrailsEndpoint) Test(instanceId string, body *AiGatewayGuardrailsEndpointTestBody) (*guardrails.AiGatewayGuardrailsTestOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "guardrails", "test"},
		Body: body,
	}
	var result guardrails.AiGatewayGuardrailsTestOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
