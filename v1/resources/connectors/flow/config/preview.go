package config

import (
	"encoding/json"
)

// ConnectorsFlowConfigPreviewOutputConfigAgent - What agents are told, and how they see errors.
type ConnectorsFlowConfigPreviewOutputConfigAgent struct {
	// Instructions - Instructions sent to every agent that connects.
	Instructions *string `json:"instructions,omitempty"`
	// ErrorFormat - `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`.
	ErrorFormat *string `json:"error_format,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigEveryoneProviders represents the connectors flow config preview output config everyone providers type.
type ConnectorsFlowConfigPreviewOutputConfigEveryoneProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigEveryone - What everybody with access to the connector gets. Without it, only people in an audience get something.
type ConnectorsFlowConfigPreviewOutputConfigEveryone struct {
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigEveryoneProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigAudiencesProviders represents the connectors flow config preview output config audiences providers type.
type ConnectorsFlowConfigPreviewOutputConfigAudiencesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigAudiences represents the connectors flow config preview output config audiences type.
type ConnectorsFlowConfigPreviewOutputConfigAudiences struct {
	// Key - Name that identifies the audience for good. A new key is a new audience without grants.
	Key string `json:"key"`
	// Name - Display name. Renaming an audience keeps its grants.
	Name string `json:"name"`
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigAudiencesProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersTools represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewOutputConfigProvidersTools struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersPrompts represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewOutputConfigProvidersPrompts struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersResources represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewOutputConfigProvidersResources struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorProviderError - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorProviderError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProvidersOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigPreviewOutputConfigProvidersOnError struct {
	// ProviderError - What agents see instead of the original error.
	ProviderError *ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorProviderError `json:"provider_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigPreviewOutputConfigProvidersOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigProviders represents the connectors flow config preview output config providers type.
type ConnectorsFlowConfigPreviewOutputConfigProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Tools - Tools to offer. Defaults to all of them.
	Tools *ConnectorsFlowConfigPreviewOutputConfigProvidersTools `json:"tools,omitempty"`
	// Prompts - Prompts to offer. Defaults to all of them.
	Prompts *ConnectorsFlowConfigPreviewOutputConfigProvidersPrompts `json:"prompts,omitempty"`
	// Resources - Resources to offer. Defaults to all of them.
	Resources *ConnectorsFlowConfigPreviewOutputConfigProvidersResources `json:"resources,omitempty"`
	// Overrides - Changes to single tools, by tool key.
	Overrides *map[string]map[string]any `json:"overrides,omitempty"`
	// Middleware - Runs for every call to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigPreviewOutputConfigProvidersOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigVirtualToolsProviders represents the connectors flow config preview output config virtual tools providers type.
type ConnectorsFlowConfigPreviewOutputConfigVirtualToolsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorCodeError - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorCodeError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnError struct {
	// CodeError - What agents see instead of the original error.
	CodeError *ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorCodeError `json:"code_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigVirtualTools represents the connectors flow config preview output config virtual tools type.
type ConnectorsFlowConfigPreviewOutputConfigVirtualTools struct {
	// Key - Name that identifies the entry and that `providers` refers to.
	Key string `json:"key"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Source - TypeScript that calls `declareTool` from `metorial/tools`.
	Source string `json:"source"`
	// TimeoutMs - Longest time the code runs, in milliseconds, from 100 to 30000.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// Providers - Providers whose tools the code can call. Defaults to none.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigVirtualToolsProviders `json:"providers,omitempty"`
	// Middleware - Runs for every call to these tools, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigPreviewOutputConfigVirtualToolsOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigGuidesProviders represents the connectors flow config preview output config guides providers type.
type ConnectorsFlowConfigPreviewOutputConfigGuidesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigGuides represents the connectors flow config preview output config guides type.
type ConnectorsFlowConfigPreviewOutputConfigGuides struct {
	// Key - Name that identifies the guide. Defaults to one made of its title.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Title - Title that agents see in the list of guides.
	Title string `json:"title"`
	// Summary - What the guide helps with. Agents see it before they open the guide.
	Summary *string `json:"summary,omitempty"`
	// Text - Text that agents get when they open the guide.
	Text string `json:"text"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigGuidesProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigSkillsProviders represents the connectors flow config preview output config skills providers type.
type ConnectorsFlowConfigPreviewOutputConfigSkillsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfigSkills represents the connectors flow config preview output config skills type.
type ConnectorsFlowConfigPreviewOutputConfigSkills struct {
	// Key - Name that identifies the entry. Defaults to `skill`.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// SkillId - Skill to share.
	SkillId string `json:"skill_id"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigSkillsProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputConfig - The config as it would be returned after setting it, with every key and default filled in. `null` when it has problems that keep it from being read.
type ConnectorsFlowConfigPreviewOutputConfig struct {
	// Agent - What agents are told, and how they see errors.
	Agent *ConnectorsFlowConfigPreviewOutputConfigAgent `json:"agent,omitempty"`
	// Middleware - Runs for every call, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Everyone - What everybody with access to the connector gets. Without it, only people in an audience get something.
	Everyone *ConnectorsFlowConfigPreviewOutputConfigEveryone `json:"everyone,omitempty"`
	// Audiences - Groups of people who get their own tools. The first one wins where two change the same tool differently.
	Audiences *[]ConnectorsFlowConfigPreviewOutputConfigAudiences `json:"audiences,omitempty"`
	// Providers - Settings that apply wherever a provider is used. Providers without an entry offer everything.
	Providers *[]ConnectorsFlowConfigPreviewOutputConfigProviders `json:"providers,omitempty"`
	// VirtualTools - Tools written in code.
	VirtualTools *[]ConnectorsFlowConfigPreviewOutputConfigVirtualTools `json:"virtual_tools,omitempty"`
	// Guides - Texts that agents read when they need them.
	Guides *[]ConnectorsFlowConfigPreviewOutputConfigGuides `json:"guides,omitempty"`
	// Skills - Skills shared with the people who use the connector.
	Skills *[]ConnectorsFlowConfigPreviewOutputConfigSkills `json:"skills,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputProblems represents the connectors flow config preview output problems type.
type ConnectorsFlowConfigPreviewOutputProblems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Severity - `error` problems block publishing. `warning` problems do not.
	Severity string `json:"severity"`
	// Code - Machine-readable problem code.
	Code string `json:"code"`
	// Message - Human-readable explanation of the problem.
	Message string `json:"message"`
	// Path - Place in the config, with list positions counted from 0. `null` when the problem is about the whole flow.
	Path *string `json:"path,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputDiffChangesSchemaChanges represents the connectors flow config preview output diff changes schema changes type.
type ConnectorsFlowConfigPreviewOutputDiffChangesSchemaChanges struct {
	// Field - Schema that changed.
	Field string `json:"field"`
	// Path - Dotted path of the property inside the schema, with `[]` for array items. Empty for the schema itself.
	Path string `json:"path"`
	// Change - `schema_changed` covers changes without a more specific kind, such as descriptions.
	Change string `json:"change"`
	// Breaking - True when agents calling the tool as before fail: a removed or newly required input property, or a narrowed input type.
	Breaking bool `json:"breaking"`
}

// ConnectorsFlowConfigPreviewOutputDiffChanges represents the connectors flow config preview output diff changes type.
type ConnectorsFlowConfigPreviewOutputDiffChanges struct {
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
	SchemaChanges *[]ConnectorsFlowConfigPreviewOutputDiffChangesSchemaChanges `json:"schema_changes,omitempty"`
}

// ConnectorsFlowConfigPreviewOutputDiff - What setting the config would change for agents, compared with the published flow. New audiences have no `audience_id` yet. `null` when `config` is `null`.
type ConnectorsFlowConfigPreviewOutputDiff struct {
	// Breaking - True when at least one change is breaking.
	Breaking bool `json:"breaking"`
	// Changes - Individual changes, one per affected audience, provider or tool.
	Changes []ConnectorsFlowConfigPreviewOutputDiffChanges `json:"changes"`
}

// ConnectorsFlowConfigPreviewOutputImpactGroups represents the connectors flow config preview output impact groups type.
type ConnectorsFlowConfigPreviewOutputImpactGroups struct {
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

// ConnectorsFlowConfigPreviewOutputImpact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
type ConnectorsFlowConfigPreviewOutputImpact struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Groups - One entry per consumer group whose access changes, plus one for consumers without any audience.
	Groups []ConnectorsFlowConfigPreviewOutputImpactGroups `json:"groups"`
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

// ConnectorsFlowConfigPreviewOutputAdoptionRequired represents the connectors flow config preview output adoption required type.
type ConnectorsFlowConfigPreviewOutputAdoptionRequired struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// AudienceKey - Key of the audience that returns.
	AudienceKey string `json:"audience_key"`
	// AudienceId - ID the audience had before.
	AudienceId string `json:"audience_id"`
	// GrantCount - Grants kept from when the audience was last published.
	GrantCount float64 `json:"grant_count"`
	// ConsumerGroupCount - Consumer groups those grants belong to.
	ConsumerGroupCount float64 `json:"consumer_group_count"`
}

// ConnectorsFlowConfigPreviewOutput represents the connectors flow config preview output type.
type ConnectorsFlowConfigPreviewOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// Config - The config as it would be returned after setting it, with every key and default filled in. `null` when it has problems that keep it from being read.
	Config *ConnectorsFlowConfigPreviewOutputConfig `json:"config,omitempty"`
	// HasChanges - True when the config differs from the published flow. Setting a config without changes publishes nothing.
	HasChanges bool `json:"has_changes"`
	// CanPublish - True when no problem has the severity `error`.
	CanPublish bool `json:"can_publish"`
	// Problems - Problems setting the config would report.
	Problems []ConnectorsFlowConfigPreviewOutputProblems `json:"problems"`
	// Diff - What setting the config would change for agents, compared with the published flow. New audiences have no `audience_id` yet. `null` when `config` is `null`.
	Diff *ConnectorsFlowConfigPreviewOutputDiff `json:"diff,omitempty"`
	// Impact - Who the change affects. `null` when consumer access could not be computed, such as for an invalid draft.
	Impact *ConnectorsFlowConfigPreviewOutputImpact `json:"impact,omitempty"`
	// AdoptionRequired - Audiences that return with grants from an earlier version. Pass their IDs as `adopt_audience_ids` when setting the config.
	AdoptionRequired []ConnectorsFlowConfigPreviewOutputAdoptionRequired `json:"adoption_required"`
	// AudienceIds - IDs of the audiences in this config that existed before, by their key.
	AudienceIds map[string]string `json:"audience_ids"`
	// HasUnpublishedChanges - True when the draft has changes that no version has. Setting a config then fails unless you pass `discard_draft`. Default blocks added for new integrations do not count.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
}

// MapConnectorsFlowConfigPreviewOutputFromJSON deserializes JSON data into a ConnectorsFlowConfigPreviewOutput.
func MapConnectorsFlowConfigPreviewOutputFromJSON(data []byte) (*ConnectorsFlowConfigPreviewOutput, error) {
	var v ConnectorsFlowConfigPreviewOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowConfigPreviewOutputToJSON serializes a ConnectorsFlowConfigPreviewOutput to JSON.
func MapConnectorsFlowConfigPreviewOutputToJSON(v *ConnectorsFlowConfigPreviewOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowConfigPreviewBodyConfigAgent - What agents are told, and how they see errors.
type ConnectorsFlowConfigPreviewBodyConfigAgent struct {
	// Instructions - Instructions sent to every agent that connects.
	Instructions *string `json:"instructions,omitempty"`
	// ErrorFormat - `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`.
	ErrorFormat *string `json:"error_format,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigEveryoneProviders represents the connectors flow config preview body config everyone providers type.
type ConnectorsFlowConfigPreviewBodyConfigEveryoneProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigEveryone - What everybody with access to the connector gets. Without it, only people in an audience get something.
type ConnectorsFlowConfigPreviewBodyConfigEveryone struct {
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigEveryoneProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigAudiencesProviders represents the connectors flow config preview body config audiences providers type.
type ConnectorsFlowConfigPreviewBodyConfigAudiencesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigAudiences represents the connectors flow config preview body config audiences type.
type ConnectorsFlowConfigPreviewBodyConfigAudiences struct {
	// Key - Name that identifies the audience for good. A new key is a new audience without grants.
	Key string `json:"key"`
	// Name - Display name. Renaming an audience keeps its grants.
	Name string `json:"name"`
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigAudiencesProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersTools represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewBodyConfigProvidersTools struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersPrompts represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewBodyConfigProvidersPrompts struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersResources represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigPreviewBodyConfigProvidersResources struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorProviderError - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorProviderError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProvidersOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigPreviewBodyConfigProvidersOnError struct {
	// ProviderError - What agents see instead of the original error.
	ProviderError *ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorProviderError `json:"provider_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigPreviewBodyConfigProvidersOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigProviders represents the connectors flow config preview body config providers type.
type ConnectorsFlowConfigPreviewBodyConfigProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Tools - Tools to offer. Defaults to all of them.
	Tools *ConnectorsFlowConfigPreviewBodyConfigProvidersTools `json:"tools,omitempty"`
	// Prompts - Prompts to offer. Defaults to all of them.
	Prompts *ConnectorsFlowConfigPreviewBodyConfigProvidersPrompts `json:"prompts,omitempty"`
	// Resources - Resources to offer. Defaults to all of them.
	Resources *ConnectorsFlowConfigPreviewBodyConfigProvidersResources `json:"resources,omitempty"`
	// Overrides - Changes to single tools, by tool key.
	Overrides *map[string]map[string]any `json:"overrides,omitempty"`
	// Middleware - Runs for every call to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigPreviewBodyConfigProvidersOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigVirtualToolsProviders represents the connectors flow config preview body config virtual tools providers type.
type ConnectorsFlowConfigPreviewBodyConfigVirtualToolsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorCodeError - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorCodeError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnError struct {
	// CodeError - What agents see instead of the original error.
	CodeError *ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorCodeError `json:"code_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigVirtualTools represents the connectors flow config preview body config virtual tools type.
type ConnectorsFlowConfigPreviewBodyConfigVirtualTools struct {
	// Key - Name that identifies the entry and that `providers` refers to.
	Key string `json:"key"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Source - TypeScript that calls `declareTool` from `metorial/tools`.
	Source string `json:"source"`
	// TimeoutMs - Longest time the code runs, in milliseconds, from 100 to 30000.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// Providers - Providers whose tools the code can call. Defaults to none.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigVirtualToolsProviders `json:"providers,omitempty"`
	// Middleware - Runs for every call to these tools, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigPreviewBodyConfigVirtualToolsOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigGuidesProviders represents the connectors flow config preview body config guides providers type.
type ConnectorsFlowConfigPreviewBodyConfigGuidesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigGuides represents the connectors flow config preview body config guides type.
type ConnectorsFlowConfigPreviewBodyConfigGuides struct {
	// Key - Name that identifies the guide. Defaults to one made of its title.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Title - Title that agents see in the list of guides.
	Title string `json:"title"`
	// Summary - What the guide helps with. Agents see it before they open the guide.
	Summary *string `json:"summary,omitempty"`
	// Text - Text that agents get when they open the guide.
	Text string `json:"text"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigGuidesProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigSkillsProviders represents the connectors flow config preview body config skills providers type.
type ConnectorsFlowConfigPreviewBodyConfigSkillsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfigSkills represents the connectors flow config preview body config skills type.
type ConnectorsFlowConfigPreviewBodyConfigSkills struct {
	// Key - Name that identifies the entry. Defaults to `skill`.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// SkillId - Skill to share.
	SkillId string `json:"skill_id"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigSkillsProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigPreviewBodyConfig - Middleware, audiences and providers of a connector.
type ConnectorsFlowConfigPreviewBodyConfig struct {
	// Agent - What agents are told, and how they see errors.
	Agent *ConnectorsFlowConfigPreviewBodyConfigAgent `json:"agent,omitempty"`
	// Middleware - Runs for every call, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Everyone - What everybody with access to the connector gets. Without it, only people in an audience get something.
	Everyone *ConnectorsFlowConfigPreviewBodyConfigEveryone `json:"everyone,omitempty"`
	// Audiences - Groups of people who get their own tools. The first one wins where two change the same tool differently.
	Audiences *[]ConnectorsFlowConfigPreviewBodyConfigAudiences `json:"audiences,omitempty"`
	// Providers - Settings that apply wherever a provider is used. Providers without an entry offer everything.
	Providers *[]ConnectorsFlowConfigPreviewBodyConfigProviders `json:"providers,omitempty"`
	// VirtualTools - Tools written in code.
	VirtualTools *[]ConnectorsFlowConfigPreviewBodyConfigVirtualTools `json:"virtual_tools,omitempty"`
	// Guides - Texts that agents read when they need them.
	Guides *[]ConnectorsFlowConfigPreviewBodyConfigGuides `json:"guides,omitempty"`
	// Skills - Skills shared with the people who use the connector.
	Skills *[]ConnectorsFlowConfigPreviewBodyConfigSkills `json:"skills,omitempty"`
}

// ConnectorsFlowConfigPreviewBody represents the connectors flow config preview body type.
type ConnectorsFlowConfigPreviewBody struct {
	// Config - Middleware, audiences and providers of a connector.
	Config ConnectorsFlowConfigPreviewBodyConfig `json:"config"`
	// IntegrationIds - Integrations the connector is going to have, at most 50. Defaults to the ones it has now.
	IntegrationIds *[]string `json:"integration_ids,omitempty"`
}

// MapConnectorsFlowConfigPreviewBodyFromJSON deserializes JSON data into a ConnectorsFlowConfigPreviewBody.
func MapConnectorsFlowConfigPreviewBodyFromJSON(data []byte) (*ConnectorsFlowConfigPreviewBody, error) {
	var v ConnectorsFlowConfigPreviewBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowConfigPreviewBodyToJSON serializes a ConnectorsFlowConfigPreviewBody to JSON.
func MapConnectorsFlowConfigPreviewBodyToJSON(v *ConnectorsFlowConfigPreviewBody) ([]byte, error) {
	return json.Marshal(v)
}
