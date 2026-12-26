package audiencegrants

import (
	"encoding/json"
	"time"
)

// ConnectorsAudienceGrantsListOutputItemsAudience - Audience the grant is for.
type ConnectorsAudienceGrantsListOutputItemsAudience struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Node ID of the Audience block. Same as `audience_id`.
	Id string `json:"id"`
	// Name - Name of the Audience block: from the version that last published it, or from the draft while it is `draft`. `null` when neither has the block.
	Name *string `json:"name,omitempty"`
	// Status - Whether the grant is live. `published` when the current version has the audience, and only then do members get access through it. `draft` when no version has published it yet. `removed` when an earlier version had it and the current one doesn’t; the grant comes back into effect if a later version publishes it again.
	Status string `json:"status"`
}

// ConnectorsAudienceGrantsListOutputItemsConsumerGroup - Consumer group whose members belong to the audience.
type ConnectorsAudienceGrantsListOutputItemsConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsAudienceGrantsListOutputItems represents the connectors audience grants list output items type.
type ConnectorsAudienceGrantsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector whose flow defines the audience.
	ConnectorId string `json:"connector_id"`
	// AudienceId - Node ID of the Audience block in the connector’s flow. The grant has no effect while the published flow has no Audience block with this ID.
	AudienceId string `json:"audience_id"`
	// Audience - Audience the grant is for.
	Audience ConnectorsAudienceGrantsListOutputItemsAudience `json:"audience"`
	// ConsumerGroup - Consumer group whose members belong to the audience.
	ConsumerGroup ConnectorsAudienceGrantsListOutputItemsConsumerGroup `json:"consumer_group"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsAudienceGrantsListOutputPagination represents the connectors audience grants list output pagination type.
type ConnectorsAudienceGrantsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsAudienceGrantsListOutput represents the connectors audience grants list output type.
type ConnectorsAudienceGrantsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                       `json:"object"`
	Items      []ConnectorsAudienceGrantsListOutputItems    `json:"items"`
	Pagination ConnectorsAudienceGrantsListOutputPagination `json:"pagination"`
}

// MapConnectorsAudienceGrantsListOutputFromJSON deserializes JSON data into a ConnectorsAudienceGrantsListOutput.
func MapConnectorsAudienceGrantsListOutputFromJSON(data []byte) (*ConnectorsAudienceGrantsListOutput, error) {
	var v ConnectorsAudienceGrantsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceGrantsListOutputToJSON serializes a ConnectorsAudienceGrantsListOutput to JSON.
func MapConnectorsAudienceGrantsListOutputToJSON(v *ConnectorsAudienceGrantsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsAudienceGrantsListQuery represents the connectors audience grants list query type.
type ConnectorsAudienceGrantsListQuery struct {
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
	// AudienceId - Only return grants for one of these audiences, at most 100.
	AudienceId *any `json:"audience_id,omitempty"`
}

// MapConnectorsAudienceGrantsListQueryFromJSON deserializes JSON data into a ConnectorsAudienceGrantsListQuery.
func MapConnectorsAudienceGrantsListQueryFromJSON(data []byte) (*ConnectorsAudienceGrantsListQuery, error) {
	var v ConnectorsAudienceGrantsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceGrantsListQueryToJSON serializes a ConnectorsAudienceGrantsListQuery to JSON.
func MapConnectorsAudienceGrantsListQueryToJSON(v *ConnectorsAudienceGrantsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
