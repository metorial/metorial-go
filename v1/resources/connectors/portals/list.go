package portals

import (
	"encoding/json"
)

// ConnectorsPortalsListOutputItemsPortal - Portal the connector is listed in.
type ConnectorsPortalsListOutputItemsPortal struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
}

// ConnectorsPortalsListOutputItemsListing - How the connector appears in the portal catalog.
type ConnectorsPortalsListOutputItemsListing struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Name shown in the portal catalog.
	Name string `json:"name"`
	// IsDiscoverable - When `true`, consumers without access see the connector in the catalog and can request access.
	IsDiscoverable bool `json:"is_discoverable"`
}

// ConnectorsPortalsListOutputItemsAccessConsumerGroup - Consumer group the rule gives access to.
type ConnectorsPortalsListOutputItemsAccessConsumerGroup struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsPortalsListOutputItemsAccess represents the connectors portals list output items access type.
type ConnectorsPortalsListOutputItemsAccess struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Origin - `share` when someone shared the connector with the group. `audience` when the rule only exists because the group is in an audience of the connector’s flow.
	Origin string `json:"origin"`
	// ConsumerGroup - Consumer group the rule gives access to.
	ConsumerGroup ConnectorsPortalsListOutputItemsAccessConsumerGroup `json:"consumer_group"`
}

// ConnectorsPortalsListOutputItems represents the connectors portals list output items type.
type ConnectorsPortalsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. Same as `listing.id`.
	Id string `json:"id"`
	// ConnectorId - Connector the portal offers.
	ConnectorId string `json:"connector_id"`
	// Portal - Portal the connector is listed in.
	Portal ConnectorsPortalsListOutputItemsPortal `json:"portal"`
	// Listing - How the connector appears in the portal catalog.
	Listing ConnectorsPortalsListOutputItemsListing `json:"listing"`
	// Access - Access rules that let consumer groups in the portal use the connector.
	Access []ConnectorsPortalsListOutputItemsAccess `json:"access"`
	// ConnectionsCount - Active consumer connections in this portal to the connector’s integrations.
	ConnectionsCount float64 `json:"connections_count"`
}

// ConnectorsPortalsListOutputPagination represents the connectors portals list output pagination type.
type ConnectorsPortalsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsPortalsListOutput represents the connectors portals list output type.
type ConnectorsPortalsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                `json:"object"`
	Items      []ConnectorsPortalsListOutputItems    `json:"items"`
	Pagination ConnectorsPortalsListOutputPagination `json:"pagination"`
}

// MapConnectorsPortalsListOutputFromJSON deserializes JSON data into a ConnectorsPortalsListOutput.
func MapConnectorsPortalsListOutputFromJSON(data []byte) (*ConnectorsPortalsListOutput, error) {
	var v ConnectorsPortalsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPortalsListOutputToJSON serializes a ConnectorsPortalsListOutput to JSON.
func MapConnectorsPortalsListOutputToJSON(v *ConnectorsPortalsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsPortalsListQuery represents the connectors portals list query type.
type ConnectorsPortalsListQuery struct {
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
}

// MapConnectorsPortalsListQueryFromJSON deserializes JSON data into a ConnectorsPortalsListQuery.
func MapConnectorsPortalsListQueryFromJSON(data []byte) (*ConnectorsPortalsListQuery, error) {
	var v ConnectorsPortalsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPortalsListQueryToJSON serializes a ConnectorsPortalsListQuery to JSON.
func MapConnectorsPortalsListQueryToJSON(v *ConnectorsPortalsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
