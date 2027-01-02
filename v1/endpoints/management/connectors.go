package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/connectors"
)

// ConnectorsEndpoint provides access to a connector is what you offer consumers: one or more integrations, who can use them, and the flow that shapes their tools. Accounts belong to integrations, so a consumer connects once and every connector that includes the integration uses that account.
type ConnectorsEndpoint struct {
	client *endpoint.Client
}

// NewConnectorsEndpoint creates a new ConnectorsEndpoint.
func NewConnectorsEndpoint(client *endpoint.Client) *ConnectorsEndpoint {
	return &ConnectorsEndpoint{client: client}
}

// ConnectorsEndpointListParams contains optional query parameters for List.
type ConnectorsEndpointListParams struct {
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
	// Id - Only return connectors with one of these IDs.
	Id *any `json:"id,omitempty"`
	// IntegrationId - Only return connectors that include one of these integrations.
	IntegrationId *any `json:"integration_id,omitempty"`
	// ProviderId - Only return connectors with an integration that uses one of these providers.
	ProviderId *any `json:"provider_id,omitempty"`
	// Status - Only return connectors with one of these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
	// Search - Search connectors by name or description.
	Search *string `json:"search,omitempty"`
}

// ConnectorsEndpointCreateBody contains the request body for Create.
type ConnectorsEndpointCreateBody struct {
	// Name - Display name, at most 255 characters. Can’t be blank.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the connector.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// IntegrationIds - Integrations the connector includes, in order, from 1 to 20. The first is the connector’s `integration_id`. More than one fails with a 403 unless connectors with several integrations are enabled for the instance.
	IntegrationIds []string `json:"integration_ids"`
	// AllowPersonalConnections - `false` is the same as `personal_connection_availability: disabled`. `true` keeps a `granted` availability and otherwise sets `everyone`.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` requires an active default service account available to everyone for every integration.
	PersonalConnectionAvailability *string `json:"personal_connection_availability,omitempty"`
}

// ConnectorsEndpointUpdateBody contains the request body for Update.
type ConnectorsEndpointUpdateBody struct {
	// Name - Display name, at most 255 characters. Can’t be blank.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the connector. Replaces existing metadata.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// AllowPersonalConnections - `false` is the same as `personal_connection_availability: disabled`. `true` keeps a `granted` availability and otherwise sets `everyone`.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` requires an active default service account available to everyone for every integration.
	PersonalConnectionAvailability *string `json:"personal_connection_availability,omitempty"`
}

// List returns a paginated list of connectors.
func (e *ConnectorsEndpoint) List(instanceId string, params *ConnectorsEndpointListParams) (*connectors.ConnectorsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "connectors"},
		Query: query,
	}
	var result connectors.ConnectorsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a connector.
func (e *ConnectorsEndpoint) Get(instanceId string, connectorId string) (*connectors.ConnectorsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId},
	}
	var result connectors.ConnectorsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a connector with a basic flow, so consumers get every tool of every integration it includes. Several connectors can include the same integrations.
func (e *ConnectorsEndpoint) Create(instanceId string, body *ConnectorsEndpointCreateBody) (*connectors.ConnectorsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors"},
		Body: body,
	}
	var result connectors.ConnectorsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a connector. Omitted fields keep their current value. The integrations it includes keep their own names.
func (e *ConnectorsEndpoint) Update(instanceId string, connectorId string, body *ConnectorsEndpointUpdateBody) (*connectors.ConnectorsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId},
		Body: body,
	}
	var result connectors.ConnectorsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Archive archives a connector. Consumers lose its tools. The accounts they connected stay with their integrations, for other connectors that include them.
func (e *ConnectorsEndpoint) Archive(instanceId string, connectorId string) (*connectors.ConnectorsArchiveOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "connectors", connectorId},
	}
	var result connectors.ConnectorsArchiveOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
