package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/authorizations"
)

// AuthorizationsEndpoint provides access to a consumer authorization is an app, device install or token a consumer allowed to use their integrations. Revoking it signs the app out.
type AuthorizationsEndpoint struct {
	client *endpoint.Client
}

// NewAuthorizationsEndpoint creates a new AuthorizationsEndpoint.
func NewAuthorizationsEndpoint(client *endpoint.Client) *AuthorizationsEndpoint {
	return &AuthorizationsEndpoint{client: client}
}

// AuthorizationsEndpointListParams contains optional query parameters for List.
type AuthorizationsEndpointListParams struct {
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
	// ConsumerId - Only return authorizations granted by any profile of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
}

// List returns a paginated list of consumer authorizations in the instance.
func (e *AuthorizationsEndpoint) List(instanceId string, params *AuthorizationsEndpointListParams) (*authorizations.AuthorizationsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "authorizations"},
		Query: query,
	}
	var result authorizations.AuthorizationsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a consumer authorization.
func (e *AuthorizationsEndpoint) Get(instanceId string, consumerAuthorizationId string) (*authorizations.AuthorizationsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "authorizations", consumerAuthorizationId},
	}
	var result authorizations.AuthorizationsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Revoke revokes a consumer authorization. The app is signed out and its token stops working until the consumer connects it again.
func (e *AuthorizationsEndpoint) Revoke(instanceId string, consumerAuthorizationId string) (*authorizations.AuthorizationsRevokeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "authorizations", consumerAuthorizationId},
	}
	var result authorizations.AuthorizationsRevokeOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
