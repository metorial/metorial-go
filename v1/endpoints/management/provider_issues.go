package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/providerissues"
)

// ProviderIssuesEndpoint provides access to a provider issue is a group of repeated provider errors, authentication failures, ProtoGuard warnings, failed health checks, or connector flow outcomes sharing one underlying problem.
type ProviderIssuesEndpoint struct {
	client *endpoint.Client
}

// NewProviderIssuesEndpoint creates a new ProviderIssuesEndpoint.
func NewProviderIssuesEndpoint(client *endpoint.Client) *ProviderIssuesEndpoint {
	return &ProviderIssuesEndpoint{client: client}
}

// ProviderIssuesEndpointListParams contains optional query parameters for List.
type ProviderIssuesEndpointListParams struct {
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
	// Status - Filter by issue status. Without it, open and resolved issues are returned.
	Status *any `json:"status,omitempty"`
	// Type - Filter by issue type(s)
	Type *any `json:"type,omitempty"`
	// Subtype - Only return issues with one of these subtypes. Issue types have their own subtypes, so this leaves out the other types.
	Subtype *any `json:"subtype,omitempty"`
	// ExcludeSubtype - Leave out issues with one of these subtypes. Issues of other types and subtypes are still returned.
	ExcludeSubtype *any `json:"exclude_subtype,omitempty"`
	// Severity - Filter by severity
	Severity *any `json:"severity,omitempty"`
	// Id - Filter by provider issue ID(s)
	Id *any `json:"id,omitempty"`
	// ProviderId - Filter by provider ID(s)
	ProviderId *any `json:"provider_id,omitempty"`
	// ConnectorId - Only return issues from the flow of one of these connectors. Only `connector_flow` issues have a connector.
	ConnectorId *any `json:"connector_id,omitempty"`
	// UsedConnectorId - Only return issues that calls made through one of these connectors ran into. Unlike `connector_id`, it includes issues of every type that has calls.
	UsedConnectorId *any `json:"used_connector_id,omitempty"`
	// AgentId - Only return issues that calls of one of these agents ran into
	AgentId *any `json:"agent_id,omitempty"`
	// ConsumerProfileId - Only return issues that calls made for one of these consumer profiles ran into
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerGroupId - Only return issues that calls made for a member of one of these consumer groups ran into
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// ToolId - Only return issues that calls of one of these tools ran into. Takes tool IDs and the names tools are called by.
	ToolId *any `json:"tool_id,omitempty"`
	// ProviderDeploymentId - Only return issues that occurred on one of these provider deployments
	ProviderDeploymentId *any `json:"provider_deployment_id,omitempty"`
	// ProviderConfigId - Only return issues that occurred with one of these provider configs
	ProviderConfigId *any `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Only return issues that occurred with one of these provider auth configs
	ProviderAuthConfigId *any `json:"provider_auth_config_id,omitempty"`
	// LastSeenAt - Only return results whose provider issue last occurrence time is in this range. Set `gt`, `lt`, or both.
	LastSeenAt *map[string]any `json:"last_seen_at,omitempty"`
	// CreatedAt - Only return results whose provider issue creation time is in this range. Set `gt`, `lt`, or both.
	CreatedAt *map[string]any `json:"created_at,omitempty"`
	// Search - Search by issue ID, code, subtype or message, or by the name of a related provider, agent, consumer or tool
	Search *string `json:"search,omitempty"`
}

// List returns a paginated list of provider issues. Only issue types the caller has read access to are included.
func (e *ProviderIssuesEndpoint) List(instanceId string, params *ProviderIssuesEndpointListParams) (*providerissues.ProviderIssuesListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "provider-issues"},
		Query: query,
	}
	var result providerissues.ProviderIssuesListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a specific provider issue.
func (e *ProviderIssuesEndpoint) Get(instanceId string, providerIssueId string) (*providerissues.ProviderIssuesGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "provider-issues", providerIssueId},
	}
	var result providerissues.ProviderIssuesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Resolve marks a provider issue as resolved. It opens again when the same problem occurs again.
func (e *ProviderIssuesEndpoint) Resolve(instanceId string, providerIssueId string) (*providerissues.ProviderIssuesResolveOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "provider-issues", providerIssueId, "resolve"},
	}
	var result providerissues.ProviderIssuesResolveOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Unresolve reopens a resolved provider issue.
func (e *ProviderIssuesEndpoint) Unresolve(instanceId string, providerIssueId string) (*providerissues.ProviderIssuesUnresolveOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "provider-issues", providerIssueId, "unresolve"},
	}
	var result providerissues.ProviderIssuesUnresolveOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
