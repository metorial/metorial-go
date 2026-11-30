package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aitools/policy"
)

// AiToolsPolicyEndpoint provides access to an AI tool is an assistant, coding agent or local model runner that Metorial Desktop can find on enrolled devices. Each tool is sanctioned, not sanctioned or unreviewed per instance.
type AiToolsPolicyEndpoint struct {
	client *endpoint.Client
}

// NewAiToolsPolicyEndpoint creates a new AiToolsPolicyEndpoint.
func NewAiToolsPolicyEndpoint(client *endpoint.Client) *AiToolsPolicyEndpoint {
	return &AiToolsPolicyEndpoint{client: client}
}

// AiToolsPolicyEndpointUpdateBody contains the request body for Update.
type AiToolsPolicyEndpointUpdateBody struct {
	// Status - `sanctioned` approves the tool, `not_sanctioned` marks it as shadow AI, `unreviewed` withdraws the decision.
	Status *string `json:"status,omitempty"`
	// Note - Why the tool was approved or not, up to 1000 characters. `null` clears it.
	Note *nullable.Nullable[string] `json:"note,omitempty"`
}

// Update sanctions an AI tool for the instance, or marks it not sanctioned or unreviewed. Omitted fields keep their current value. Devices are not changed; the status only labels what they report.
func (e *AiToolsPolicyEndpoint) Update(instanceId string, toolKey string, body *AiToolsPolicyEndpointUpdateBody) (*policy.AiToolsPolicyUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-tools", toolKey, "policy"},
		Body: body,
	}
	var result policy.AiToolsPolicyUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
