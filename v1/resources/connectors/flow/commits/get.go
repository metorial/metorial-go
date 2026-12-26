package commits

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowCommitsGetOutputVersion - Version the commit publishes or rolls back to. A publish that builds code blocks sets it while `pending`; otherwise `null` unless `status` is `succeeded`.
type ConnectorsFlowCommitsGetOutputVersion struct {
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

// ConnectorsFlowCommitsGetOutputPreviousVersion - Version that was published before the commit. `null` when nothing was published.
type ConnectorsFlowCommitsGetOutputPreviousVersion struct {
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

// ConnectorsFlowCommitsGetOutput represents the connectors flow commits get output type.
type ConnectorsFlowCommitsGetOutput struct {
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
	Version *ConnectorsFlowCommitsGetOutputVersion `json:"version,omitempty"`
	// PreviousVersion - Version that was published before the commit. `null` when nothing was published.
	PreviousVersion *ConnectorsFlowCommitsGetOutputPreviousVersion `json:"previous_version,omitempty"`
	// CreatedByActorId - Organization actor that made the commit. `null` when Metorial made it.
	CreatedByActorId *string `json:"created_by_actor_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt - When the commit succeeded or failed. `null` while `pending`.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// MapConnectorsFlowCommitsGetOutputFromJSON deserializes JSON data into a ConnectorsFlowCommitsGetOutput.
func MapConnectorsFlowCommitsGetOutputFromJSON(data []byte) (*ConnectorsFlowCommitsGetOutput, error) {
	var v ConnectorsFlowCommitsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCommitsGetOutputToJSON serializes a ConnectorsFlowCommitsGetOutput to JSON.
func MapConnectorsFlowCommitsGetOutputToJSON(v *ConnectorsFlowCommitsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
