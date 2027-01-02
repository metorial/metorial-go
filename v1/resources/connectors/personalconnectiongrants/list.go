package personalconnectiongrants

import (
	"encoding/json"
	"time"
)

// ConnectorsPersonalConnectionGrantsListOutputItemsConsumerGroup - Consumer group whose members can connect their own accounts.
type ConnectorsPersonalConnectionGrantsListOutputItemsConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsPersonalConnectionGrantsListOutputItemsConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type ConnectorsPersonalConnectionGrantsListOutputItemsConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// ConnectorsPersonalConnectionGrantsListOutputItems represents the connectors personal connection grants list output items type.
type ConnectorsPersonalConnectionGrantsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector the grant applies to.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroup - Consumer group whose members can connect their own accounts.
	ConsumerGroup ConnectorsPersonalConnectionGrantsListOutputItemsConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *ConnectorsPersonalConnectionGrantsListOutputItemsConsumerProfile `json:"consumer_profile,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsPersonalConnectionGrantsListOutputPagination represents the connectors personal connection grants list output pagination type.
type ConnectorsPersonalConnectionGrantsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsPersonalConnectionGrantsListOutput represents the connectors personal connection grants list output type.
type ConnectorsPersonalConnectionGrantsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                                 `json:"object"`
	Items      []ConnectorsPersonalConnectionGrantsListOutputItems    `json:"items"`
	Pagination ConnectorsPersonalConnectionGrantsListOutputPagination `json:"pagination"`
}

// MapConnectorsPersonalConnectionGrantsListOutputFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsListOutput.
func MapConnectorsPersonalConnectionGrantsListOutputFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsListOutput, error) {
	var v ConnectorsPersonalConnectionGrantsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsListOutputToJSON serializes a ConnectorsPersonalConnectionGrantsListOutput to JSON.
func MapConnectorsPersonalConnectionGrantsListOutputToJSON(v *ConnectorsPersonalConnectionGrantsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsPersonalConnectionGrantsListQuery represents the connectors personal connection grants list query type.
type ConnectorsPersonalConnectionGrantsListQuery struct {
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

// MapConnectorsPersonalConnectionGrantsListQueryFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsListQuery.
func MapConnectorsPersonalConnectionGrantsListQueryFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsListQuery, error) {
	var v ConnectorsPersonalConnectionGrantsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsListQueryToJSON serializes a ConnectorsPersonalConnectionGrantsListQuery to JSON.
func MapConnectorsPersonalConnectionGrantsListQueryToJSON(v *ConnectorsPersonalConnectionGrantsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
