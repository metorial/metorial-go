package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/sessions/messages"
)

// SessionsMessagesEndpoint provides access to a session message is one MCP message exchanged between a client and a provider. Messages are recorded automatically as the session runs.
type SessionsMessagesEndpoint struct {
	client *endpoint.Client
}

// NewSessionsMessagesEndpoint creates a new SessionsMessagesEndpoint.
func NewSessionsMessagesEndpoint(client *endpoint.Client) *SessionsMessagesEndpoint {
	return &SessionsMessagesEndpoint{client: client}
}

// SessionsMessagesEndpointListParams contains optional query parameters for List.
type SessionsMessagesEndpointListParams struct {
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
	// Type - Filter by message type(s)
	Type *any `json:"type,omitempty"`
	// Source - Filter by message source(s)
	Source *any `json:"source,omitempty"`
	// Hierarchy - Filter by message hierarchy
	Hierarchy *any `json:"hierarchy,omitempty"`
	// Status - Filter by message status(es)
	Status *any `json:"status,omitempty"`
	// Id - Filter by message ID(s)
	Id *any `json:"id,omitempty"`
	// SessionId - Filter by session ID(s)
	SessionId *any `json:"session_id,omitempty"`
	// SessionProviderId - Filter by session provider ID(s)
	SessionProviderId *any `json:"session_provider_id,omitempty"`
	// SessionConnectionId - Filter by session connection ID(s)
	SessionConnectionId *any `json:"session_connection_id,omitempty"`
	// ProviderRunId - Filter by provider run ID(s)
	ProviderRunId *any `json:"provider_run_id,omitempty"`
	// ErrorId - Filter by error ID(s)
	ErrorId *any `json:"error_id,omitempty"`
	// ParticipantId - Filter by participant ID(s)
	ParticipantId *any `json:"participant_id,omitempty"`
	// ParentMessageId - Filter by parent message ID(s)
	ParentMessageId *any `json:"parent_message_id,omitempty"`
	// IssueId - Only return the messages behind these provider issues, including child messages unless `hierarchy` is set.
	IssueId *any `json:"issue_id,omitempty"`
	// OnlyToolCalls - Only return tool calls, including calls made from code, calls a connector flow stopped, calls to Metorial’s own tools and calls still waiting for a response.
	OnlyToolCalls *string `json:"only_tool_calls,omitempty"`
	// AgentId - Filter by agent ID(s)
	AgentId *any `json:"agent_id,omitempty"`
	// ActorId - Filter by identity actor ID(s)
	ActorId *any `json:"actor_id,omitempty"`
	// ConsumerProfileId - Filter by the selected consumer profile ID or IDs.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConnectorId - Only return messages sent through one of these connectors.
	ConnectorId *any `json:"connector_id,omitempty"`
	// ProviderId - Filter by provider ID(s)
	ProviderId *any `json:"provider_id,omitempty"`
	// ProviderDeploymentId - Filter by provider deployment ID(s)
	ProviderDeploymentId *any `json:"provider_deployment_id,omitempty"`
	// ProviderConfigId - Filter by provider config ID(s)
	ProviderConfigId *any `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Filter by provider auth config ID(s)
	ProviderAuthConfigId *any `json:"provider_auth_config_id,omitempty"`
	// ToolId - Filter by tool ID(s) or key(s)
	ToolId *any `json:"tool_id,omitempty"`
	// ConsumerGroupId - Filter by the consumer group of the connected profile
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// Outcome - Filter by what happened to the message. `blocked` and `flagged` refer to calls that a connector flow stopped or reported findings on, and `failed` leaves out blocked calls.
	Outcome *any `json:"outcome,omitempty"`
	// Search - Search by message ID, tool call ID or tool key, or by the name of a related tool, agent, consumer, provider, deployment, config or auth config
	Search *string `json:"search,omitempty"`
	// CreatedAt - Only return results whose session message creation time is in this range. Set `gt`, `lt`, or both.
	CreatedAt *map[string]any `json:"created_at,omitempty"`
	// UpdatedAt - Only return results whose session message last update time is in this range. Set `gt`, `lt`, or both.
	UpdatedAt *map[string]any `json:"updated_at,omitempty"`
}

// List returns a paginated list of session messages.
func (e *SessionsMessagesEndpoint) List(instanceId string, params *SessionsMessagesEndpointListParams) (*messages.SessionsMessagesListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "session-messages"},
		Query: query,
	}
	var result messages.SessionsMessagesListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a session message.
func (e *SessionsMessagesEndpoint) Get(instanceId string, sessionMessageId string) (*messages.SessionsMessagesGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "session-messages", sessionMessageId},
	}
	var result messages.SessionsMessagesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
