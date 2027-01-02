package versions

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowVersionsGetOutputProblems represents the connectors flow versions get output problems type.
type ConnectorsFlowVersionsGetOutputProblems struct {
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

// ConnectorsFlowVersionsGetOutputCodeBuildsError - Why the build failed. `null` unless `status` is `failed`.
type ConnectorsFlowVersionsGetOutputCodeBuildsError struct {
	// Message - Human-readable explanation of the failure.
	Message string `json:"message"`
	// Line - Line in the block’s source, starting at 1. `null` when unknown.
	Line *float64 `json:"line,omitempty"`
	// Column - Column in the block’s source, starting at 1. `null` when unknown.
	Column *float64 `json:"column,omitempty"`
}

// ConnectorsFlowVersionsGetOutputCodeBuilds represents the connectors flow versions get output code builds type.
type ConnectorsFlowVersionsGetOutputCodeBuilds struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// NodeId - Code block in the flow document.
	NodeId string `json:"node_id"`
	// Status - `ready` once the code was deployed and its tools were read. `failed` when it could not be deployed or failed to load.
	Status string `json:"status"`
	// Error - Why the build failed. `null` unless `status` is `failed`.
	Error *ConnectorsFlowVersionsGetOutputCodeBuildsError `json:"error,omitempty"`
}

// ConnectorsFlowVersionsGetOutput represents the connectors flow versions get output type.
type ConnectorsFlowVersionsGetOutput struct {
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
	Problems []ConnectorsFlowVersionsGetOutputProblems `json:"problems"`
	// CodeBuilds - Build of each code block the version runs: Virtual Tools, Access Check, Transform and Filter Tools in code mode. Empty for versions without code.
	CodeBuilds []ConnectorsFlowVersionsGetOutputCodeBuilds `json:"code_builds"`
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

// MapConnectorsFlowVersionsGetOutputFromJSON deserializes JSON data into a ConnectorsFlowVersionsGetOutput.
func MapConnectorsFlowVersionsGetOutputFromJSON(data []byte) (*ConnectorsFlowVersionsGetOutput, error) {
	var v ConnectorsFlowVersionsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowVersionsGetOutputToJSON serializes a ConnectorsFlowVersionsGetOutput to JSON.
func MapConnectorsFlowVersionsGetOutputToJSON(v *ConnectorsFlowVersionsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
