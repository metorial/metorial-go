package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/consumers/deviceenrollmenttokens"
)

// ConsumersDeviceEnrollmentTokensEndpoint provides access to a consumer device enrollment token is a secret your device management tool uses to install Metorial Desktop without anyone signing in. Each device it installs stays `pending` until a person signs in on it.
type ConsumersDeviceEnrollmentTokensEndpoint struct {
	client *endpoint.Client
}

// NewConsumersDeviceEnrollmentTokensEndpoint creates a new ConsumersDeviceEnrollmentTokensEndpoint.
func NewConsumersDeviceEnrollmentTokensEndpoint(client *endpoint.Client) *ConsumersDeviceEnrollmentTokensEndpoint {
	return &ConsumersDeviceEnrollmentTokensEndpoint{client: client}
}

// ConsumersDeviceEnrollmentTokensEndpointListParams contains optional query parameters for List.
type ConsumersDeviceEnrollmentTokensEndpointListParams struct {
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
	// Status - Only return tokens with these statuses. Returns every token when omitted.
	Status *any `json:"status,omitempty"`
}

// ConsumersDeviceEnrollmentTokensEndpointCreateBody contains the request body for Create.
type ConsumersDeviceEnrollmentTokensEndpointCreateBody struct {
	// Name - Display name.
	Name string `json:"name"`
	// ExpiresAt - When the token stops enrolling devices. Must be in the future. Never expires when omitted or `null`.
	ExpiresAt *nullable.Nullable[string] `json:"expires_at,omitempty"`
	// MaxUses - How many devices the token can enroll, from 1 to 100,000. No limit when omitted or `null`.
	MaxUses *nullable.Nullable[float64] `json:"max_uses,omitempty"`
}

// List returns a paginated list of consumer device enrollment tokens.
func (e *ConsumersDeviceEnrollmentTokensEndpoint) List(instanceId string, params *ConsumersDeviceEnrollmentTokensEndpointListParams) (*deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "consumer-device-enrollment-tokens"},
		Query: query,
	}
	var result deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a consumer device enrollment token. The token itself is not included.
func (e *ConsumersDeviceEnrollmentTokensEndpoint) Get(instanceId string, consumerDeviceEnrollmentTokenId string) (*deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-enrollment-tokens", consumerDeviceEnrollmentTokenId},
	}
	var result deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a consumer device enrollment token. The response is the only one that contains the token itself. An instance can have at most 20 active tokens.
func (e *ConsumersDeviceEnrollmentTokensEndpoint) Create(instanceId string, body *ConsumersDeviceEnrollmentTokensEndpointCreateBody) (*deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-enrollment-tokens"},
		Body: body,
	}
	var result deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Revoke revokes a consumer device enrollment token, so it enrolls no more devices. Devices it already enrolled keep working. This cannot be undone.
func (e *ConsumersDeviceEnrollmentTokensEndpoint) Revoke(instanceId string, consumerDeviceEnrollmentTokenId string) (*deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensRevokeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-enrollment-tokens", consumerDeviceEnrollmentTokenId, "revoke"},
	}
	var result deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensRevokeOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RevokeDevices queues revocation of the devices pending on this token when the request is made. Devices enrolled later or signed in before revocation are unaffected. The token stays as it is.
func (e *ConsumersDeviceEnrollmentTokensEndpoint) RevokeDevices(instanceId string, consumerDeviceEnrollmentTokenId string) (*deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensRevokeDevicesOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-device-enrollment-tokens", consumerDeviceEnrollmentTokenId, "revoke-devices"},
	}
	var result deviceenrollmenttokens.ConsumersDeviceEnrollmentTokensRevokeDevicesOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
