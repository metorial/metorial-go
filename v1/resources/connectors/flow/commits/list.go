package commits

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowCommitsListOutputItemsVersion - Version the commit publishes or rolls back to. A publish that builds code blocks sets it while `pending`; otherwise `null` unless `status` is `succeeded`.
type ConnectorsFlowCommitsListOutputItemsVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Index - Version number, starting at 1 and increasing with every successful publish.
	Index float64 `json:"index"`
	// AudienceIds - Node IDs of the Audience blocks in this version. Audience grants for other IDs have no effect while this version is current.
	AudienceIds []string `json:"audience_ids"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsFlowCommitsListOutputItemsPreviousVersion - Version that was published before the commit. `null` when nothing was published.
type ConnectorsFlowCommitsListOutputItemsPreviousVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Index - Version number, starting at 1 and increasing with every successful publish.
	Index float64 `json:"index"`
	// AudienceIds - Node IDs of the Audience blocks in this version. Audience grants for other IDs have no effect while this version is current.
	AudienceIds []string `json:"audience_ids"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsFlowCommitsListOutputItems represents the connectors flow commits list output items type.
type ConnectorsFlowCommitsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector whose flow this commit changed.
	ConnectorId string `json:"connector_id"`
	// Type - `publish` creates a new version from the draft. `rollback` makes an earlier version the published one again.
	Type string `json:"type"`
	// Status - `pending` while the commit is being applied. `succeeded` once its version serves connections. `failed` when applying it did not succeed; the published version is unchanged.
	Status string `json:"status"`
	// Message - Message given with the commit. `null` when none was given.
	Message *string `json:"message,omitempty"`
	// Version - Version the commit publishes or rolls back to. A publish that builds code blocks sets it while `pending`; otherwise `null` unless `status` is `succeeded`.
	Version *ConnectorsFlowCommitsListOutputItemsVersion `json:"version,omitempty"`
	// PreviousVersion - Version that was published before the commit. `null` when nothing was published.
	PreviousVersion *ConnectorsFlowCommitsListOutputItemsPreviousVersion `json:"previous_version,omitempty"`
	// CreatedByActorId - Organization actor that made the commit. `null` when Metorial made it.
	CreatedByActorId *string `json:"created_by_actor_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt - When the commit succeeded or failed. `null` while `pending`.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ConnectorsFlowCommitsListOutputPagination represents the connectors flow commits list output pagination type.
type ConnectorsFlowCommitsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsFlowCommitsListOutput represents the connectors flow commits list output type.
type ConnectorsFlowCommitsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                    `json:"object"`
	Items      []ConnectorsFlowCommitsListOutputItems    `json:"items"`
	Pagination ConnectorsFlowCommitsListOutputPagination `json:"pagination"`
}

// MapConnectorsFlowCommitsListOutputFromJSON deserializes JSON data into a ConnectorsFlowCommitsListOutput.
func MapConnectorsFlowCommitsListOutputFromJSON(data []byte) (*ConnectorsFlowCommitsListOutput, error) {
	var v ConnectorsFlowCommitsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCommitsListOutputToJSON serializes a ConnectorsFlowCommitsListOutput to JSON.
func MapConnectorsFlowCommitsListOutputToJSON(v *ConnectorsFlowCommitsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowCommitsListQuery represents the connectors flow commits list query type.
type ConnectorsFlowCommitsListQuery struct {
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

// MapConnectorsFlowCommitsListQueryFromJSON deserializes JSON data into a ConnectorsFlowCommitsListQuery.
func MapConnectorsFlowCommitsListQueryFromJSON(data []byte) (*ConnectorsFlowCommitsListQuery, error) {
	var v ConnectorsFlowCommitsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCommitsListQueryToJSON serializes a ConnectorsFlowCommitsListQuery to JSON.
func MapConnectorsFlowCommitsListQueryToJSON(v *ConnectorsFlowCommitsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
