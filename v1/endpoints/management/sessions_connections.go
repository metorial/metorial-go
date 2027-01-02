package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/sessions/connections"
)

// SessionsConnectionsEndpoint provides access to a session connection is one MCP connection in a session. Connections report their state, transport, and capabilities.
type SessionsConnectionsEndpoint struct {
	client *endpoint.Client
}

// NewSessionsConnectionsEndpoint creates a new SessionsConnectionsEndpoint.
func NewSessionsConnectionsEndpoint(client *endpoint.Client) *SessionsConnectionsEndpoint {
	return &SessionsConnectionsEndpoint{client: client}
}

// SessionsConnectionsEndpointListParams contains optional query parameters for List.
type SessionsConnectionsEndpointListParams struct {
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
	// Status - Filter by connection status
	Status *any `json:"status,omitempty"`
	// ConnectionState - Filter by connection state
	ConnectionState *any `json:"connection_state,omitempty"`
	// Id - Filter by session connection ID(s)
	Id *any `json:"id,omitempty"`
	// AgentId - Filter by connected agent ID(s)
	AgentId *any `json:"agent_id,omitempty"`
	// ActorId - Filter by connected identity actor ID(s)
	ActorId *any `json:"actor_id,omitempty"`
	// ConsumerProfileId - Filter by the selected consumer profile ID or IDs.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerId - Filter by connected consumer ID(s)
	ConsumerId *any `json:"consumer_id,omitempty"`
	// IdentityId - Filter by connected identity ID(s)
	IdentityId *any `json:"identity_id,omitempty"`
	// AgentInstanceId - Filter by connected agent instance ID(s)
	AgentInstanceId *any `json:"agent_instance_id,omitempty"`
	// SessionId - Filter by session ID(s)
	SessionId *any `json:"session_id,omitempty"`
	// SessionProviderId - Filter by session provider ID(s)
	SessionProviderId *any `json:"session_provider_id,omitempty"`
	// ParticipantId - Filter by participant ID(s)
	ParticipantId *any `json:"participant_id,omitempty"`
	// ConnectorId - Only return connections that used a provider through one of these connectors. With `provider_id`, it must be one of those providers.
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
	// Outcome - Only return connections where at least one of these applies. `blocked` and `flagged` refer to calls that a connector flow stopped or reported findings on.
	Outcome *any `json:"outcome,omitempty"`
	// ToolMode - Filter by how the client used tools
	ToolMode *any `json:"tool_mode,omitempty"`
	// Search - Search by connection or session ID, or by the name of a related agent, consumer, provider, deployment, config or auth config
	Search *string `json:"search,omitempty"`
	// CreatedAt - Only return results whose session connection creation time is in this range. Set `gt`, `lt`, or both.
	CreatedAt *map[string]any `json:"created_at,omitempty"`
	// UpdatedAt - Only return results whose session connection last update time is in this range. Set `gt`, `lt`, or both.
	UpdatedAt *map[string]any `json:"updated_at,omitempty"`
}

// List returns a paginated list of session connections.
func (e *SessionsConnectionsEndpoint) List(instanceId string, params *SessionsConnectionsEndpointListParams) (*connections.SessionsConnectionsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "session-connections"},
		Query: query,
	}
	var result connections.SessionsConnectionsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a session connection.
func (e *SessionsConnectionsEndpoint) Get(instanceId string, sessionConnectionId string) (*connections.SessionsConnectionsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "session-connections", sessionConnectionId},
	}
	var result connections.SessionsConnectionsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
