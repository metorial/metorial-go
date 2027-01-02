package providerissues

import (
	"encoding/json"
	"time"
)

// ProviderIssuesUnresolveOutputConnectorFlow - Where in a connector flow the issue comes from. `null` for issues of other types.
type ProviderIssuesUnresolveOutputConnectorFlow struct {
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

// ProviderIssuesUnresolveOutputDailyOccurrences represents the provider issues unresolve output daily occurrences type.
type ProviderIssuesUnresolveOutputDailyOccurrences struct {
	// StartsAt - Start of the day
	StartsAt time.Time `json:"starts_at"`
	// EndsAt - End of the day
	EndsAt time.Time `json:"ends_at"`
	// Count - Occurrences during the day
	Count float64 `json:"count"`
}

// ProviderIssuesUnresolveOutput represents the provider issues unresolve output type.
type ProviderIssuesUnresolveOutput struct {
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
	ConnectorFlow *ProviderIssuesUnresolveOutputConnectorFlow `json:"connector_flow,omitempty"`
	// OccurrenceCount - Total number of times the issue occurred
	OccurrenceCount float64 `json:"occurrence_count"`
	// DailyOccurrences - Occurrences per day over the last 30 days, for days with any occurrence
	DailyOccurrences []ProviderIssuesUnresolveOutputDailyOccurrences `json:"daily_occurrences"`
	// FirstSeenAt - When the issue first occurred
	FirstSeenAt time.Time `json:"first_seen_at"`
	// LastSeenAt - When the issue most recently occurred
	LastSeenAt time.Time `json:"last_seen_at"`
	// ResolvedAt - When the issue was resolved. `null` while it is open.
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapProviderIssuesUnresolveOutputFromJSON deserializes JSON data into a ProviderIssuesUnresolveOutput.
func MapProviderIssuesUnresolveOutputFromJSON(data []byte) (*ProviderIssuesUnresolveOutput, error) {
	var v ProviderIssuesUnresolveOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderIssuesUnresolveOutputToJSON serializes a ProviderIssuesUnresolveOutput to JSON.
func MapProviderIssuesUnresolveOutputToJSON(v *ProviderIssuesUnresolveOutput) ([]byte, error) {
	return json.Marshal(v)
}
