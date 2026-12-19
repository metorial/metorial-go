package portals

import (
	"encoding/json"
)

// IntegrationsConnectorPortalsListOutputItemsPortal - Portal the integration is listed in.
type IntegrationsConnectorPortalsListOutputItemsPortal struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
}

// IntegrationsConnectorPortalsListOutputItemsListing - How the integration appears in the portal catalog.
type IntegrationsConnectorPortalsListOutputItemsListing struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Name shown in the portal catalog.
	Name string `json:"name"`
	// IsDiscoverable - When `true`, consumers without access see the integration in the catalog and can request access.
	IsDiscoverable bool `json:"is_discoverable"`
}

// IntegrationsConnectorPortalsListOutputItemsAccessConsumerGroup - Consumer group the rule gives access to.
type IntegrationsConnectorPortalsListOutputItemsAccessConsumerGroup struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsConnectorPortalsListOutputItemsAccess represents the integrations connector portals list output items access type.
type IntegrationsConnectorPortalsListOutputItemsAccess struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// ConsumerGroup - Consumer group the rule gives access to.
	ConsumerGroup IntegrationsConnectorPortalsListOutputItemsAccessConsumerGroup `json:"consumer_group"`
}

// IntegrationsConnectorPortalsListOutputItems represents the integrations connector portals list output items type.
type IntegrationsConnectorPortalsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. Same as `listing.id`.
	Id string `json:"id"`
	// Portal - Portal the integration is listed in.
	Portal IntegrationsConnectorPortalsListOutputItemsPortal `json:"portal"`
	// Listing - How the integration appears in the portal catalog.
	Listing IntegrationsConnectorPortalsListOutputItemsListing `json:"listing"`
	// Access - Access rules that let consumer groups in the portal use the integration.
	Access []IntegrationsConnectorPortalsListOutputItemsAccess `json:"access"`
	// ConnectionsCount - Active consumer connections to the integration in this portal.
	ConnectionsCount float64 `json:"connections_count"`
}

// IntegrationsConnectorPortalsListOutputPagination represents the integrations connector portals list output pagination type.
type IntegrationsConnectorPortalsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// IntegrationsConnectorPortalsListOutput represents the integrations connector portals list output type.
type IntegrationsConnectorPortalsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                           `json:"object"`
	Items      []IntegrationsConnectorPortalsListOutputItems    `json:"items"`
	Pagination IntegrationsConnectorPortalsListOutputPagination `json:"pagination"`
}

// MapIntegrationsConnectorPortalsListOutputFromJSON deserializes JSON data into a IntegrationsConnectorPortalsListOutput.
func MapIntegrationsConnectorPortalsListOutputFromJSON(data []byte) (*IntegrationsConnectorPortalsListOutput, error) {
	var v IntegrationsConnectorPortalsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorPortalsListOutputToJSON serializes a IntegrationsConnectorPortalsListOutput to JSON.
func MapIntegrationsConnectorPortalsListOutputToJSON(v *IntegrationsConnectorPortalsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsConnectorPortalsListQuery represents the integrations connector portals list query type.
type IntegrationsConnectorPortalsListQuery struct {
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

// MapIntegrationsConnectorPortalsListQueryFromJSON deserializes JSON data into a IntegrationsConnectorPortalsListQuery.
func MapIntegrationsConnectorPortalsListQueryFromJSON(data []byte) (*IntegrationsConnectorPortalsListQuery, error) {
	var v IntegrationsConnectorPortalsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorPortalsListQueryToJSON serializes a IntegrationsConnectorPortalsListQuery to JSON.
func MapIntegrationsConnectorPortalsListQueryToJSON(v *IntegrationsConnectorPortalsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
