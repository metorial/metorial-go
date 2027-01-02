package versions

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowVersionsListOutputItemsProblems represents the connectors flow versions list output items problems type.
type ConnectorsFlowVersionsListOutputItemsProblems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Severity - `error` problems block publishing. `warning` problems do not.
	Severity string `json:"severity"`
	// Code - Machine-readable problem code.
	Code string `json:"code"`
	// Message - Human-readable explanation of the problem. Blocks are referenced as `<$node|{node_id}>`; replace each with that block’s name before showing the message.
	Message string `json:"message"`
	// NodeId - Node in the flow document the problem is about. `null` for flow-wide problems.
	NodeId *string `json:"node_id,omitempty"`
	// EdgeId - Edge in the flow document the problem is about. `null` when it is not about an edge.
	EdgeId *string `json:"edge_id,omitempty"`
}

// ConnectorsFlowVersionsListOutputItemsCodeBuildsError - Why the build failed. `null` unless `status` is `failed`.
type ConnectorsFlowVersionsListOutputItemsCodeBuildsError struct {
	// Message - Human-readable explanation of the failure.
	Message string `json:"message"`
	// Line - Line in the block’s source, starting at 1. `null` when unknown.
	Line *float64 `json:"line,omitempty"`
	// Column - Column in the block’s source, starting at 1. `null` when unknown.
	Column *float64 `json:"column,omitempty"`
}

// ConnectorsFlowVersionsListOutputItemsCodeBuilds represents the connectors flow versions list output items code builds type.
type ConnectorsFlowVersionsListOutputItemsCodeBuilds struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// NodeId - Code block in the flow document.
	NodeId string `json:"node_id"`
	// Status - `ready` once the code was deployed and its tools were read. `failed` when it could not be deployed or failed to load.
	Status string `json:"status"`
	// Error - Why the build failed. `null` unless `status` is `failed`.
	Error *ConnectorsFlowVersionsListOutputItemsCodeBuildsError `json:"error,omitempty"`
}

// ConnectorsFlowVersionsListOutputItems represents the connectors flow versions list output items type.
type ConnectorsFlowVersionsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector whose flow this version belongs to.
	ConnectorId string `json:"connector_id"`
	// Index - Version number, starting at 1 and increasing with every publish.
	Index float64 `json:"index"`
	// Status - `building` while the code blocks of a publish are built; the version does not serve connections yet. `ready` once it was published. `failed` when its code did not build or the publish was refused; `problems` says why.
	Status string `json:"status"`
	// Problems - Why the publish of this version failed. Empty unless `status` is `failed`.
	Problems []ConnectorsFlowVersionsListOutputItemsProblems `json:"problems"`
	// CodeBuilds - Build of each code block the version runs: Virtual Tools, Access Check, Transform and Filter Tools in code mode. Empty for versions without code.
	CodeBuilds []ConnectorsFlowVersionsListOutputItemsCodeBuilds `json:"code_builds"`
	// CommitId - Publish commit that created this version.
	CommitId *string `json:"commit_id,omitempty"`
	// Message - Message of the publish commit. `null` when none was given.
	Message *string `json:"message,omitempty"`
	// PublishedByActorId - Organization actor that published the version. `null` when it was published by Metorial.
	PublishedByActorId *string `json:"published_by_actor_id,omitempty"`
	// Definition - Flow document the version was published from. Only returned when retrieving a single version; `null` in lists.
	Definition *map[string]any `json:"definition,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsFlowVersionsListOutputPagination represents the connectors flow versions list output pagination type.
type ConnectorsFlowVersionsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsFlowVersionsListOutput represents the connectors flow versions list output type.
type ConnectorsFlowVersionsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                     `json:"object"`
	Items      []ConnectorsFlowVersionsListOutputItems    `json:"items"`
	Pagination ConnectorsFlowVersionsListOutputPagination `json:"pagination"`
}

// MapConnectorsFlowVersionsListOutputFromJSON deserializes JSON data into a ConnectorsFlowVersionsListOutput.
func MapConnectorsFlowVersionsListOutputFromJSON(data []byte) (*ConnectorsFlowVersionsListOutput, error) {
	var v ConnectorsFlowVersionsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowVersionsListOutputToJSON serializes a ConnectorsFlowVersionsListOutput to JSON.
func MapConnectorsFlowVersionsListOutputToJSON(v *ConnectorsFlowVersionsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowVersionsListQuery represents the connectors flow versions list query type.
type ConnectorsFlowVersionsListQuery struct {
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

// MapConnectorsFlowVersionsListQueryFromJSON deserializes JSON data into a ConnectorsFlowVersionsListQuery.
func MapConnectorsFlowVersionsListQueryFromJSON(data []byte) (*ConnectorsFlowVersionsListQuery, error) {
	var v ConnectorsFlowVersionsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowVersionsListQueryToJSON serializes a ConnectorsFlowVersionsListQuery to JSON.
func MapConnectorsFlowVersionsListQueryToJSON(v *ConnectorsFlowVersionsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
