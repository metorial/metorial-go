package flow

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowPublishOutputFlowDraftProblems represents the connectors flow publish output flow draft problems type.
type ConnectorsFlowPublishOutputFlowDraftProblems struct {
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

// ConnectorsFlowPublishOutputFlowDraft - Unpublished working copy of the flow.
type ConnectorsFlowPublishOutputFlowDraft struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Document - Flow document being edited. Generated from the connector’s integration providers while the flow is `implicit`.
	Document map[string]any `json:"document"`
	// Revision - Increases with every saved draft. Pass it as `expected_revision` when saving or publishing. `0` while the flow is `implicit`.
	Revision float64 `json:"revision"`
	// Problems - Problems found in the draft. Drafts with `error` problems can be saved but not published.
	Problems []ConnectorsFlowPublishOutputFlowDraftProblems `json:"problems"`
	// HasUnpublishedChanges - True when publishing the draft would change what connections get. Layout-only edits do not count. Always `false` while the flow is `implicit`.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
	// UpdatedAt - When the draft was last saved. `null` while the flow is `implicit`.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// ConnectorsFlowPublishOutputFlowCurrentVersion - Version that serves connections. `null` until the flow is published.
type ConnectorsFlowPublishOutputFlowCurrentVersion struct {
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

// ConnectorsFlowPublishOutputFlow - Flow after the commit.
type ConnectorsFlowPublishOutputFlow struct {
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
	Draft ConnectorsFlowPublishOutputFlowDraft `json:"draft"`
	// CurrentVersion - Version that serves connections. `null` until the flow is published.
	CurrentVersion *ConnectorsFlowPublishOutputFlowCurrentVersion `json:"current_version,omitempty"`
	// CreatedAt - Creation time. `null` until the first draft is saved.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt - Last update time. `null` until the first draft is saved.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// ConnectorsFlowPublishOutputCommitVersion - Version the commit publishes or rolls back to. A publish that builds code blocks sets it while `pending`; otherwise `null` unless `status` is `succeeded`.
type ConnectorsFlowPublishOutputCommitVersion struct {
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

// ConnectorsFlowPublishOutputCommitPreviousVersion - Version that was published before the commit. `null` when nothing was published.
type ConnectorsFlowPublishOutputCommitPreviousVersion struct {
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

// ConnectorsFlowPublishOutputCommit - Commit that published or rolled back the flow.
type ConnectorsFlowPublishOutputCommit struct {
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
	Version *ConnectorsFlowPublishOutputCommitVersion `json:"version,omitempty"`
	// PreviousVersion - Version that was published before the commit. `null` when nothing was published.
	PreviousVersion *ConnectorsFlowPublishOutputCommitPreviousVersion `json:"previous_version,omitempty"`
	// CreatedByActorId - Organization actor that made the commit. `null` when Metorial made it.
	CreatedByActorId *string `json:"created_by_actor_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt - When the commit succeeded or failed. `null` while `pending`.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ConnectorsFlowPublishOutputDiffChangesSchemaChanges represents the connectors flow publish output diff changes schema changes type.
type ConnectorsFlowPublishOutputDiffChangesSchemaChanges struct {
	// Field - Schema that changed.
	Field string `json:"field"`
	// Path - Dotted path of the property inside the schema, with `[]` for array items. Empty for the schema itself.
	Path string `json:"path"`
	// Change - `schema_changed` covers changes without a more specific kind, such as descriptions.
	Change string `json:"change"`
	// Breaking - True when agents calling the tool as before fail: a removed or newly required input property, or a narrowed input type.
	Breaking bool `json:"breaking"`
}

// ConnectorsFlowPublishOutputDiffChanges represents the connectors flow publish output diff changes type.
type ConnectorsFlowPublishOutputDiffChanges struct {
	// Kind - `slot_added` and `slot_removed` mean callers gained or lost access to an integration provider. `tool_schema_changed` means the input or output schema of a virtual tool changed. `protective_removed` means a tool lost a guard block such as a content guard or access check.
	Kind string `json:"kind"`
	// Breaking - True when agents or grants that rely on the previous version stop working.
	Breaking bool `json:"breaking"`
	// AudienceId - Node ID of the Audience block that changed. `null` unless `kind` is an audience change.
	AudienceId *string `json:"audience_id,omitempty"`
	// AudienceName - Name of the Audience block in the version that has it. `null` unless `kind` is an audience change.
	AudienceName *string `json:"audience_name,omitempty"`
	// IntegrationProviderId - Integration provider that was added or removed. `null` unless `kind` is a slot change.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// Tool - Tool that changed. `null` unless `kind` is a tool change.
	Tool *map[string]any `json:"tool,omitempty"`
	// ExposedName - Tool name agents see. `null` for renames and non-tool changes.
	ExposedName *string `json:"exposed_name,omitempty"`
	// From - Previous tool name. `null` unless `kind` is `tool_renamed`.
	From *string `json:"from,omitempty"`
	// To - New tool name. `null` unless `kind` is `tool_renamed`.
	To *string `json:"to,omitempty"`
	// SchemaChanges - Schema changes of the tool. `null` unless `kind` is `tool_schema_changed`.
	SchemaChanges *[]ConnectorsFlowPublishOutputDiffChangesSchemaChanges `json:"schema_changes,omitempty"`
}

// ConnectorsFlowPublishOutputDiff - What changed compared with the previously published version, or with the implicit flow on the first publish.
type ConnectorsFlowPublishOutputDiff struct {
	// Breaking - True when at least one change is breaking.
	Breaking bool `json:"breaking"`
	// Changes - Individual changes, one per affected audience, provider or tool.
	Changes []ConnectorsFlowPublishOutputDiffChanges `json:"changes"`
}

// ConnectorsFlowPublishOutputImpactGroups represents the connectors flow publish output impact groups type.
type ConnectorsFlowPublishOutputImpactGroups struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector the consumer group reaches the integration through.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroupId - Consumer group with audience grants on the connector. `null` for consumers without any audience.
	ConsumerGroupId *string `json:"consumer_group_id,omitempty"`
	// ConsumerGroupName - Name of the consumer group. `null` for consumers without any audience.
	ConsumerGroupName *string `json:"consumer_group_name,omitempty"`
	// AudienceIdsBefore - Audiences the group holds in the current version.
	AudienceIdsBefore []string `json:"audience_ids_before"`
	// AudienceIdsAfter - Audiences the group holds after the change.
	AudienceIdsAfter []string `json:"audience_ids_after"`
	// IntegrationProviderIdsGained - Integration providers the group gains.
	IntegrationProviderIdsGained []string `json:"integration_provider_ids_gained"`
	// IntegrationProviderIdsLost - Integration providers the group loses.
	IntegrationProviderIdsLost []string `json:"integration_provider_ids_lost"`
	// ToolsGained - Tools the group gains.
	ToolsGained []string `json:"tools_gained"`
	// ToolsLost - Tools the group loses, including renamed ones by their old name.
	ToolsLost []string `json:"tools_lost"`
}

// ConnectorsFlowPublishOutputImpact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
type ConnectorsFlowPublishOutputImpact struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Groups - One entry per consumer group whose access changes, plus one for consumers without any audience.
	Groups []ConnectorsFlowPublishOutputImpactGroups `json:"groups"`
	// EntitlementsAffected - Existing consumer entitlements whose audiences or providers change.
	EntitlementsAffected float64 `json:"entitlements_affected"`
	// AccountsBecomingMissing - Providers consumers gain without a connected account. They show as missing until the consumer connects one.
	AccountsBecomingMissing float64 `json:"accounts_becoming_missing"`
	// AccountsBecomingDormant - Connected accounts on providers consumers lose that no other connector they can use still uses. They stop serving tools and are archived after 30 days unless a connector uses the provider again.
	AccountsBecomingDormant float64 `json:"accounts_becoming_dormant"`
	// AccountsStillUsedElsewhere - Connected accounts on providers consumers lose through this connector that another connector they can use still uses. They keep working there.
	AccountsStillUsedElsewhere float64 `json:"accounts_still_used_elsewhere"`
	// Truncated - True when the counts stopped early on a very large connector and are lower bounds.
	Truncated bool `json:"truncated"`
}

// ConnectorsFlowPublishOutputWarnings represents the connectors flow publish output warnings type.
type ConnectorsFlowPublishOutputWarnings struct {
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

// ConnectorsFlowPublishOutput represents the connectors flow publish output type.
type ConnectorsFlowPublishOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Flow - Flow after the commit.
	Flow ConnectorsFlowPublishOutputFlow `json:"flow"`
	// Commit - Commit that published or rolled back the flow.
	Commit ConnectorsFlowPublishOutputCommit `json:"commit"`
	// Diff - What changed compared with the previously published version, or with the implicit flow on the first publish.
	Diff ConnectorsFlowPublishOutputDiff `json:"diff"`
	// Impact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
	Impact *ConnectorsFlowPublishOutputImpact `json:"impact,omitempty"`
	// Warnings - Non-blocking problems found while publishing. Empty for rollbacks.
	Warnings []ConnectorsFlowPublishOutputWarnings `json:"warnings"`
}

// MapConnectorsFlowPublishOutputFromJSON deserializes JSON data into a ConnectorsFlowPublishOutput.
func MapConnectorsFlowPublishOutputFromJSON(data []byte) (*ConnectorsFlowPublishOutput, error) {
	var v ConnectorsFlowPublishOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowPublishOutputToJSON serializes a ConnectorsFlowPublishOutput to JSON.
func MapConnectorsFlowPublishOutputToJSON(v *ConnectorsFlowPublishOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowPublishBody represents the connectors flow publish body type.
type ConnectorsFlowPublishBody struct {
	// ExpectedRevision - Draft `revision` your change is based on. The request fails with `connector_flow_revision_conflict` if the draft changed since. Use `0` for an `implicit` flow.
	ExpectedRevision float64 `json:"expected_revision"`
	// Message - Message stored with the commit, such as what changed and why.
	Message *string `json:"message,omitempty"`
	// ConfirmBreaking - Set to `true` to publish changes that remove or rename tools or audiences. Without it, a breaking change fails with `breaking_changes_unconfirmed` and the diff.
	ConfirmBreaking *bool `json:"confirm_breaking,omitempty"`
	// AdoptAudienceIds - Audiences that return with grants from an earlier version, at most 100. Listing one confirms those grants apply again. Without it, publishing fails with `audience_adoption_required`.
	AdoptAudienceIds *[]string `json:"adopt_audience_ids,omitempty"`
}

// MapConnectorsFlowPublishBodyFromJSON deserializes JSON data into a ConnectorsFlowPublishBody.
func MapConnectorsFlowPublishBodyFromJSON(data []byte) (*ConnectorsFlowPublishBody, error) {
	var v ConnectorsFlowPublishBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowPublishBodyToJSON serializes a ConnectorsFlowPublishBody to JSON.
func MapConnectorsFlowPublishBodyToJSON(v *ConnectorsFlowPublishBody) ([]byte, error) {
	return json.Marshal(v)
}
