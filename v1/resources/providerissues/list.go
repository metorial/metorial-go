package providerissues

import (
	"encoding/json"
	"time"
)

// ProviderIssuesListOutputItemsConnectorFlow - Where in a connector flow the issue comes from. `null` for issues of other types.
type ProviderIssuesListOutputItemsConnectorFlow struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector the flow belongs to. `null` once the flow is deleted.
	ConnectorId *string `json:"connector_id,omitempty"`
	// ConnectorFlowId - Flow that handled the calls. `null` once the flow is deleted.
	ConnectorFlowId *string `json:"connector_flow_id,omitempty"`
	// NodeId - Block in the flow the issue is about. `null` when no single block decided.
	NodeId *string `json:"node_id,omitempty"`
	// BlockType - Kind of block. `null` when it isn’t known.
	BlockType *string `json:"block_type,omitempty"`
	// BlockLabel - Name the block has in the published flow. `null` when it has none or is no longer part of the flow.
	BlockLabel *string `json:"block_label,omitempty"`
}

// ProviderIssuesListOutputItemsDailyOccurrences represents the provider issues list output items daily occurrences type.
type ProviderIssuesListOutputItemsDailyOccurrences struct {
	// StartsAt - Start of the day
	StartsAt time.Time `json:"starts_at"`
	// EndsAt - End of the day
	EndsAt time.Time `json:"ends_at"`
	// Count - Occurrences during the day
	Count float64 `json:"count"`
}

// ProviderIssuesListOutputItems represents the provider issues list output items type.
type ProviderIssuesListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - Whether someone resolved the issue. A resolved issue opens again when it occurs again.
	Status string `json:"status"`
	// Type - Where the issue comes from: a failed provider or tool call, a provider authentication failure, a ProtoGuard detection on session traffic, a failed health check, or a connector flow that blocked or flagged calls or has a block that failed.
	Type string `json:"type"`
	// Subtype - The more specific kind within the type: the error type for provider and auth errors, the filter key for ProtoGuard warnings. For connector flows: `rate_limited`, `tool_filtered`, `access_denied`, `arguments_rejected` and `guard_blocked` for blocked calls, `guard_flagged` for findings on calls that were let through, `block_failed` and `block_timed_out` for blocks that broke and stopped the call, `block_bypassed` for blocks that broke while the call went on.
	Subtype string `json:"subtype"`
	// Severity - How severe the issue is
	Severity string `json:"severity"`
	// Code - Error code, or the ProtoGuard issue type for ProtoGuard warnings. For connector flows, the code the block stopped or failed with.
	Code string `json:"code"`
	// Message - Human-readable summary of the issue
	Message string `json:"message"`
	// ProviderId - The provider the issue occurred on, if known
	ProviderId *string `json:"provider_id,omitempty"`
	// ProtoguardFilterId - The ProtoGuard filter that raised the warning, for ProtoGuard warnings
	ProtoguardFilterId *string `json:"protoguard_filter_id,omitempty"`
	// ConnectorFlow - Where in a connector flow the issue comes from. `null` for issues of other types.
	ConnectorFlow *ProviderIssuesListOutputItemsConnectorFlow `json:"connector_flow,omitempty"`
	// OccurrenceCount - Total number of times the issue occurred
	OccurrenceCount float64 `json:"occurrence_count"`
	// DailyOccurrences - Occurrences per day over the last 30 days, for days with any occurrence
	DailyOccurrences []ProviderIssuesListOutputItemsDailyOccurrences `json:"daily_occurrences"`
	// FirstSeenAt - When the issue first occurred
	FirstSeenAt time.Time `json:"first_seen_at"`
	// LastSeenAt - When the issue most recently occurred
	LastSeenAt time.Time `json:"last_seen_at"`
	// ResolvedAt - When the issue was resolved. `null` while it is open.
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// ProviderIssuesListOutputPagination represents the provider issues list output pagination type.
type ProviderIssuesListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ProviderIssuesListOutput represents the provider issues list output type.
type ProviderIssuesListOutput struct {
	// Object - String representing the object’s type.
	Object     string                             `json:"object"`
	Items      []ProviderIssuesListOutputItems    `json:"items"`
	Pagination ProviderIssuesListOutputPagination `json:"pagination"`
}

// MapProviderIssuesListOutputFromJSON deserializes JSON data into a ProviderIssuesListOutput.
func MapProviderIssuesListOutputFromJSON(data []byte) (*ProviderIssuesListOutput, error) {
	var v ProviderIssuesListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderIssuesListOutputToJSON serializes a ProviderIssuesListOutput to JSON.
func MapProviderIssuesListOutputToJSON(v *ProviderIssuesListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderIssuesListQueryLastSeenAt - Only return results whose provider issue last occurrence time is in this range. Set `gt`, `lt`, or both.
type ProviderIssuesListQueryLastSeenAt struct {
	// Gt - Exclusive lower bound.
	Gt *time.Time `json:"gt,omitempty"`
	// Lt - Exclusive upper bound.
	Lt *time.Time `json:"lt,omitempty"`
}

// ProviderIssuesListQueryCreatedAt - Only return results whose provider issue creation time is in this range. Set `gt`, `lt`, or both.
type ProviderIssuesListQueryCreatedAt struct {
	// Gt - Exclusive lower bound.
	Gt *time.Time `json:"gt,omitempty"`
	// Lt - Exclusive upper bound.
	Lt *time.Time `json:"lt,omitempty"`
}

// ProviderIssuesListQuery represents the provider issues list query type.
type ProviderIssuesListQuery struct {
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
	LastSeenAt *ProviderIssuesListQueryLastSeenAt `json:"last_seen_at,omitempty"`
	// CreatedAt - Only return results whose provider issue creation time is in this range. Set `gt`, `lt`, or both.
	CreatedAt *ProviderIssuesListQueryCreatedAt `json:"created_at,omitempty"`
	// Search - Search by issue ID, code, subtype or message, or by the name of a related provider, agent, consumer or tool
	Search *string `json:"search,omitempty"`
}

// MapProviderIssuesListQueryFromJSON deserializes JSON data into a ProviderIssuesListQuery.
func MapProviderIssuesListQueryFromJSON(data []byte) (*ProviderIssuesListQuery, error) {
	var v ProviderIssuesListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderIssuesListQueryToJSON serializes a ProviderIssuesListQuery to JSON.
func MapProviderIssuesListQueryToJSON(v *ProviderIssuesListQuery) ([]byte, error) {
	return json.Marshal(v)
}
