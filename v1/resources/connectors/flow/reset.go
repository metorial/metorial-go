package flow

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowResetOutputDraftProblems represents the connectors flow reset output draft problems type.
type ConnectorsFlowResetOutputDraftProblems struct {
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

// ConnectorsFlowResetOutputDraft - Unpublished working copy of the flow.
type ConnectorsFlowResetOutputDraft struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Document - Flow document being edited. Generated from the connector’s integration providers while the flow is `implicit`.
	Document map[string]any `json:"document"`
	// Revision - Increases with every saved draft. Pass it as `expected_revision` when saving or publishing. `0` while the flow is `implicit`.
	Revision float64 `json:"revision"`
	// Problems - Problems found in the draft. Drafts with `error` problems can be saved but not published.
	Problems []ConnectorsFlowResetOutputDraftProblems `json:"problems"`
	// HasUnpublishedChanges - True when publishing the draft would change what connections get. Layout-only edits do not count. Always `false` while the flow is `implicit`.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
	// UpdatedAt - When the draft was last saved. `null` while the flow is `implicit`.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// ConnectorsFlowResetOutputCurrentVersion - Version that serves connections. `null` until the flow is published.
type ConnectorsFlowResetOutputCurrentVersion struct {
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

// ConnectorsFlowResetOutput represents the connectors flow reset output type.
type ConnectorsFlowResetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. `null` until the connector has a flow record.
	Id *string `json:"id,omitempty"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// Mode - `basic` while connections get every active integration provider of the connector’s integrations. `custom` once a published version serves connections.
	Mode string `json:"mode"`
	// Status - `implicit` while the flow is `basic` and its draft is generated. `draft` once a draft is saved but nothing is published. `published` while the flow is `custom`.
	Status string `json:"status"`
	// Draft - Unpublished working copy of the flow.
	Draft ConnectorsFlowResetOutputDraft `json:"draft"`
	// CurrentVersion - Version that serves connections. `null` until the flow is published.
	CurrentVersion *ConnectorsFlowResetOutputCurrentVersion `json:"current_version,omitempty"`
	// CreatedAt - Creation time. `null` until the first draft is saved.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt - Last update time. `null` until the first draft is saved.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapConnectorsFlowResetOutputFromJSON deserializes JSON data into a ConnectorsFlowResetOutput.
func MapConnectorsFlowResetOutputFromJSON(data []byte) (*ConnectorsFlowResetOutput, error) {
	var v ConnectorsFlowResetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowResetOutputToJSON serializes a ConnectorsFlowResetOutput to JSON.
func MapConnectorsFlowResetOutputToJSON(v *ConnectorsFlowResetOutput) ([]byte, error) {
	return json.Marshal(v)
}
