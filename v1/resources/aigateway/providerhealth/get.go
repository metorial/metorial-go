package providerhealth

import (
	"encoding/json"
	"time"
)

// AiGatewayProviderHealthGetOutputTotalProviderErrorKinds - What went wrong in `provider_errors`.
type AiGatewayProviderHealthGetOutputTotalProviderErrorKinds struct {
	// TimedOut - Tries that ran into a timeout of the provider.
	TimedOut float64 `json:"timed_out"`
	// Overloaded - Tries the provider refused because it was overloaded.
	Overloaded float64 `json:"overloaded"`
	// Unreachable - Tries that could not reach the provider.
	Unreachable float64 `json:"unreachable"`
	// BrokeOff - Answers the provider ended before they were complete.
	BrokeOff float64 `json:"broke_off"`
	// Other - Provider errors of any other kind.
	Other float64 `json:"other"`
}

// AiGatewayProviderHealthGetOutputTotalAffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
type AiGatewayProviderHealthGetOutputTotalAffectedRequests struct {
	// Rescued - Requests that a later try still answered.
	Rescued float64 `json:"rescued"`
	// Failed - Requests that failed.
	Failed float64 `json:"failed"`
	// Stopped - Requests the client cancelled.
	Stopped float64 `json:"stopped"`
}

// AiGatewayProviderHealthGetOutputTotalTimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
type AiGatewayProviderHealthGetOutputTotalTimeToFirstTokenMs struct {
	// P50 - Median, in ms. `null` without streamed answers.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - 95th percentile, in ms. `null` without streamed answers.
	P95 *float64 `json:"p95,omitempty"`
}

// AiGatewayProviderHealthGetOutputTotal - All tries in the range.
type AiGatewayProviderHealthGetOutputTotal struct {
	// Attempts - Tries at a provider. A request that falls back to another provider makes several.
	Attempts float64 `json:"attempts"`
	// Succeeded - Tries the provider answered.
	Succeeded float64 `json:"succeeded"`
	// ProviderErrors - Tries that failed because of the provider.
	ProviderErrors float64 `json:"provider_errors"`
	// ProviderErrorRate - Share of tries that failed because of the provider, from 0 to 1. Counts `succeeded`, `unusable_answers` and `provider_errors` only. `null` when there were none of these.
	ProviderErrorRate *float64 `json:"provider_error_rate,omitempty"`
	// ProviderErrorKinds - What went wrong in `provider_errors`.
	ProviderErrorKinds AiGatewayProviderHealthGetOutputTotalProviderErrorKinds `json:"provider_error_kinds"`
	// RateLimited - Tries refused by a rate limit of your provider account.
	RateLimited float64 `json:"rate_limited"`
	// SetupErrors - Tries that failed because of your provider account: rejected credentials, billing, a spend limit or a model it cannot use.
	SetupErrors float64 `json:"setup_errors"`
	// UnusableAnswers - Answers with a broken tool call.
	UnusableAnswers float64 `json:"unusable_answers"`
	// RequestErrors - Tries the provider refused because of the request.
	RequestErrors float64 `json:"request_errors"`
	// GatewayErrors - Tries that failed inside the AI gateway.
	GatewayErrors float64 `json:"gateway_errors"`
	// UnclassifiedErrors - Failed tries with an error none of the other fields cover. Not part of `provider_error_rate`.
	UnclassifiedErrors float64 `json:"unclassified_errors"`
	// Cancelled - Tries the client cancelled.
	Cancelled float64 `json:"cancelled"`
	// StoppedWaiting - Streamed tries the client cancelled after 30 seconds or more without any text. Also counted in `cancelled`.
	StoppedWaiting float64 `json:"stopped_waiting"`
	// AffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
	AffectedRequests AiGatewayProviderHealthGetOutputTotalAffectedRequests `json:"affected_requests"`
	// TimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
	TimeToFirstTokenMs AiGatewayProviderHealthGetOutputTotalTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayProviderHealthGetOutputProviderConnectionsProviderErrorKinds - What went wrong in `provider_errors`.
type AiGatewayProviderHealthGetOutputProviderConnectionsProviderErrorKinds struct {
	// TimedOut - Tries that ran into a timeout of the provider.
	TimedOut float64 `json:"timed_out"`
	// Overloaded - Tries the provider refused because it was overloaded.
	Overloaded float64 `json:"overloaded"`
	// Unreachable - Tries that could not reach the provider.
	Unreachable float64 `json:"unreachable"`
	// BrokeOff - Answers the provider ended before they were complete.
	BrokeOff float64 `json:"broke_off"`
	// Other - Provider errors of any other kind.
	Other float64 `json:"other"`
}

// AiGatewayProviderHealthGetOutputProviderConnectionsAffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
type AiGatewayProviderHealthGetOutputProviderConnectionsAffectedRequests struct {
	// Rescued - Requests that a later try still answered.
	Rescued float64 `json:"rescued"`
	// Failed - Requests that failed.
	Failed float64 `json:"failed"`
	// Stopped - Requests the client cancelled.
	Stopped float64 `json:"stopped"`
}

// AiGatewayProviderHealthGetOutputProviderConnectionsTimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
type AiGatewayProviderHealthGetOutputProviderConnectionsTimeToFirstTokenMs struct {
	// P50 - Median, in ms. `null` without streamed answers.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - 95th percentile, in ms. `null` without streamed answers.
	P95 *float64 `json:"p95,omitempty"`
}

// AiGatewayProviderHealthGetOutputProviderConnections represents the ai gateway provider health get output provider connections type.
type AiGatewayProviderHealthGetOutputProviderConnections struct {
	// ProviderConnectionId - Provider connection the tries used. It can be deleted by now.
	ProviderConnectionId string `json:"provider_connection_id"`
	// Provider - Slug of the provider behind the connection.
	Provider string `json:"provider"`
	// Attempts - Tries at a provider. A request that falls back to another provider makes several.
	Attempts float64 `json:"attempts"`
	// Succeeded - Tries the provider answered.
	Succeeded float64 `json:"succeeded"`
	// ProviderErrors - Tries that failed because of the provider.
	ProviderErrors float64 `json:"provider_errors"`
	// ProviderErrorRate - Share of tries that failed because of the provider, from 0 to 1. Counts `succeeded`, `unusable_answers` and `provider_errors` only. `null` when there were none of these.
	ProviderErrorRate *float64 `json:"provider_error_rate,omitempty"`
	// ProviderErrorKinds - What went wrong in `provider_errors`.
	ProviderErrorKinds AiGatewayProviderHealthGetOutputProviderConnectionsProviderErrorKinds `json:"provider_error_kinds"`
	// RateLimited - Tries refused by a rate limit of your provider account.
	RateLimited float64 `json:"rate_limited"`
	// SetupErrors - Tries that failed because of your provider account: rejected credentials, billing, a spend limit or a model it cannot use.
	SetupErrors float64 `json:"setup_errors"`
	// UnusableAnswers - Answers with a broken tool call.
	UnusableAnswers float64 `json:"unusable_answers"`
	// RequestErrors - Tries the provider refused because of the request.
	RequestErrors float64 `json:"request_errors"`
	// GatewayErrors - Tries that failed inside the AI gateway.
	GatewayErrors float64 `json:"gateway_errors"`
	// UnclassifiedErrors - Failed tries with an error none of the other fields cover. Not part of `provider_error_rate`.
	UnclassifiedErrors float64 `json:"unclassified_errors"`
	// Cancelled - Tries the client cancelled.
	Cancelled float64 `json:"cancelled"`
	// StoppedWaiting - Streamed tries the client cancelled after 30 seconds or more without any text. Also counted in `cancelled`.
	StoppedWaiting float64 `json:"stopped_waiting"`
	// AffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
	AffectedRequests AiGatewayProviderHealthGetOutputProviderConnectionsAffectedRequests `json:"affected_requests"`
	// TimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
	TimeToFirstTokenMs AiGatewayProviderHealthGetOutputProviderConnectionsTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayProviderHealthGetOutputModelsModel - Model that was asked. `null` when it no longer exists.
type AiGatewayProviderHealthGetOutputModelsModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - Model slug, or the name the provider uses when the model is not in the catalog.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayProviderHealthGetOutputModelsProviderErrorKinds - What went wrong in `provider_errors`.
type AiGatewayProviderHealthGetOutputModelsProviderErrorKinds struct {
	// TimedOut - Tries that ran into a timeout of the provider.
	TimedOut float64 `json:"timed_out"`
	// Overloaded - Tries the provider refused because it was overloaded.
	Overloaded float64 `json:"overloaded"`
	// Unreachable - Tries that could not reach the provider.
	Unreachable float64 `json:"unreachable"`
	// BrokeOff - Answers the provider ended before they were complete.
	BrokeOff float64 `json:"broke_off"`
	// Other - Provider errors of any other kind.
	Other float64 `json:"other"`
}

// AiGatewayProviderHealthGetOutputModelsAffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
type AiGatewayProviderHealthGetOutputModelsAffectedRequests struct {
	// Rescued - Requests that a later try still answered.
	Rescued float64 `json:"rescued"`
	// Failed - Requests that failed.
	Failed float64 `json:"failed"`
	// Stopped - Requests the client cancelled.
	Stopped float64 `json:"stopped"`
}

// AiGatewayProviderHealthGetOutputModelsTimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
type AiGatewayProviderHealthGetOutputModelsTimeToFirstTokenMs struct {
	// P50 - Median, in ms. `null` without streamed answers.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - 95th percentile, in ms. `null` without streamed answers.
	P95 *float64 `json:"p95,omitempty"`
}

// AiGatewayProviderHealthGetOutputModels represents the ai gateway provider health get output models type.
type AiGatewayProviderHealthGetOutputModels struct {
	// ProviderConnectionId - Provider connection the tries used.
	ProviderConnectionId string `json:"provider_connection_id"`
	// Model - Model that was asked. `null` when it no longer exists.
	Model *AiGatewayProviderHealthGetOutputModelsModel `json:"model,omitempty"`
	// Attempts - Tries at a provider. A request that falls back to another provider makes several.
	Attempts float64 `json:"attempts"`
	// Succeeded - Tries the provider answered.
	Succeeded float64 `json:"succeeded"`
	// ProviderErrors - Tries that failed because of the provider.
	ProviderErrors float64 `json:"provider_errors"`
	// ProviderErrorRate - Share of tries that failed because of the provider, from 0 to 1. Counts `succeeded`, `unusable_answers` and `provider_errors` only. `null` when there were none of these.
	ProviderErrorRate *float64 `json:"provider_error_rate,omitempty"`
	// ProviderErrorKinds - What went wrong in `provider_errors`.
	ProviderErrorKinds AiGatewayProviderHealthGetOutputModelsProviderErrorKinds `json:"provider_error_kinds"`
	// RateLimited - Tries refused by a rate limit of your provider account.
	RateLimited float64 `json:"rate_limited"`
	// SetupErrors - Tries that failed because of your provider account: rejected credentials, billing, a spend limit or a model it cannot use.
	SetupErrors float64 `json:"setup_errors"`
	// UnusableAnswers - Answers with a broken tool call.
	UnusableAnswers float64 `json:"unusable_answers"`
	// RequestErrors - Tries the provider refused because of the request.
	RequestErrors float64 `json:"request_errors"`
	// GatewayErrors - Tries that failed inside the AI gateway.
	GatewayErrors float64 `json:"gateway_errors"`
	// UnclassifiedErrors - Failed tries with an error none of the other fields cover. Not part of `provider_error_rate`.
	UnclassifiedErrors float64 `json:"unclassified_errors"`
	// Cancelled - Tries the client cancelled.
	Cancelled float64 `json:"cancelled"`
	// StoppedWaiting - Streamed tries the client cancelled after 30 seconds or more without any text. Also counted in `cancelled`.
	StoppedWaiting float64 `json:"stopped_waiting"`
	// AffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
	AffectedRequests AiGatewayProviderHealthGetOutputModelsAffectedRequests `json:"affected_requests"`
	// TimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
	TimeToFirstTokenMs AiGatewayProviderHealthGetOutputModelsTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayProviderHealthGetOutputBucketsProviderErrorKinds - What went wrong in `provider_errors`.
type AiGatewayProviderHealthGetOutputBucketsProviderErrorKinds struct {
	// TimedOut - Tries that ran into a timeout of the provider.
	TimedOut float64 `json:"timed_out"`
	// Overloaded - Tries the provider refused because it was overloaded.
	Overloaded float64 `json:"overloaded"`
	// Unreachable - Tries that could not reach the provider.
	Unreachable float64 `json:"unreachable"`
	// BrokeOff - Answers the provider ended before they were complete.
	BrokeOff float64 `json:"broke_off"`
	// Other - Provider errors of any other kind.
	Other float64 `json:"other"`
}

// AiGatewayProviderHealthGetOutputBucketsAffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
type AiGatewayProviderHealthGetOutputBucketsAffectedRequests struct {
	// Rescued - Requests that a later try still answered.
	Rescued float64 `json:"rescued"`
	// Failed - Requests that failed.
	Failed float64 `json:"failed"`
	// Stopped - Requests the client cancelled.
	Stopped float64 `json:"stopped"`
}

// AiGatewayProviderHealthGetOutputBucketsTimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
type AiGatewayProviderHealthGetOutputBucketsTimeToFirstTokenMs struct {
	// P50 - Median, in ms. `null` without streamed answers.
	P50 *float64 `json:"p50,omitempty"`
	// P95 - 95th percentile, in ms. `null` without streamed answers.
	P95 *float64 `json:"p95,omitempty"`
}

// AiGatewayProviderHealthGetOutputBuckets represents the ai gateway provider health get output buckets type.
type AiGatewayProviderHealthGetOutputBuckets struct {
	// Start - Start of the UTC interval. The first interval can start before `from`.
	Start time.Time `json:"start"`
	// Attempts - Tries at a provider. A request that falls back to another provider makes several.
	Attempts float64 `json:"attempts"`
	// Succeeded - Tries the provider answered.
	Succeeded float64 `json:"succeeded"`
	// ProviderErrors - Tries that failed because of the provider.
	ProviderErrors float64 `json:"provider_errors"`
	// ProviderErrorRate - Share of tries that failed because of the provider, from 0 to 1. Counts `succeeded`, `unusable_answers` and `provider_errors` only. `null` when there were none of these.
	ProviderErrorRate *float64 `json:"provider_error_rate,omitempty"`
	// ProviderErrorKinds - What went wrong in `provider_errors`.
	ProviderErrorKinds AiGatewayProviderHealthGetOutputBucketsProviderErrorKinds `json:"provider_error_kinds"`
	// RateLimited - Tries refused by a rate limit of your provider account.
	RateLimited float64 `json:"rate_limited"`
	// SetupErrors - Tries that failed because of your provider account: rejected credentials, billing, a spend limit or a model it cannot use.
	SetupErrors float64 `json:"setup_errors"`
	// UnusableAnswers - Answers with a broken tool call.
	UnusableAnswers float64 `json:"unusable_answers"`
	// RequestErrors - Tries the provider refused because of the request.
	RequestErrors float64 `json:"request_errors"`
	// GatewayErrors - Tries that failed inside the AI gateway.
	GatewayErrors float64 `json:"gateway_errors"`
	// UnclassifiedErrors - Failed tries with an error none of the other fields cover. Not part of `provider_error_rate`.
	UnclassifiedErrors float64 `json:"unclassified_errors"`
	// Cancelled - Tries the client cancelled.
	Cancelled float64 `json:"cancelled"`
	// StoppedWaiting - Streamed tries the client cancelled after 30 seconds or more without any text. Also counted in `cancelled`.
	StoppedWaiting float64 `json:"stopped_waiting"`
	// AffectedRequests - How the requests ended in which the provider failed at least once. A request counts once for every provider connection that failed.
	AffectedRequests AiGatewayProviderHealthGetOutputBucketsAffectedRequests `json:"affected_requests"`
	// TimeToFirstTokenMs - How long the provider took to start a streamed answer. Estimated, and can be off by up to 10%.
	TimeToFirstTokenMs AiGatewayProviderHealthGetOutputBucketsTimeToFirstTokenMs `json:"time_to_first_token_ms"`
}

// AiGatewayProviderHealthGetOutput represents the ai gateway provider health get output type.
type AiGatewayProviderHealthGetOutput struct {
	// Object - String representing the object's type.
	Object string `json:"object"`
	// From - Inclusive start of the range. Counts attempts for requests received in the range.
	From time.Time `json:"from"`
	// To - End of the range, exclusive.
	To time.Time `json:"to"`
	// Interval - Width of every bucket.
	Interval string `json:"interval"`
	// Total - All tries in the range.
	Total AiGatewayProviderHealthGetOutputTotal `json:"total"`
	// ProviderConnections - Tries per provider connection, most first. Connections without tries are left out.
	ProviderConnections []AiGatewayProviderHealthGetOutputProviderConnections `json:"provider_connections"`
	// Models - Tries per provider connection and model, most first.
	Models []AiGatewayProviderHealthGetOutputModels `json:"models"`
	// Buckets - Tries over time, oldest first. Includes buckets without tries.
	Buckets []AiGatewayProviderHealthGetOutputBuckets `json:"buckets"`
	// UpdatedAt - When the newest hour was last updated. New requests show up after about 15 minutes. `null` before the first update.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewayProviderHealthGetOutputFromJSON deserializes JSON data into a AiGatewayProviderHealthGetOutput.
func MapAiGatewayProviderHealthGetOutputFromJSON(data []byte) (*AiGatewayProviderHealthGetOutput, error) {
	var v AiGatewayProviderHealthGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderHealthGetOutputToJSON serializes a AiGatewayProviderHealthGetOutput to JSON.
func MapAiGatewayProviderHealthGetOutputToJSON(v *AiGatewayProviderHealthGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayProviderHealthGetQuery represents the ai gateway provider health get query type.
type AiGatewayProviderHealthGetQuery struct {
	// From - Inclusive start of the range. Use the start of a UTC hour.
	From time.Time `json:"from"`
	// To - Exclusive end of the range. Use the start of a UTC hour. The range can span at most 90 days. Counts are kept for 400 days.
	To time.Time `json:"to"`
	// Interval - Width of every bucket. Omit to pick the smallest one that gives at most 200 buckets. A range can span at most 1500 buckets.
	Interval *string `json:"interval,omitempty"`
	// ProviderConnectionId - Only tries that used these provider connections. Repeat the parameter to pass up to 50.
	ProviderConnectionId *any `json:"provider_connection_id,omitempty"`
}

// MapAiGatewayProviderHealthGetQueryFromJSON deserializes JSON data into a AiGatewayProviderHealthGetQuery.
func MapAiGatewayProviderHealthGetQueryFromJSON(data []byte) (*AiGatewayProviderHealthGetQuery, error) {
	var v AiGatewayProviderHealthGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderHealthGetQueryToJSON serializes a AiGatewayProviderHealthGetQuery to JSON.
func MapAiGatewayProviderHealthGetQueryToJSON(v *AiGatewayProviderHealthGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
