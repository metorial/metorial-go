package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/consumers/authorizations"
)

// ConsumersAuthorizationsEndpoint provides access to a consumer authorization is an app, device install or token a consumer allowed to use their integrations. Revoking it signs the app out.
type ConsumersAuthorizationsEndpoint struct {
	client *endpoint.Client
}

// NewConsumersAuthorizationsEndpoint creates a new ConsumersAuthorizationsEndpoint.
func NewConsumersAuthorizationsEndpoint(client *endpoint.Client) *ConsumersAuthorizationsEndpoint {
	return &ConsumersAuthorizationsEndpoint{client: client}
}

// ConsumersAuthorizationsEndpointListParams contains optional query parameters for List.
type ConsumersAuthorizationsEndpointListParams struct {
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
	// ConsumerProfileId - Only return authorizations granted by these consumer profiles.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerClientId - Only return authorizations granted to these apps.
	ConsumerClientId *any `json:"consumer_client_id,omitempty"`
	// DeviceId - Only return authorizations used from these consumer devices.
	DeviceId *any `json:"device_id,omitempty"`
	// EndpointId - Only return authorizations that reach these magic MCP endpoints.
	EndpointId *any `json:"endpoint_id,omitempty"`
	// Status - Only return authorizations with these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
}

// List returns a paginated list of the authorizations granted by any profile of a consumer.
func (e *ConsumersAuthorizationsEndpoint) List(instanceId string, consumerId string, params *ConsumersAuthorizationsEndpointListParams) (*authorizations.ConsumersAuthorizationsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "consumers", consumerId, "authorizations"},
		Query: query,
	}
	var result authorizations.ConsumersAuthorizationsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
