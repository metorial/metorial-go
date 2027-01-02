package config

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowConfigSetOutputConfigAgent - What agents are told, and how they see errors.
type ConnectorsFlowConfigSetOutputConfigAgent struct {
	// Instructions - Instructions sent to every agent that connects.
	Instructions *string `json:"instructions,omitempty"`
	// ErrorFormat - `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`.
	ErrorFormat *string `json:"error_format,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigEveryoneProviders represents the connectors flow config set output config everyone providers type.
type ConnectorsFlowConfigSetOutputConfigEveryoneProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigEveryone - What everybody with access to the connector gets. Without it, only people in an audience get something.
type ConnectorsFlowConfigSetOutputConfigEveryone struct {
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigSetOutputConfigEveryoneProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigAudiencesProviders represents the connectors flow config set output config audiences providers type.
type ConnectorsFlowConfigSetOutputConfigAudiencesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigAudiences represents the connectors flow config set output config audiences type.
type ConnectorsFlowConfigSetOutputConfigAudiences struct {
	// Key - Name that identifies the audience for good. A new key is a new audience without grants.
	Key string `json:"key"`
	// Name - Display name. Renaming an audience keeps its grants.
	Name string `json:"name"`
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigSetOutputConfigAudiencesProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersTools represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetOutputConfigProvidersTools struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersPrompts represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetOutputConfigProvidersPrompts struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersResources represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetOutputConfigProvidersResources struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersOnErrorProviderError - What agents see instead of the original error.
type ConnectorsFlowConfigSetOutputConfigProvidersOnErrorProviderError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigSetOutputConfigProvidersOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProvidersOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigSetOutputConfigProvidersOnError struct {
	// ProviderError - What agents see instead of the original error.
	ProviderError *ConnectorsFlowConfigSetOutputConfigProvidersOnErrorProviderError `json:"provider_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigSetOutputConfigProvidersOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigProviders represents the connectors flow config set output config providers type.
type ConnectorsFlowConfigSetOutputConfigProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Tools - Tools to offer. Defaults to all of them.
	Tools *ConnectorsFlowConfigSetOutputConfigProvidersTools `json:"tools,omitempty"`
	// Prompts - Prompts to offer. Defaults to all of them.
	Prompts *ConnectorsFlowConfigSetOutputConfigProvidersPrompts `json:"prompts,omitempty"`
	// Resources - Resources to offer. Defaults to all of them.
	Resources *ConnectorsFlowConfigSetOutputConfigProvidersResources `json:"resources,omitempty"`
	// Overrides - Changes to single tools, by tool key.
	Overrides *map[string]map[string]any `json:"overrides,omitempty"`
	// Middleware - Runs for every call to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigSetOutputConfigProvidersOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigVirtualToolsProviders represents the connectors flow config set output config virtual tools providers type.
type ConnectorsFlowConfigSetOutputConfigVirtualToolsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorCodeError - What agents see instead of the original error.
type ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorCodeError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigVirtualToolsOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigSetOutputConfigVirtualToolsOnError struct {
	// CodeError - What agents see instead of the original error.
	CodeError *ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorCodeError `json:"code_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigSetOutputConfigVirtualToolsOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigVirtualTools represents the connectors flow config set output config virtual tools type.
type ConnectorsFlowConfigSetOutputConfigVirtualTools struct {
	// Key - Name that identifies the entry and that `providers` refers to.
	Key string `json:"key"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Source - TypeScript that calls `declareTool` from `metorial/tools`.
	Source string `json:"source"`
	// TimeoutMs - Longest time the code runs, in milliseconds, from 100 to 30000.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// Providers - Providers whose tools the code can call. Defaults to none.
	Providers *[]ConnectorsFlowConfigSetOutputConfigVirtualToolsProviders `json:"providers,omitempty"`
	// Middleware - Runs for every call to these tools, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigSetOutputConfigVirtualToolsOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigGuidesProviders represents the connectors flow config set output config guides providers type.
type ConnectorsFlowConfigSetOutputConfigGuidesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigGuides represents the connectors flow config set output config guides type.
type ConnectorsFlowConfigSetOutputConfigGuides struct {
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
	Providers *[]ConnectorsFlowConfigSetOutputConfigGuidesProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigSkillsProviders represents the connectors flow config set output config skills providers type.
type ConnectorsFlowConfigSetOutputConfigSkillsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfigSkills represents the connectors flow config set output config skills type.
type ConnectorsFlowConfigSetOutputConfigSkills struct {
	// Key - Name that identifies the entry. Defaults to `skill`.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// SkillId - Skill to share.
	SkillId string `json:"skill_id"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigSetOutputConfigSkillsProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigSetOutputConfig - Published flow, with every key and default filled in. `null` while `mode` is `basic`, or when `unsupported` lists reasons.
type ConnectorsFlowConfigSetOutputConfig struct {
	// Agent - What agents are told, and how they see errors.
	Agent *ConnectorsFlowConfigSetOutputConfigAgent `json:"agent,omitempty"`
	// Middleware - Runs for every call, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Everyone - What everybody with access to the connector gets. Without it, only people in an audience get something.
	Everyone *ConnectorsFlowConfigSetOutputConfigEveryone `json:"everyone,omitempty"`
	// Audiences - Groups of people who get their own tools. The first one wins where two change the same tool differently.
	Audiences *[]ConnectorsFlowConfigSetOutputConfigAudiences `json:"audiences,omitempty"`
	// Providers - Settings that apply wherever a provider is used. Providers without an entry offer everything.
	Providers *[]ConnectorsFlowConfigSetOutputConfigProviders `json:"providers,omitempty"`
	// VirtualTools - Tools written in code.
	VirtualTools *[]ConnectorsFlowConfigSetOutputConfigVirtualTools `json:"virtual_tools,omitempty"`
	// Guides - Texts that agents read when they need them.
	Guides *[]ConnectorsFlowConfigSetOutputConfigGuides `json:"guides,omitempty"`
	// Skills - Skills shared with the people who use the connector.
	Skills *[]ConnectorsFlowConfigSetOutputConfigSkills `json:"skills,omitempty"`
}

// ConnectorsFlowConfigSetOutputUnsupported represents the connectors flow config set output unsupported type.
type ConnectorsFlowConfigSetOutputUnsupported struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Code - Machine-readable reason.
	Code string `json:"code"`
	// Message - Human-readable explanation of the reason.
	Message string `json:"message"`
	// NodeIds - Blocks of the published flow that cause it.
	NodeIds []string `json:"node_ids"`
}

// ConnectorsFlowConfigSetOutputVersionProblems represents the connectors flow config set output version problems type.
type ConnectorsFlowConfigSetOutputVersionProblems struct {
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

// ConnectorsFlowConfigSetOutputVersion - Version published last. `null` when nothing was published since the flow became `basic`.
type ConnectorsFlowConfigSetOutputVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Index - Version number, starting at 1 and increasing with every publish.
	Index float64 `json:"index"`
	// Status - `building` while its code is built. `ready` once it serves connections. `failed` when it could not be published; `config` then still shows the version before it.
	Status string `json:"status"`
	// Problems - Why publishing it failed. Empty unless `status` is `failed`.
	Problems []ConnectorsFlowConfigSetOutputVersionProblems `json:"problems"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsFlowConfigSetOutput represents the connectors flow config set output type.
type ConnectorsFlowConfigSetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// Mode - `basic` while consumers get every tool of every integration. `custom` once a published version serves connections.
	Mode string `json:"mode"`
	// Config - Published flow, with every key and default filled in. `null` while `mode` is `basic`, or when `unsupported` lists reasons.
	Config *ConnectorsFlowConfigSetOutputConfig `json:"config,omitempty"`
	// Unsupported - Why the published flow can’t be written as a config. Setting a config replaces such a flow.
	Unsupported []ConnectorsFlowConfigSetOutputUnsupported `json:"unsupported"`
	// AudienceIds - IDs of the published audiences, by their key. Also filled when `config` is `null`.
	AudienceIds map[string]string `json:"audience_ids"`
	// Version - Version published last. `null` when nothing was published since the flow became `basic`.
	Version *ConnectorsFlowConfigSetOutputVersion `json:"version,omitempty"`
	// HasUnpublishedChanges - True when the draft has changes that no version has. Setting a config then fails unless you pass `discard_draft`. Default blocks added for new integrations do not count.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
}

// MapConnectorsFlowConfigSetOutputFromJSON deserializes JSON data into a ConnectorsFlowConfigSetOutput.
func MapConnectorsFlowConfigSetOutputFromJSON(data []byte) (*ConnectorsFlowConfigSetOutput, error) {
	var v ConnectorsFlowConfigSetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowConfigSetOutputToJSON serializes a ConnectorsFlowConfigSetOutput to JSON.
func MapConnectorsFlowConfigSetOutputToJSON(v *ConnectorsFlowConfigSetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowConfigSetBodyConfigAgent - What agents are told, and how they see errors.
type ConnectorsFlowConfigSetBodyConfigAgent struct {
	// Instructions - Instructions sent to every agent that connects.
	Instructions *string `json:"instructions,omitempty"`
	// ErrorFormat - `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`.
	ErrorFormat *string `json:"error_format,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigEveryoneProviders represents the connectors flow config set body config everyone providers type.
type ConnectorsFlowConfigSetBodyConfigEveryoneProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigEveryone - What everybody with access to the connector gets. Without it, only people in an audience get something.
type ConnectorsFlowConfigSetBodyConfigEveryone struct {
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigSetBodyConfigEveryoneProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigAudiencesProviders represents the connectors flow config set body config audiences providers type.
type ConnectorsFlowConfigSetBodyConfigAudiencesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigAudiences represents the connectors flow config set body config audiences type.
type ConnectorsFlowConfigSetBodyConfigAudiences struct {
	// Key - Name that identifies the audience for good. A new key is a new audience without grants.
	Key string `json:"key"`
	// Name - Display name. Renaming an audience keeps its grants.
	Name string `json:"name"`
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigSetBodyConfigAudiencesProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersTools represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetBodyConfigProvidersTools struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersPrompts represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetBodyConfigProvidersPrompts struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersResources represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigSetBodyConfigProvidersResources struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersOnErrorProviderError - What agents see instead of the original error.
type ConnectorsFlowConfigSetBodyConfigProvidersOnErrorProviderError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigSetBodyConfigProvidersOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProvidersOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigSetBodyConfigProvidersOnError struct {
	// ProviderError - What agents see instead of the original error.
	ProviderError *ConnectorsFlowConfigSetBodyConfigProvidersOnErrorProviderError `json:"provider_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigSetBodyConfigProvidersOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigProviders represents the connectors flow config set body config providers type.
type ConnectorsFlowConfigSetBodyConfigProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Tools - Tools to offer. Defaults to all of them.
	Tools *ConnectorsFlowConfigSetBodyConfigProvidersTools `json:"tools,omitempty"`
	// Prompts - Prompts to offer. Defaults to all of them.
	Prompts *ConnectorsFlowConfigSetBodyConfigProvidersPrompts `json:"prompts,omitempty"`
	// Resources - Resources to offer. Defaults to all of them.
	Resources *ConnectorsFlowConfigSetBodyConfigProvidersResources `json:"resources,omitempty"`
	// Overrides - Changes to single tools, by tool key.
	Overrides *map[string]map[string]any `json:"overrides,omitempty"`
	// Middleware - Runs for every call to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigSetBodyConfigProvidersOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigVirtualToolsProviders represents the connectors flow config set body config virtual tools providers type.
type ConnectorsFlowConfigSetBodyConfigVirtualToolsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorCodeError - What agents see instead of the original error.
type ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorCodeError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigVirtualToolsOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigSetBodyConfigVirtualToolsOnError struct {
	// CodeError - What agents see instead of the original error.
	CodeError *ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorCodeError `json:"code_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigSetBodyConfigVirtualToolsOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigVirtualTools represents the connectors flow config set body config virtual tools type.
type ConnectorsFlowConfigSetBodyConfigVirtualTools struct {
	// Key - Name that identifies the entry and that `providers` refers to.
	Key string `json:"key"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Source - TypeScript that calls `declareTool` from `metorial/tools`.
	Source string `json:"source"`
	// TimeoutMs - Longest time the code runs, in milliseconds, from 100 to 30000.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// Providers - Providers whose tools the code can call. Defaults to none.
	Providers *[]ConnectorsFlowConfigSetBodyConfigVirtualToolsProviders `json:"providers,omitempty"`
	// Middleware - Runs for every call to these tools, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigSetBodyConfigVirtualToolsOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigGuidesProviders represents the connectors flow config set body config guides providers type.
type ConnectorsFlowConfigSetBodyConfigGuidesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigGuides represents the connectors flow config set body config guides type.
type ConnectorsFlowConfigSetBodyConfigGuides struct {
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
	Providers *[]ConnectorsFlowConfigSetBodyConfigGuidesProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigSkillsProviders represents the connectors flow config set body config skills providers type.
type ConnectorsFlowConfigSetBodyConfigSkillsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfigSkills represents the connectors flow config set body config skills type.
type ConnectorsFlowConfigSetBodyConfigSkills struct {
	// Key - Name that identifies the entry. Defaults to `skill`.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// SkillId - Skill to share.
	SkillId string `json:"skill_id"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigSetBodyConfigSkillsProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigSetBodyConfig - Middleware, audiences and providers of a connector.
type ConnectorsFlowConfigSetBodyConfig struct {
	// Agent - What agents are told, and how they see errors.
	Agent *ConnectorsFlowConfigSetBodyConfigAgent `json:"agent,omitempty"`
	// Middleware - Runs for every call, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Everyone - What everybody with access to the connector gets. Without it, only people in an audience get something.
	Everyone *ConnectorsFlowConfigSetBodyConfigEveryone `json:"everyone,omitempty"`
	// Audiences - Groups of people who get their own tools. The first one wins where two change the same tool differently.
	Audiences *[]ConnectorsFlowConfigSetBodyConfigAudiences `json:"audiences,omitempty"`
	// Providers - Settings that apply wherever a provider is used. Providers without an entry offer everything.
	Providers *[]ConnectorsFlowConfigSetBodyConfigProviders `json:"providers,omitempty"`
	// VirtualTools - Tools written in code.
	VirtualTools *[]ConnectorsFlowConfigSetBodyConfigVirtualTools `json:"virtual_tools,omitempty"`
	// Guides - Texts that agents read when they need them.
	Guides *[]ConnectorsFlowConfigSetBodyConfigGuides `json:"guides,omitempty"`
	// Skills - Skills shared with the people who use the connector.
	Skills *[]ConnectorsFlowConfigSetBodyConfigSkills `json:"skills,omitempty"`
}

// ConnectorsFlowConfigSetBody represents the connectors flow config set body type.
type ConnectorsFlowConfigSetBody struct {
	// Config - Middleware, audiences and providers of a connector.
	Config ConnectorsFlowConfigSetBodyConfig `json:"config"`
	// Publish - Set to `false` to only save the config as the draft. Defaults to `true`.
	Publish *bool `json:"publish,omitempty"`
	// DiscardDraft - Set to `true` to replace changes in the draft that aren’t published. Without it, they make the request fail with `connector_flow_draft_has_changes`.
	DiscardDraft *bool `json:"discard_draft,omitempty"`
	// Message - Message stored with the commit, such as what changed and why.
	Message *string `json:"message,omitempty"`
	// ConfirmBreaking - Set to `true` to publish changes that remove or rename tools or audiences. Without it, a breaking change fails with `breaking_changes_unconfirmed` and the diff.
	ConfirmBreaking *bool `json:"confirm_breaking,omitempty"`
	// AdoptAudiences - Keys of audiences that return with grants from an earlier version, at most 100. Listing one confirms those grants apply again. Without it, publishing fails with `audience_adoption_required`.
	AdoptAudiences *[]string `json:"adopt_audiences,omitempty"`
}

// MapConnectorsFlowConfigSetBodyFromJSON deserializes JSON data into a ConnectorsFlowConfigSetBody.
func MapConnectorsFlowConfigSetBodyFromJSON(data []byte) (*ConnectorsFlowConfigSetBody, error) {
	var v ConnectorsFlowConfigSetBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowConfigSetBodyToJSON serializes a ConnectorsFlowConfigSetBody to JSON.
func MapConnectorsFlowConfigSetBodyToJSON(v *ConnectorsFlowConfigSetBody) ([]byte, error) {
	return json.Marshal(v)
}
