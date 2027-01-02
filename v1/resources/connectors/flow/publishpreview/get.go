package publishpreview

import (
	"encoding/json"
)

// ConnectorsFlowPublishPreviewGetOutputDiffChangesSchemaChanges represents the connectors flow publish preview get output diff changes schema changes type.
type ConnectorsFlowPublishPreviewGetOutputDiffChangesSchemaChanges struct {
	// Field - Schema that changed.
	Field string `json:"field"`
	// Path - Dotted path of the property inside the schema, with `[]` for array items. Empty for the schema itself.
	Path string `json:"path"`
	// Change - `schema_changed` covers changes without a more specific kind, such as descriptions.
	Change string `json:"change"`
	// Breaking - True when agents calling the tool as before fail: a removed or newly required input property, or a narrowed input type.
	Breaking bool `json:"breaking"`
}

// ConnectorsFlowPublishPreviewGetOutputDiffChanges represents the connectors flow publish preview get output diff changes type.
type ConnectorsFlowPublishPreviewGetOutputDiffChanges struct {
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
	SchemaChanges *[]ConnectorsFlowPublishPreviewGetOutputDiffChangesSchemaChanges `json:"schema_changes,omitempty"`
}

// ConnectorsFlowPublishPreviewGetOutputDiff - What publishing the draft would change compared with the published version, or with the implicit flow before the first publish. `null` when the draft document is invalid.
type ConnectorsFlowPublishPreviewGetOutputDiff struct {
	// Breaking - True when at least one change is breaking.
	Breaking bool `json:"breaking"`
	// Changes - Individual changes, one per affected audience, provider or tool.
	Changes []ConnectorsFlowPublishPreviewGetOutputDiffChanges `json:"changes"`
}

// ConnectorsFlowPublishPreviewGetOutputProblems represents the connectors flow publish preview get output problems type.
type ConnectorsFlowPublishPreviewGetOutputProblems struct {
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

// ConnectorsFlowPublishPreviewGetOutputImpactGroups represents the connectors flow publish preview get output impact groups type.
type ConnectorsFlowPublishPreviewGetOutputImpactGroups struct {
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

// ConnectorsFlowPublishPreviewGetOutputImpact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
type ConnectorsFlowPublishPreviewGetOutputImpact struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Groups - One entry per consumer group whose access changes, plus one for consumers without any audience.
	Groups []ConnectorsFlowPublishPreviewGetOutputImpactGroups `json:"groups"`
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

// ConnectorsFlowPublishPreviewGetOutputAdoptionRequired represents the connectors flow publish preview get output adoption required type.
type ConnectorsFlowPublishPreviewGetOutputAdoptionRequired struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// AudienceId - Node ID of the Audience block that returns.
	AudienceId string `json:"audience_id"`
	// GrantCount - Grants kept from when the audience was last published.
	GrantCount float64 `json:"grant_count"`
	// ConsumerGroupCount - Consumer groups those grants belong to.
	ConsumerGroupCount float64 `json:"consumer_group_count"`
}

// ConnectorsFlowPublishPreviewGetOutput represents the connectors flow publish preview get output type.
type ConnectorsFlowPublishPreviewGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// DraftRevision - Draft `revision` the preview was computed for. Pass it as `expected_revision` to publish exactly this draft.
	DraftRevision float64 `json:"draft_revision"`
	// CanPublish - True when the draft has no `error` problems and can be published.
	CanPublish bool `json:"can_publish"`
	// Diff - What publishing the draft would change compared with the published version, or with the implicit flow before the first publish. `null` when the draft document is invalid.
	Diff *ConnectorsFlowPublishPreviewGetOutputDiff `json:"diff,omitempty"`
	// Problems - Problems publishing would report.
	Problems []ConnectorsFlowPublishPreviewGetOutputProblems `json:"problems"`
	// Impact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
	Impact *ConnectorsFlowPublishPreviewGetOutputImpact `json:"impact,omitempty"`
	// AdoptionRequired - Audiences that return with grants from an earlier version. Pass their IDs as `adopt_audience_ids` to publish.
	AdoptionRequired []ConnectorsFlowPublishPreviewGetOutputAdoptionRequired `json:"adoption_required"`
}

// MapConnectorsFlowPublishPreviewGetOutputFromJSON deserializes JSON data into a ConnectorsFlowPublishPreviewGetOutput.
func MapConnectorsFlowPublishPreviewGetOutputFromJSON(data []byte) (*ConnectorsFlowPublishPreviewGetOutput, error) {
	var v ConnectorsFlowPublishPreviewGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowPublishPreviewGetOutputToJSON serializes a ConnectorsFlowPublishPreviewGetOutput to JSON.
func MapConnectorsFlowPublishPreviewGetOutputToJSON(v *ConnectorsFlowPublishPreviewGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
