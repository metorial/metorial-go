package connectors

import (
	"encoding/json"
	"time"
)

// ConnectorsListOutputItemsIntegrations represents the connectors list output items integrations type.
type ConnectorsListOutputItemsIntegrations struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration the connector includes.
	IntegrationId string `json:"integration_id"`
	// Position - Position in the connector, starting at `0` for the first integration.
	Position float64 `json:"position"`
	// Name - Display name of the integration.
	Name *string `json:"name,omitempty"`
}

// ConnectorsListOutputItemsFlow - Flow that shapes the tools consumers get from the connector.
type ConnectorsListOutputItemsFlow struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. `null` until the connector has a flow record.
	Id *string `json:"id,omitempty"`
	// Mode - `basic` gives consumers every tool of every integration. `custom` uses the published flow.
	Mode string `json:"mode"`
	// CurrentVersionId - Published version consumers get. `null` while `mode` is `basic`.
	CurrentVersionId *string `json:"current_version_id,omitempty"`
	// HasUnpublishedChanges - `true` when publishing the saved draft would change what consumers get. Layout-only edits don’t count.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
}

// ConnectorsListOutputItems represents the connectors list output items type.
type ConnectorsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the connector.
	Status string `json:"status"`
	// Name - Display name. Falls back to the name of the first integration when the connector has none.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// IntegrationId - First of `integrations`. Used where a single integration is expected, such as the catalog’s `provider`. `null` only while the connector has no integration.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Integrations - Integrations the connector includes, in order. Consumers connect an account per integration, and every connector that includes the integration uses it.
	Integrations []ConnectorsListOutputItemsIntegrations `json:"integrations"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they can only use service accounts. `true` for both `everyone` and `granted` personal connection availability.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` leaves only service accounts.
	PersonalConnectionAvailability string `json:"personal_connection_availability"`
	// Flow - Flow that shapes the tools consumers get from the connector.
	Flow ConnectorsListOutputItemsFlow `json:"flow"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// ConnectorsListOutputPagination represents the connectors list output pagination type.
type ConnectorsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsListOutput represents the connectors list output type.
type ConnectorsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                         `json:"object"`
	Items      []ConnectorsListOutputItems    `json:"items"`
	Pagination ConnectorsListOutputPagination `json:"pagination"`
}

// MapConnectorsListOutputFromJSON deserializes JSON data into a ConnectorsListOutput.
func MapConnectorsListOutputFromJSON(data []byte) (*ConnectorsListOutput, error) {
	var v ConnectorsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsListOutputToJSON serializes a ConnectorsListOutput to JSON.
func MapConnectorsListOutputToJSON(v *ConnectorsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsListQuery represents the connectors list query type.
type ConnectorsListQuery struct {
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

// MapConnectorsListQueryFromJSON deserializes JSON data into a ConnectorsListQuery.
func MapConnectorsListQueryFromJSON(data []byte) (*ConnectorsListQuery, error) {
	var v ConnectorsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsListQueryToJSON serializes a ConnectorsListQuery to JSON.
func MapConnectorsListQueryToJSON(v *ConnectorsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
