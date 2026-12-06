package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aitooldetections"
)

// AiToolDetectionsEndpoint provides access to an AI tool detection records that Metorial Desktop found an AI tool on an enrolled device. It is updated by every report the device sends and marked gone once a report leaves the tool out.
type AiToolDetectionsEndpoint struct {
	client *endpoint.Client
}

// NewAiToolDetectionsEndpoint creates a new AiToolDetectionsEndpoint.
func NewAiToolDetectionsEndpoint(client *endpoint.Client) *AiToolDetectionsEndpoint {
	return &AiToolDetectionsEndpoint{client: client}
}

// AiToolDetectionsEndpointListParams contains optional query parameters for List.
type AiToolDetectionsEndpointListParams struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
	// ConsumerId - Only return detections on devices of these consumers. Up to 100 values.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// ConsumerProfileId - Only return detections on devices enrolled by these consumer profiles. Up to 100 values.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerDeviceId - Only return detections on these devices. Up to 100 values.
	ConsumerDeviceId *any `json:"consumer_device_id,omitempty"`
	// ToolKey - Only return detections of these AI tools. Up to 100 values.
	ToolKey *any `json:"tool_key,omitempty"`
	// PolicyStatus - Only return detections of tools with these approval statuses. Pass `not_sanctioned` and `unreviewed` to list shadow AI.
	PolicyStatus *any `json:"policy_status,omitempty"`
	// Status - Only return detections the devices still report (`present`) or no longer report (`gone`). Defaults to `present`.
	Status *any `json:"status,omitempty"`
}

// List returns a paginated list of AI tool detections on signed-in devices. By default only tools the devices still report are returned.
func (e *AiToolDetectionsEndpoint) List(instanceId string, params *AiToolDetectionsEndpointListParams) (*aitooldetections.AiToolDetectionsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-tool-detections"},
		Query: query,
	}
	var result aitooldetections.AiToolDetectionsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
