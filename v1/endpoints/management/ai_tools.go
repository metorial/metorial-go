package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aitools"
)

// AiToolsEndpoint provides access to an AI tool is an assistant, coding agent or local model runner that Metorial Desktop can find on enrolled devices. Each tool is sanctioned, not sanctioned or unreviewed per instance.
type AiToolsEndpoint struct {
	client *endpoint.Client
}

// NewAiToolsEndpoint creates a new AiToolsEndpoint.
func NewAiToolsEndpoint(client *endpoint.Client) *AiToolsEndpoint {
	return &AiToolsEndpoint{client: client}
}

// AiToolsEndpointListParams contains optional query parameters for List.
type AiToolsEndpointListParams struct {
	// PolicyStatus - Only return tools with these approval statuses. Pass `not_sanctioned` and `unreviewed` to list shadow AI.
	PolicyStatus *any `json:"policy_status,omitempty"`
	// Detected - When `true`, only return tools found on at least one signed-in device. When `false`, only tools found on none.
	Detected *bool `json:"detected,omitempty"`
}

// List returns every AI tool in the detection catalog with its approval status and how many devices and people have it, most widely found first. The list is not paginated.
func (e *AiToolsEndpoint) List(instanceId string, params *AiToolsEndpointListParams) (*aitools.AiToolsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-tools"},
		Query: query,
	}
	var result aitools.AiToolsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves an AI tool with its approval status and usage in the instance.
func (e *AiToolsEndpoint) Get(instanceId string, toolKey string) (*aitools.AiToolsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-tools", toolKey},
	}
	var result aitools.AiToolsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
