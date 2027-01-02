package healthtimeline

import (
	"encoding/json"
	"time"
)

// ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheckError - Why the check failed. `null` when no error occurred.
type ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheckError struct {
	// Code - Machine-readable error code.
	Code string `json:"code"`
	// Message - Error message.
	Message string `json:"message"`
	// Hint - Suggested fix for the error. `null` when there is none.
	Hint *string `json:"hint,omitempty"`
}

// ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheck - Most recent check of the version, regardless of the period. `null` when it was never checked.
type ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheck struct {
	// Status - `degraded` when the provider responds but with problems. `unsupported` when the provider cannot be checked.
	Status string `json:"status"`
	// Message - Human-readable summary of the result.
	Message *string `json:"message,omitempty"`
	// Error - Why the check failed. `null` when no error occurred.
	Error *ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheckError `json:"error,omitempty"`
	// DurationMs - How long the check took, in milliseconds.
	DurationMs float64 `json:"duration_ms"`
	// CheckedAt - When the check ran.
	CheckedAt time.Time `json:"checked_at"`
}

// ProviderDeploymentsHealthTimelineGetOutputVersionsBuckets represents the provider deployments health timeline get output versions buckets type.
type ProviderDeploymentsHealthTimelineGetOutputVersionsBuckets struct {
	// BucketStart - When the period this bucket covers begins. Its length is `resolution_minutes`.
	BucketStart time.Time `json:"bucket_start"`
	// Status - Worst status of the checks in the bucket.
	Status string `json:"status"`
	// HealthyCount - Checks in the bucket that were `healthy`.
	HealthyCount float64 `json:"healthy_count"`
	// DegradedCount - Checks in the bucket that were `degraded`.
	DegradedCount float64 `json:"degraded_count"`
	// UnhealthyCount - Checks in the bucket that were `unhealthy`.
	UnhealthyCount float64 `json:"unhealthy_count"`
}

// ProviderDeploymentsHealthTimelineGetOutputVersions represents the provider deployments health timeline get output versions type.
type ProviderDeploymentsHealthTimelineGetOutputVersions struct {
	// ProviderVersionId - Provider version that was checked.
	ProviderVersionId string `json:"provider_version_id"`
	// Name - Display name.
	Name string `json:"name"`
	// IsCurrent - `true` for the version new sessions of the provider deployment use.
	IsCurrent bool `json:"is_current"`
	// Availability - Share of checks in the period that were not `unhealthy`, from 0 to 1. `null` when the version was not checked.
	Availability *float64 `json:"availability,omitempty"`
	// LatestCheck - Most recent check of the version, regardless of the period. `null` when it was never checked.
	LatestCheck *ProviderDeploymentsHealthTimelineGetOutputVersionsLatestCheck `json:"latest_check,omitempty"`
	// Buckets - Check results over time, oldest first. Buckets without checks are left out.
	Buckets []ProviderDeploymentsHealthTimelineGetOutputVersionsBuckets `json:"buckets"`
}

// ProviderDeploymentsHealthTimelineGetOutput represents the provider deployments health timeline get output type.
type ProviderDeploymentsHealthTimelineGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ProviderDeploymentId - Provider deployment the timeline belongs to.
	ProviderDeploymentId string `json:"provider_deployment_id"`
	// From - Start of the returned period. Never earlier than your instance's log retention allows.
	From time.Time `json:"from"`
	// To - End of the returned period.
	To time.Time `json:"to"`
	// ResolutionMinutes - Length of each bucket. 15 for periods up to 26 hours, 60 up to 8 days, 360 for longer periods.
	ResolutionMinutes float64 `json:"resolution_minutes"`
	// Versions - The current version and every version that served tool calls in the period, current version first.
	Versions []ProviderDeploymentsHealthTimelineGetOutputVersions `json:"versions"`
}

// MapProviderDeploymentsHealthTimelineGetOutputFromJSON deserializes JSON data into a ProviderDeploymentsHealthTimelineGetOutput.
func MapProviderDeploymentsHealthTimelineGetOutputFromJSON(data []byte) (*ProviderDeploymentsHealthTimelineGetOutput, error) {
	var v ProviderDeploymentsHealthTimelineGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsHealthTimelineGetOutputToJSON serializes a ProviderDeploymentsHealthTimelineGetOutput to JSON.
func MapProviderDeploymentsHealthTimelineGetOutputToJSON(v *ProviderDeploymentsHealthTimelineGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ProviderDeploymentsHealthTimelineGetQuery represents the provider deployments health timeline get query type.
type ProviderDeploymentsHealthTimelineGetQuery struct {
	// From - Start of the period. Defaults to 24 hours before `to`.
	From *time.Time `json:"from,omitempty"`
	// To - End of the period. Defaults to now.
	To *time.Time `json:"to,omitempty"`
}

// MapProviderDeploymentsHealthTimelineGetQueryFromJSON deserializes JSON data into a ProviderDeploymentsHealthTimelineGetQuery.
func MapProviderDeploymentsHealthTimelineGetQueryFromJSON(data []byte) (*ProviderDeploymentsHealthTimelineGetQuery, error) {
	var v ProviderDeploymentsHealthTimelineGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapProviderDeploymentsHealthTimelineGetQueryToJSON serializes a ProviderDeploymentsHealthTimelineGetQuery to JSON.
func MapProviderDeploymentsHealthTimelineGetQueryToJSON(v *ProviderDeploymentsHealthTimelineGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
