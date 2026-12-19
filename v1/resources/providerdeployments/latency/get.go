package latency

import (
	"encoding/json"
	"time"
)

// ProviderDeploymentsLatencyGetOutputSummary - Totals for the whole period. Latency is measured from the tool call request to its result.
type ProviderDeploymentsLatencyGetOutputSummary struct {
	// CallCount - Tool calls that finished in this period, including failed ones.
	CallCount float64 `json:"call_count"`
	// ErrorCount - Tool calls that failed, including timeouts.
	ErrorCount float64 `json:"error_count"`
	// TimeoutCount - Tool calls that timed out.
	TimeoutCount float64 `json:"timeout_count"`
	// ErrorRate - Share of tool calls that failed, from 0 to 1. `null` when there were no calls.
	ErrorRate *float64 `json:"error_rate,omitempty"`
	// AverageMs - Average latency of calls that did not time out, in milliseconds. `null` when there were none.
	AverageMs *float64 `json:"average_ms,omitempty"`
	// P50Ms - Median latency of calls that did not time out, in milliseconds. `null` when there were none.
	P50Ms *float64 `json:"p50_ms,omitempty"`
	// P95Ms - 95th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P95Ms *float64 `json:"p95_ms,omitempty"`
	// P99Ms - 99th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P99Ms *float64 `json:"p99_ms,omitempty"`
}

// ProviderDeploymentsLatencyGetOutputBuckets represents the provider deployments latency get output buckets type.
type ProviderDeploymentsLatencyGetOutputBuckets struct {
	// BucketStart - When the period this bucket covers begins. Its length is `resolution_minutes`.
	BucketStart time.Time `json:"bucket_start"`
	// CallCount - Tool calls that finished in this period, including failed ones.
	CallCount float64 `json:"call_count"`
	// ErrorCount - Tool calls that failed, including timeouts.
	ErrorCount float64 `json:"error_count"`
	// TimeoutCount - Tool calls that timed out.
	TimeoutCount float64 `json:"timeout_count"`
	// ErrorRate - Share of tool calls that failed, from 0 to 1. `null` when there were no calls.
	ErrorRate *float64 `json:"error_rate,omitempty"`
	// AverageMs - Average latency of calls that did not time out, in milliseconds. `null` when there were none.
	AverageMs *float64 `json:"average_ms,omitempty"`
	// P50Ms - Median latency of calls that did not time out, in milliseconds. `null` when there were none.
	P50Ms *float64 `json:"p50_ms,omitempty"`
	// P95Ms - 95th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P95Ms *float64 `json:"p95_ms,omitempty"`
	// P99Ms - 99th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P99Ms *float64 `json:"p99_ms,omitempty"`
}

// ProviderDeploymentsLatencyGetOutputTools represents the provider deployments latency get output tools type.
type ProviderDeploymentsLatencyGetOutputTools struct {
	// ToolKey - Tool that was called.
	ToolKey string `json:"tool_key"`
	// CallCount - Tool calls that finished in this period, including failed ones.
	CallCount float64 `json:"call_count"`
	// ErrorCount - Tool calls that failed, including timeouts.
	ErrorCount float64 `json:"error_count"`
	// TimeoutCount - Tool calls that timed out.
	TimeoutCount float64 `json:"timeout_count"`
	// ErrorRate - Share of tool calls that failed, from 0 to 1. `null` when there were no calls.
	ErrorRate *float64 `json:"error_rate,omitempty"`
	// AverageMs - Average latency of calls that did not time out, in milliseconds. `null` when there were none.
	AverageMs *float64 `json:"average_ms,omitempty"`
	// P50Ms - Median latency of calls that did not time out, in milliseconds. `null` when there were none.
	P50Ms *float64 `json:"p50_ms,omitempty"`
	// P95Ms - 95th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P95Ms *float64 `json:"p95_ms,omitempty"`
	// P99Ms - 99th percentile latency of calls that did not time out, in milliseconds. `null` when there were none.
	P99Ms *float64 `json:"p99_ms,omitempty"`
}

// ProviderDeploymentsLatencyGetOutput represents the provider deployments latency get output type.
type ProviderDeploymentsLatencyGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ProviderDeploymentId - Provider deployment the tool calls went through.
	ProviderDeploymentId string `json:"provider_deployment_id"`
	// ProviderVersionId - Provider version the results are limited to. `null` when they cover all versions.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
	// From - Start of the returned period. Never earlier than your instance's log retention allows.
	From time.Time `json:"from"`
	// To - End of the returned period.
	To time.Time `json:"to"`
	// ResolutionMinutes - Length of each bucket. 15 for periods up to 26 hours, 60 up to 8 days, 360 for longer periods.
	ResolutionMinutes float64 `json:"resolution_minutes"`
	// Summary - Totals for the whole period. Latency is measured from the tool call request to its result.
	Summary ProviderDeploymentsLatencyGetOutputSummary `json:"summary"`
	// Buckets - Tool call statistics over time, oldest first. Buckets without tool calls are left out.
	Buckets []ProviderDeploymentsLatencyGetOutputBuckets `json:"buckets"`
	// Tools - Statistics per tool for the whole period, most called first, at most 100. Calls from sessions that do not keep tool names are left out.
	Tools []ProviderDeploymentsLatencyGetOutputTools `json:"tools"`
}

// MapProviderDeploymentsLatencyGetOutputFromJSON deserializes JSON data into a ProviderDeploymentsLatencyGetOutput.
func MapProviderDeploymentsLatencyGetOutputFromJSON(data []byte) (*ProviderDeploymentsLatencyGetOutput, error) {
	var v ProviderDeploymentsLatencyGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsLatencyGetOutputToJSON serializes a ProviderDeploymentsLatencyGetOutput to JSON.
func MapProviderDeploymentsLatencyGetOutputToJSON(v *ProviderDeploymentsLatencyGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderDeploymentsLatencyGetQuery represents the provider deployments latency get query type.
type ProviderDeploymentsLatencyGetQuery struct {
	// From - Start of the period. Defaults to 24 hours before `to`.
	From *time.Time `json:"from,omitempty"`
	// To - End of the period. Defaults to now.
	To *time.Time `json:"to,omitempty"`
	// ProviderVersionId - Only count tool calls served by this provider version.
	ProviderVersionId *string `json:"provider_version_id,omitempty"`
}

// MapProviderDeploymentsLatencyGetQueryFromJSON deserializes JSON data into a ProviderDeploymentsLatencyGetQuery.
func MapProviderDeploymentsLatencyGetQueryFromJSON(data []byte) (*ProviderDeploymentsLatencyGetQuery, error) {
	var v ProviderDeploymentsLatencyGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsLatencyGetQueryToJSON serializes a ProviderDeploymentsLatencyGetQuery to JSON.
func MapProviderDeploymentsLatencyGetQueryToJSON(v *ProviderDeploymentsLatencyGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
