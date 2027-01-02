package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/consumers/devices"
)

// ConsumersDevicesEndpoint provides access to a consumer device is a Metorial Desktop installation a consumer has enrolled, or one an enrollment token installed that waits as `pending` for a person to sign in. Revoking a device signs it out and removes its access.
type ConsumersDevicesEndpoint struct {
	client *endpoint.Client
}

// NewConsumersDevicesEndpoint creates a new ConsumersDevicesEndpoint.
func NewConsumersDevicesEndpoint(client *endpoint.Client) *ConsumersDevicesEndpoint {
	return &ConsumersDevicesEndpoint{client: client}
}

// ConsumersDevicesEndpointListParams contains optional query parameters for List.
type ConsumersDevicesEndpointListParams struct {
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
	// ConsumerProfileId - Only return devices enrolled by these consumer profiles.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerId - Only return devices enrolled by any profile of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// Status - Only return devices with these statuses. Defaults to active.
	Status *any `json:"status,omitempty"`
}

// ConsumersDevicesEndpointAssignBody contains the request body for Assign.
type ConsumersDevicesEndpointAssignBody struct {
	// ConsumerProfileId - Active consumer profile of this instance to assign the device to.
	ConsumerProfileId string `json:"consumer_profile_id"`
}

// List returns a paginated list of consumer devices.
func (e *ConsumersDevicesEndpoint) List(instanceId string, params *ConsumersDevicesEndpointListParams) (*devices.ConsumersDevicesListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "consumer-devices"},
		Query: query,
	}
	var result devices.ConsumersDevicesListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a consumer device.
func (e *ConsumersDevicesEndpoint) Get(instanceId string, consumerDeviceId string) (*devices.ConsumersDevicesGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-devices", consumerDeviceId},
	}
	var result devices.ConsumersDevicesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Assign assigns a `pending` device to a consumer profile. The device stays `pending` until a person signs in on it; only the assigned person can then take it over. Returns 412 for a device that is not `pending`.
func (e *ConsumersDevicesEndpoint) Assign(instanceId string, consumerDeviceId string, body *ConsumersDevicesEndpointAssignBody) (*devices.ConsumersDevicesAssignOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-devices", consumerDeviceId, "assign"},
		Body: body,
	}
	var result devices.ConsumersDevicesAssignOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Unassign clears the person a `pending` device was assigned to, so anyone who signs in on it takes it over. Returns 412 for a device that is not `pending`.
func (e *ConsumersDevicesEndpoint) Unassign(instanceId string, consumerDeviceId string) (*devices.ConsumersDevicesUnassignOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-devices", consumerDeviceId, "unassign"},
	}
	var result devices.ConsumersDevicesUnassignOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Revoke signs the device out and revokes its integration tokens. The app removes what it installed the next time it reaches Metorial.
func (e *ConsumersDevicesEndpoint) Revoke(instanceId string, consumerDeviceId string) (*devices.ConsumersDevicesRevokeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "consumer-devices", consumerDeviceId, "revoke"},
	}
	var result devices.ConsumersDevicesRevokeOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
