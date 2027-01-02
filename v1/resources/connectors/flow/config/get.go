package config

import (
	"encoding/json"
	"time"
)

// ConnectorsFlowConfigGetOutputConfigAgent - What agents are told, and how they see errors.
type ConnectorsFlowConfigGetOutputConfigAgent struct {
	// Instructions - Instructions sent to every agent that connects.
	Instructions *string `json:"instructions,omitempty"`
	// ErrorFormat - `tool_result` returns errors as the result of the call, `protocol` as an MCP protocol error. Defaults to `tool_result`.
	ErrorFormat *string `json:"error_format,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigEveryoneProviders represents the connectors flow config get output config everyone providers type.
type ConnectorsFlowConfigGetOutputConfigEveryoneProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigEveryone - What everybody with access to the connector gets. Without it, only people in an audience get something.
type ConnectorsFlowConfigGetOutputConfigEveryone struct {
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigGetOutputConfigEveryoneProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigAudiencesProviders represents the connectors flow config get output config audiences providers type.
type ConnectorsFlowConfigGetOutputConfigAudiencesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
	// Middleware - Runs for calls of these people to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigAudiences represents the connectors flow config get output config audiences type.
type ConnectorsFlowConfigGetOutputConfigAudiences struct {
	// Key - Name that identifies the audience for good. A new key is a new audience without grants.
	Key string `json:"key"`
	// Name - Display name. Renaming an audience keeps its grants.
	Name string `json:"name"`
	// Middleware - Runs for every call of these people, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Providers - Providers and virtual tools these people get. Defaults to all of the connector.
	Providers *[]ConnectorsFlowConfigGetOutputConfigAudiencesProviders `json:"providers,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersTools represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigGetOutputConfigProvidersTools struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersPrompts represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigGetOutputConfigProvidersPrompts struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersResources represents one of several possible types.
// This is a union type - only one set of fields will be populated.
type ConnectorsFlowConfigGetOutputConfigProvidersResources struct {
	// Type - `filter` offers what the rules pick.
	Type *string `json:"type,omitempty"`
	// Include - Offers what matches one of these rules.
	Include *[]any `json:"include,omitempty"`
	// Exclude - Leaves out what matches one of these rules.
	Exclude *[]any `json:"exclude,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersOnErrorProviderError - What agents see instead of the original error.
type ConnectorsFlowConfigGetOutputConfigProvidersOnErrorProviderError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigGetOutputConfigProvidersOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProvidersOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigGetOutputConfigProvidersOnError struct {
	// ProviderError - What agents see instead of the original error.
	ProviderError *ConnectorsFlowConfigGetOutputConfigProvidersOnErrorProviderError `json:"provider_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigGetOutputConfigProvidersOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigProviders represents the connectors flow config get output config providers type.
type ConnectorsFlowConfigGetOutputConfigProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Tools - Tools to offer. Defaults to all of them.
	Tools *ConnectorsFlowConfigGetOutputConfigProvidersTools `json:"tools,omitempty"`
	// Prompts - Prompts to offer. Defaults to all of them.
	Prompts *ConnectorsFlowConfigGetOutputConfigProvidersPrompts `json:"prompts,omitempty"`
	// Resources - Resources to offer. Defaults to all of them.
	Resources *ConnectorsFlowConfigGetOutputConfigProvidersResources `json:"resources,omitempty"`
	// Overrides - Changes to single tools, by tool key.
	Overrides *map[string]map[string]any `json:"overrides,omitempty"`
	// Middleware - Runs for every call to this provider, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigGetOutputConfigProvidersOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigVirtualToolsProviders represents the connectors flow config get output config virtual tools providers type.
type ConnectorsFlowConfigGetOutputConfigVirtualToolsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorCodeError - What agents see instead of the original error.
type ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorCodeError struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorTimeout - What agents see instead of the original error.
type ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorTimeout struct {
	// Message - Text for the agent. `{{error.message}}` is replaced with the original message.
	Message string `json:"message"`
	// Format - `inherit` uses the `error_format` of the agent settings. Defaults to `inherit`.
	Format *string `json:"format,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigVirtualToolsOnError - What agents see instead of an error, by error code.
type ConnectorsFlowConfigGetOutputConfigVirtualToolsOnError struct {
	// CodeError - What agents see instead of the original error.
	CodeError *ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorCodeError `json:"code_error,omitempty"`
	// Timeout - What agents see instead of the original error.
	Timeout *ConnectorsFlowConfigGetOutputConfigVirtualToolsOnErrorTimeout `json:"timeout,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigVirtualTools represents the connectors flow config get output config virtual tools type.
type ConnectorsFlowConfigGetOutputConfigVirtualTools struct {
	// Key - Name that identifies the entry and that `providers` refers to.
	Key string `json:"key"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// Source - TypeScript that calls `declareTool` from `metorial/tools`.
	Source string `json:"source"`
	// TimeoutMs - Longest time the code runs, in milliseconds, from 100 to 30000.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// Providers - Providers whose tools the code can call. Defaults to none.
	Providers *[]ConnectorsFlowConfigGetOutputConfigVirtualToolsProviders `json:"providers,omitempty"`
	// Middleware - Runs for every call to these tools, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// OnError - What agents see instead of an error, by error code.
	OnError *ConnectorsFlowConfigGetOutputConfigVirtualToolsOnError `json:"on_error,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigGuidesProviders represents the connectors flow config get output config guides providers type.
type ConnectorsFlowConfigGetOutputConfigGuidesProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigGuides represents the connectors flow config get output config guides type.
type ConnectorsFlowConfigGetOutputConfigGuides struct {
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
	Providers *[]ConnectorsFlowConfigGetOutputConfigGuidesProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigSkillsProviders represents the connectors flow config get output config skills providers type.
type ConnectorsFlowConfigGetOutputConfigSkillsProviders struct {
	// IntegrationProviderId - Integration provider this refers to.
	IntegrationProviderId *string `json:"integration_provider_id,omitempty"`
	// IntegrationId - Integration this refers to. Enough on its own if the integration has one provider.
	IntegrationId *string `json:"integration_id,omitempty"`
	// VirtualTools - Key of an entry in `virtual_tools`, instead of a provider.
	VirtualTools *string `json:"virtual_tools,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfigSkills represents the connectors flow config get output config skills type.
type ConnectorsFlowConfigGetOutputConfigSkills struct {
	// Key - Name that identifies the entry. Defaults to `skill`.
	Key *string `json:"key,omitempty"`
	// Label - Name of the block in the dashboard.
	Label *string `json:"label,omitempty"`
	// SkillId - Skill to share.
	SkillId string `json:"skill_id"`
	// Providers - Only for agents that have one of these. Defaults to every agent.
	Providers *[]ConnectorsFlowConfigGetOutputConfigSkillsProviders `json:"providers,omitempty"`
	// Agent - Also for every agent. Defaults to `true` without `providers`.
	Agent *bool `json:"agent,omitempty"`
}

// ConnectorsFlowConfigGetOutputConfig - Published flow, with every key and default filled in. `null` while `mode` is `basic`, or when `unsupported` lists reasons.
type ConnectorsFlowConfigGetOutputConfig struct {
	// Agent - What agents are told, and how they see errors.
	Agent *ConnectorsFlowConfigGetOutputConfigAgent `json:"agent,omitempty"`
	// Middleware - Runs for every call, in this order.
	Middleware *[]any `json:"middleware,omitempty"`
	// Everyone - What everybody with access to the connector gets. Without it, only people in an audience get something.
	Everyone *ConnectorsFlowConfigGetOutputConfigEveryone `json:"everyone,omitempty"`
	// Audiences - Groups of people who get their own tools. The first one wins where two change the same tool differently.
	Audiences *[]ConnectorsFlowConfigGetOutputConfigAudiences `json:"audiences,omitempty"`
	// Providers - Settings that apply wherever a provider is used. Providers without an entry offer everything.
	Providers *[]ConnectorsFlowConfigGetOutputConfigProviders `json:"providers,omitempty"`
	// VirtualTools - Tools written in code.
	VirtualTools *[]ConnectorsFlowConfigGetOutputConfigVirtualTools `json:"virtual_tools,omitempty"`
	// Guides - Texts that agents read when they need them.
	Guides *[]ConnectorsFlowConfigGetOutputConfigGuides `json:"guides,omitempty"`
	// Skills - Skills shared with the people who use the connector.
	Skills *[]ConnectorsFlowConfigGetOutputConfigSkills `json:"skills,omitempty"`
}

// ConnectorsFlowConfigGetOutputUnsupported represents the connectors flow config get output unsupported type.
type ConnectorsFlowConfigGetOutputUnsupported struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Code - Machine-readable reason.
	Code string `json:"code"`
	// Message - Human-readable explanation of the reason.
	Message string `json:"message"`
	// NodeIds - Blocks of the published flow that cause it.
	NodeIds []string `json:"node_ids"`
}

// ConnectorsFlowConfigGetOutputVersionProblems represents the connectors flow config get output version problems type.
type ConnectorsFlowConfigGetOutputVersionProblems struct {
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

// ConnectorsFlowConfigGetOutputVersion - Version published last. `null` when nothing was published since the flow became `basic`.
type ConnectorsFlowConfigGetOutputVersion struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Index - Version number, starting at 1 and increasing with every publish.
	Index float64 `json:"index"`
	// Status - `building` while its code is built. `ready` once it serves connections. `failed` when it could not be published; `config` then still shows the version before it.
	Status string `json:"status"`
	// Problems - Why publishing it failed. Empty unless `status` is `failed`.
	Problems []ConnectorsFlowConfigGetOutputVersionProblems `json:"problems"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ConnectorsFlowConfigGetOutput represents the connectors flow config get output type.
type ConnectorsFlowConfigGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector this flow belongs to.
	ConnectorId string `json:"connector_id"`
	// Mode - `basic` while consumers get every tool of every integration. `custom` once a published version serves connections.
	Mode string `json:"mode"`
	// Config - Published flow, with every key and default filled in. `null` while `mode` is `basic`, or when `unsupported` lists reasons.
	Config *ConnectorsFlowConfigGetOutputConfig `json:"config,omitempty"`
	// Unsupported - Why the published flow can’t be written as a config. Setting a config replaces such a flow.
	Unsupported []ConnectorsFlowConfigGetOutputUnsupported `json:"unsupported"`
	// AudienceIds - IDs of the published audiences, by their key. Also filled when `config` is `null`.
	AudienceIds map[string]string `json:"audience_ids"`
	// Version - Version published last. `null` when nothing was published since the flow became `basic`.
	Version *ConnectorsFlowConfigGetOutputVersion `json:"version,omitempty"`
	// HasUnpublishedChanges - True when the draft has changes that no version has. Setting a config then fails unless you pass `discard_draft`. Default blocks added for new integrations do not count.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
}

// MapConnectorsFlowConfigGetOutputFromJSON deserializes JSON data into a ConnectorsFlowConfigGetOutput.
func MapConnectorsFlowConfigGetOutputFromJSON(data []byte) (*ConnectorsFlowConfigGetOutput, error) {
	var v ConnectorsFlowConfigGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowConfigGetOutputToJSON serializes a ConnectorsFlowConfigGetOutput to JSON.
func MapConnectorsFlowConfigGetOutputToJSON(v *ConnectorsFlowConfigGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
