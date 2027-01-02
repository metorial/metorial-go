package inferencelogs

import (
	"encoding/json"
	"time"
)

// AiGatewayInferenceLogsGetOutputToken - AI gateway token the request was made with. `null` once the token no longer exists, for example a playground token after it expired.
type AiGatewayInferenceLogsGetOutputToken struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Prefix - The first characters of the secret, to recognize the token by.
	Prefix string `json:"prefix"`
}

// AiGatewayInferenceLogsGetOutputConsumer - The consumer of the token at the time of the request. Null if the token had no consumer or the consumer no longer exists.
type AiGatewayInferenceLogsGetOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayInferenceLogsGetOutputModel - The model that was used. Null if no model was resolved.
type AiGatewayInferenceLogsGetOutputModel struct {
	// Id - The model's unique identifier
	Id *string `json:"id,omitempty"`
	// Slug - The model's slug
	Slug string `json:"slug"`
	// LabSlug - The lab that makes the model
	LabSlug string `json:"lab_slug"`
}

// AiGatewayInferenceLogsGetOutputVirtualModelTrace represents the ai gateway inference logs get output virtual model trace type.
type AiGatewayInferenceLogsGetOutputVirtualModelTrace struct {
	// RuleId - The rule that was evaluated
	RuleId string `json:"rule_id"`
	// Outcome - What evaluating the rule resulted in
	Outcome string `json:"outcome"`
	// Error - Why evaluating the rule failed
	Error *string `json:"error,omitempty"`
}

// AiGatewayInferenceLogsGetOutputVirtualModelSkippedTargets represents the ai gateway inference logs get output virtual model skipped targets type.
type AiGatewayInferenceLogsGetOutputVirtualModelSkippedTargets struct {
	// Model - The model that was skipped
	Model string `json:"model"`
	// Reason - Why it was skipped
	Reason string `json:"reason"`
}

// AiGatewayInferenceLogsGetOutputVirtualModelDecisionConnection - The provider connection the decision ran over. Null when it ran on the Metorial provider or failed before a connection was chosen.
type AiGatewayInferenceLogsGetOutputVirtualModelDecisionConnection struct {
	// Id - The ID of the provider connection the decision ran over
	Id string `json:"id"`
	// Scope - pinned if the virtual model names the connection, instance_default if it is the instance's default connection for the decision model's provider
	Scope string `json:"scope"`
}

// AiGatewayInferenceLogsGetOutputVirtualModelDecisionError - Why the decision failed
type AiGatewayInferenceLogsGetOutputVirtualModelDecisionError struct {
	// Code - A machine-readable error code
	Code string `json:"code"`
	// Message - A human-readable description
	Message string `json:"message"`
}

// AiGatewayInferenceLogsGetOutputVirtualModelDecision - The model-made routing decision, when a rule asked for one
type AiGatewayInferenceLogsGetOutputVirtualModelDecision struct {
	// Model - The model that made the decision
	Model string `json:"model"`
	// Source - customer if the decision ran over your provider connection, platform for the Metorial provider
	Source *string `json:"source,omitempty"`
	// Connection - The provider connection the decision ran over. Null when it ran on the Metorial provider or failed before a connection was chosen.
	Connection *AiGatewayInferenceLogsGetOutputVirtualModelDecisionConnection `json:"connection,omitempty"`
	// Cached - Whether a cached decision was reused
	Cached bool `json:"cached"`
	// Forced - Signals whose values were forced when testing the virtual model instead of coming from the decision model
	Forced []string `json:"forced"`
	// LatencyMs - How long the decision took, in ms
	LatencyMs float64 `json:"latency_ms"`
	// InputTokens - Input tokens the decision used
	InputTokens float64 `json:"input_tokens"`
	// CostUsd - USD for this virtual model decision. Self-hosted calls use your per-call estimate, even on failure. Reused answers and free or unpriced calls contribute zero.
	CostUsd float64 `json:"cost_usd"`
	// Signals - The signals the decision produced
	Signals *map[string]any `json:"signals,omitempty"`
	// Error - Why the decision failed
	Error *AiGatewayInferenceLogsGetOutputVirtualModelDecisionError `json:"error,omitempty"`
}

// AiGatewayInferenceLogsGetOutputVirtualModel - How the virtual model routed the request. Null for direct requests.
type AiGatewayInferenceLogsGetOutputVirtualModel struct {
	// Id - The virtual model's unique identifier
	Id string `json:"id"`
	// Slug - The virtual model's slug
	Slug string `json:"slug"`
	// VersionId - The virtual model version that was used
	VersionId string `json:"version_id"`
	// VersionNumber - The number of that version
	VersionNumber float64 `json:"version_number"`
	// RuleId - The rule that matched. Null when no rule matched.
	RuleId *string `json:"rule_id,omitempty"`
	// ComparisonId - Approved comparison used to select the final target. `null` if no score was used.
	ComparisonId *string `json:"comparison_id,omitempty"`
	// EvaluationScore - Average score from 0 to 100 on the comparison cases. `null` if selection did not use quality.
	EvaluationScore *float64 `json:"evaluation_score,omitempty"`
	// EstimatedCostUsd - Pre-call estimate for the final target in USD. `null` if selection did not use an estimate.
	EstimatedCostUsd *float64 `json:"estimated_cost_usd,omitempty"`
	// Reason - Why the targets were chosen: a rule matched, the version's defaults applied, or an earlier choice was reused
	Reason string `json:"reason"`
	// Trace - Every rule that was evaluated, in order
	Trace []AiGatewayInferenceLogsGetOutputVirtualModelTrace `json:"trace"`
	// Targets - The models the request could be routed to
	Targets []string `json:"targets"`
	// SkippedTargets - Targets that could not be used
	SkippedTargets []AiGatewayInferenceLogsGetOutputVirtualModelSkippedTargets `json:"skipped_targets"`
	// Decision - The model-made routing decision, when a rule asked for one
	Decision *AiGatewayInferenceLogsGetOutputVirtualModelDecision `json:"decision,omitempty"`
}

// AiGatewayInferenceLogsGetOutputFeedback - Flag that the person who made the request put on its answer. `null` when the answer is not flagged.
type AiGatewayInferenceLogsGetOutputFeedback struct {
	// Reason - What the person said was wrong with the answer.
	Reason string `json:"reason"`
	// Note - What the person added in their own words. Only returned together with `content`, and deleted with it. `null` without a note.
	Note *string `json:"note,omitempty"`
	// CreatedAt - Time the answer was first flagged.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Time of the last change.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayInferenceLogsGetOutputCostGroup - Consumer group the cost was assigned to when the request was made. `null` when the consumer was in none of the groups listed for cost reports.
type AiGatewayInferenceLogsGetOutputCostGroup struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name when the request was made.
	Name string `json:"name"`
	// CostCenter - Cost center of the group when the request was made. `null` when it had none.
	CostCenter *string `json:"cost_center,omitempty"`
}

// AiGatewayInferenceLogsGetOutputRoute - Where the request was served. Null if it never reached a provider.
type AiGatewayInferenceLogsGetOutputRoute struct {
	// Provider - The provider that served the request, by slug. metorial for the Metorial provider.
	Provider string `json:"provider"`
	// ConnectionOwner - customer for one of your provider connections, platform for Metorial's own provider accounts
	ConnectionOwner string `json:"connection_owner"`
	// ConnectionId - Your provider connection. Null for the Metorial provider.
	ConnectionId *string `json:"connection_id,omitempty"`
	// VendorModelId - The provider's own model id. Null for the Metorial provider.
	VendorModelId *string `json:"vendor_model_id,omitempty"`
}

// AiGatewayInferenceLogsGetOutputAttemptsError - Why the request did not succeed
type AiGatewayInferenceLogsGetOutputAttemptsError struct {
	// Code - A machine-readable error code
	Code string `json:"code"`
	// Message - A human-readable description of the error
	Message string `json:"message"`
	// Stage - Where the request stopped: request (invalid or unsupported parameters), limits, routing, upstream (refused or broken off by the provider) or internal
	Stage *string `json:"stage,omitempty"`
	// Param - The request parameter that caused the error
	Param *string `json:"param,omitempty"`
	// HttpStatus - The HTTP status returned for the error
	HttpStatus *float64 `json:"http_status,omitempty"`
	// ProviderCode - The provider's own error code
	ProviderCode *string `json:"provider_code,omitempty"`
}

// AiGatewayInferenceLogsGetOutputAttempts represents the ai gateway inference logs get output attempts type.
type AiGatewayInferenceLogsGetOutputAttempts struct {
	// Provider - The provider that served the request, by slug. metorial for the Metorial provider.
	Provider string `json:"provider"`
	// ConnectionOwner - customer for one of your provider connections, platform for Metorial's own provider accounts
	ConnectionOwner string `json:"connection_owner"`
	// ConnectionId - Your provider connection. Null for the Metorial provider.
	ConnectionId *string `json:"connection_id,omitempty"`
	// VendorModelId - The provider's own model id. Null for the Metorial provider.
	VendorModelId *string `json:"vendor_model_id,omitempty"`
	// StartedAt - When the attempt started
	StartedAt time.Time `json:"started_at"`
	// DurationMs - How long the attempt took, in ms
	DurationMs float64 `json:"duration_ms"`
	// Outcome - How the attempt ended
	Outcome string `json:"outcome"`
	// Error - Why the request did not succeed
	Error *AiGatewayInferenceLogsGetOutputAttemptsError `json:"error,omitempty"`
}

// AiGatewayInferenceLogsGetOutputError - Why the request did not succeed
type AiGatewayInferenceLogsGetOutputError struct {
	// Code - A machine-readable error code
	Code string `json:"code"`
	// Message - A human-readable description of the error
	Message string `json:"message"`
	// Stage - Where the request stopped: request (invalid or unsupported parameters), limits, routing, upstream (refused or broken off by the provider) or internal
	Stage *string `json:"stage,omitempty"`
	// Param - The request parameter that caused the error
	Param *string `json:"param,omitempty"`
	// HttpStatus - The HTTP status returned for the error
	HttpStatus *float64 `json:"http_status,omitempty"`
	// ProviderCode - The provider's own error code
	ProviderCode *string `json:"provider_code,omitempty"`
}

// AiGatewayInferenceLogsGetOutputToolCalls - Tool calls in this response. `null` when no counts were recorded.
type AiGatewayInferenceLogsGetOutputToolCalls struct {
	// Received - Tool calls the model requested from your client, including incomplete calls.
	Received float64 `json:"received"`
	// Delivered - Tool calls returned to you for execution. Delivery does not confirm execution.
	Delivered float64 `json:"delivered"`
	// Rejected - Tool calls the gateway rejected before delivery.
	Rejected float64 `json:"rejected"`
	// RejectionReasons - Distinct reasons the gateway withheld calls. `missing_required` means the model omitted a required call, even when `rejected` is zero.
	RejectionReasons []string `json:"rejection_reasons"`
	// PatchOutcomes - How the gateway handled Codex patches it merged, forwarded for validation or rejected. An empty list means no special handling was recorded. Delivery does not confirm that Codex applied the patch.
	PatchOutcomes []string `json:"patch_outcomes"`
}

// AiGatewayInferenceLogsGetOutputClientToolResults - Tool results reported by your client. `null` when no counts were recorded.
type AiGatewayInferenceLogsGetOutputClientToolResults struct {
	// Reported - Distinct tool call IDs with completed results in the latest batch you sent. Excludes results from earlier turns.
	Reported float64 `json:"reported"`
	// Errors - Results in `reported` explicitly marked with `is_error` in Anthropic Messages. The gateway does not infer failures from result text.
	Errors float64 `json:"errors"`
}

// AiGatewayInferenceLogsGetOutputSafeguardReviewVerdicts represents the ai gateway inference logs get output safeguard review verdicts type.
type AiGatewayInferenceLogsGetOutputSafeguardReviewVerdicts struct {
	// ToolUseId - ID of the tool call in the Messages response.
	ToolUseId string `json:"tool_use_id"`
	// Outcome - Whether the reviewer flagged the call as dangerous. `unavailable` means the gateway could not obtain a verdict.
	Outcome string `json:"outcome"`
}

// AiGatewayInferenceLogsGetOutputSafeguardReview - Gateway review of this response’s tool calls. `null` when no gateway review was recorded.
type AiGatewayInferenceLogsGetOutputSafeguardReview struct {
	// Model - Model selected to review the tool calls for Claude Auto Mode.
	Model string `json:"model"`
	// RequestId - Inference log ID of the review request. `null` when no review request was recorded.
	RequestId *string `json:"request_id,omitempty"`
	// DurationMs - Time spent reviewing the tool calls, in milliseconds.
	DurationMs float64 `json:"duration_ms"`
	// CostUsd - Cost in USD recorded on the separate review request. Excluded from this request’s `cost`. `null` when unavailable.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// Verdicts - Outcomes for the tool calls in this response.
	Verdicts []AiGatewayInferenceLogsGetOutputSafeguardReviewVerdicts `json:"verdicts"`
}

// AiGatewayInferenceLogsGetOutputUsageInputCacheWriteByTtl represents the ai gateway inference logs get output usage input cache write by ttl type.
type AiGatewayInferenceLogsGetOutputUsageInputCacheWriteByTtl struct {
	// Ttl - How long the provider keeps the cached tokens, for example `5m` or `1h`. `null` when the provider didn't say; those tokens are priced at the provider's default lifetime.
	Ttl *string `json:"ttl,omitempty"`
	// Tokens - Tokens written with this lifetime.
	Tokens float64 `json:"tokens"`
}

// AiGatewayInferenceLogsGetOutputUsageInputCacheWrite - Input tokens written to the prompt cache.
type AiGatewayInferenceLogsGetOutputUsageInputCacheWrite struct {
	// Total - All input tokens written to the prompt cache.
	Total float64 `json:"total"`
	// ByTtl - Cache writes split by cache lifetime. Sums to `total`.
	ByTtl []AiGatewayInferenceLogsGetOutputUsageInputCacheWriteByTtl `json:"by_ttl"`
}

// AiGatewayInferenceLogsGetOutputUsageInput - Input token counts.
type AiGatewayInferenceLogsGetOutputUsageInput struct {
	// Total - All input tokens.
	Total float64 `json:"total"`
	// NoCache - Input tokens not read from the cache.
	NoCache float64 `json:"no_cache"`
	// CacheRead - Input tokens read from the prompt cache.
	CacheRead float64 `json:"cache_read"`
	// CacheWrite - Input tokens written to the prompt cache.
	CacheWrite AiGatewayInferenceLogsGetOutputUsageInputCacheWrite `json:"cache_write"`
}

// AiGatewayInferenceLogsGetOutputUsageOutput - Output token counts.
type AiGatewayInferenceLogsGetOutputUsageOutput struct {
	// Total - All output tokens.
	Total float64 `json:"total"`
	// Text - Output tokens of generated text.
	Text float64 `json:"text"`
	// Reasoning - Output tokens used for reasoning.
	Reasoning float64 `json:"reasoning"`
}

// AiGatewayInferenceLogsGetOutputUsage - Token and hosted tool usage. `null` when no usage was reported. All zero for response cache hits.
type AiGatewayInferenceLogsGetOutputUsage struct {
	// WebSearchCalls - Hosted web searches completed by the provider. Opening a page or finding text on a page does not count as a search.
	WebSearchCalls float64 `json:"web_search_calls"`
	// Input - Input token counts.
	Input AiGatewayInferenceLogsGetOutputUsageInput `json:"input"`
	// Output - Output token counts.
	Output AiGatewayInferenceLogsGetOutputUsageOutput `json:"output"`
}

// AiGatewayInferenceLogsGetOutputCost - Reported cost at request time. A response cache hit skips generation but can still include the cost of classifying tool intent.
type AiGatewayInferenceLogsGetOutputCost struct {
	// TotalUsd - Sum of `customer_usd`, `metorial_usd` and `gateway_fee_usd`.
	TotalUsd float64 `json:"total_usd"`
	// CustomerUsd - USD attributed to your provider connections, including estimates for self-hosted classifiers. Metorial does not bill this amount.
	CustomerUsd float64 `json:"customer_usd"`
	// MetorialUsd - USD billed by Metorial for inference and decision calls through its own provider.
	MetorialUsd float64 `json:"metorial_usd"`
	// DecisionUsd - USD for virtual model routing and tool intent classification, including self-hosted estimates. Already counted in `customer_usd` or `metorial_usd`. Free or unpriced calls and reused answers add zero.
	DecisionUsd float64 `json:"decision_usd"`
	// GatewayFeeUsd - Gateway fee in USD attributed to a successful generation for internal reporting only.
	GatewayFeeUsd float64 `json:"gateway_fee_usd"`
}

// AiGatewayInferenceLogsGetOutputBilledCostComponents - The cost of each type of token and hosted tool call.
type AiGatewayInferenceLogsGetOutputBilledCostComponents struct {
	// Input - USD for input tokens
	Input float64 `json:"input"`
	// CacheRead - USD for tokens read from the prompt cache
	CacheRead float64 `json:"cache_read"`
	// CacheWrite - USD for tokens written to the prompt cache
	CacheWrite float64 `json:"cache_write"`
	// Output - USD for output tokens
	Output float64 `json:"output"`
	// Reasoning - USD for reasoning tokens
	Reasoning float64 `json:"reasoning"`
	// WebSearch - USD for hosted web search calls, excluding the token charges
	WebSearch float64 `json:"web_search"`
}

// AiGatewayInferenceLogsGetOutputBilledCost - How the cost of the model call was priced, without the routing decision. Null if no cost was recorded, e.g. when it never reached a provider.
type AiGatewayInferenceLogsGetOutputBilledCost struct {
	// Currency - The currency of every amount
	Currency string `json:"currency"`
	// Priced - Whether every part of the request could be priced. Parts without a known price count as 0.
	Priced bool `json:"priced"`
	// UnpricedComponents - Usage without a known rate. These components contribute zero to the total.
	UnpricedComponents []string `json:"unpriced_components"`
	// TotalUsd - What the request cost, in USD
	TotalUsd float64 `json:"total_usd"`
	// Components - The cost of each type of token and hosted tool call.
	Components AiGatewayInferenceLogsGetOutputBilledCostComponents `json:"components"`
	// PricingSource - Where the prices came from: the provider's list price, your connection's pricing override, or the Metorial provider's price
	PricingSource string `json:"pricing_source"`
}

// AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWriteByTtl represents the ai gateway inference logs get output cache served usage input cache write by ttl type.
type AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWriteByTtl struct {
	// Ttl - How long the provider keeps the cached tokens, for example `5m` or `1h`. `null` when the provider didn't say; those tokens are priced at the provider's default lifetime.
	Ttl *string `json:"ttl,omitempty"`
	// Tokens - Tokens written with this lifetime.
	Tokens float64 `json:"tokens"`
}

// AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWrite - Input tokens written to the prompt cache.
type AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWrite struct {
	// Total - All input tokens written to the prompt cache.
	Total float64 `json:"total"`
	// ByTtl - Cache writes split by cache lifetime. Sums to `total`.
	ByTtl []AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWriteByTtl `json:"by_ttl"`
}

// AiGatewayInferenceLogsGetOutputCacheServedUsageInput - Input token counts.
type AiGatewayInferenceLogsGetOutputCacheServedUsageInput struct {
	// Total - All input tokens.
	Total float64 `json:"total"`
	// NoCache - Input tokens not read from the cache.
	NoCache float64 `json:"no_cache"`
	// CacheRead - Input tokens read from the prompt cache.
	CacheRead float64 `json:"cache_read"`
	// CacheWrite - Input tokens written to the prompt cache.
	CacheWrite AiGatewayInferenceLogsGetOutputCacheServedUsageInputCacheWrite `json:"cache_write"`
}

// AiGatewayInferenceLogsGetOutputCacheServedUsageOutput - Output token counts.
type AiGatewayInferenceLogsGetOutputCacheServedUsageOutput struct {
	// Total - All output tokens.
	Total float64 `json:"total"`
	// Text - Output tokens of generated text.
	Text float64 `json:"text"`
	// Reasoning - Output tokens used for reasoning.
	Reasoning float64 `json:"reasoning"`
}

// AiGatewayInferenceLogsGetOutputCacheServedUsage - Usage of the original request. A cache hit incurs no additional provider usage.
type AiGatewayInferenceLogsGetOutputCacheServedUsage struct {
	// WebSearchCalls - Hosted web searches completed by the provider. Opening a page or finding text on a page does not count as a search.
	WebSearchCalls float64 `json:"web_search_calls"`
	// Input - Input token counts.
	Input AiGatewayInferenceLogsGetOutputCacheServedUsageInput `json:"input"`
	// Output - Output token counts.
	Output AiGatewayInferenceLogsGetOutputCacheServedUsageOutput `json:"output"`
}

// AiGatewayInferenceLogsGetOutputCache - On a response cache hit, `usage` and `cost` are zero. `null` otherwise.
type AiGatewayInferenceLogsGetOutputCache struct {
	// Hit - Whether the response was served from the response cache
	Hit bool `json:"hit"`
	// SourceLogId - The inference log of the request whose response was stored
	SourceLogId string `json:"source_log_id"`
	// AgeMs - How old the stored response was when it was served, in milliseconds
	AgeMs float64 `json:"age_ms"`
	// SavedUsd - What the request would have cost without the cache: what the source request cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedUsage - Usage of the original request. A cache hit incurs no additional provider usage.
	ServedUsage AiGatewayInferenceLogsGetOutputCacheServedUsage `json:"served_usage"`
}

// AiGatewayInferenceLogsGetOutputGuardrailsMatches represents the ai gateway inference logs get output guardrails matches type.
type AiGatewayInferenceLogsGetOutputGuardrailsMatches struct {
	// Check - Check that matched.
	Check string `json:"check"`
	// Type - Kind of value, such as `email` or `openai_key`. `term` for blocked terms, which are not named.
	Type string `json:"type"`
	// Direction - `input` for the request, `output` for the model response.
	Direction string `json:"direction"`
	// Action - What was done.
	Action string `json:"action"`
	// Count - How many values of this kind matched.
	Count float64 `json:"count"`
}

// AiGatewayInferenceLogsGetOutputGuardrails - What the guardrails found. Matched values are never stored. `null` when no guardrails applied to the request.
type AiGatewayInferenceLogsGetOutputGuardrails struct {
	// Blocked - Whether a guardrail rejected the request. Content is never stored for blocked requests.
	Blocked bool `json:"blocked"`
	// Matches - Matches grouped by check, kind of value, direction and action.
	Matches []AiGatewayInferenceLogsGetOutputGuardrailsMatches `json:"matches"`
	// Truncated - Whether the text was too long to scan completely.
	Truncated bool `json:"truncated"`
}

// AiGatewayInferenceLogsGetOutputRulesetsGroups represents the ai gateway inference logs get output rulesets groups type.
type AiGatewayInferenceLogsGetOutputRulesetsGroups struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name when the request was made.
	Name string `json:"name"`
}

// AiGatewayInferenceLogsGetOutputRulesets represents the ai gateway inference logs get output rulesets type.
type AiGatewayInferenceLogsGetOutputRulesets struct {
	// Id - Unique ID of the ruleset.
	Id string `json:"id"`
	// Kind - Whether the ruleset is the global one, a shared one, or custom to a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Groups - Consumer groups the ruleset applied through, at most 20. Empty for other tiers and for older requests.
	Groups []AiGatewayInferenceLogsGetOutputRulesetsGroups `json:"groups"`
}

// AiGatewayInferenceLogsGetOutputTiming - When the request ran and how long it took
type AiGatewayInferenceLogsGetOutputTiming struct {
	// ReceivedAt - When the gateway received the request
	ReceivedAt time.Time `json:"received_at"`
	// UpstreamStartedAt - When the request was sent to the provider
	UpstreamStartedAt *time.Time `json:"upstream_started_at,omitempty"`
	// FirstTokenAt - When the first token was received
	FirstTokenAt *time.Time `json:"first_token_at,omitempty"`
	// CompletedAt - When the request completed
	CompletedAt time.Time `json:"completed_at"`
	// TotalMs - How long the whole request took, in ms
	TotalMs float64 `json:"total_ms"`
	// UpstreamMs - How long the provider took, in ms
	UpstreamMs *float64 `json:"upstream_ms,omitempty"`
	// TimeToFirstTokenMs - How long until the first token arrived, in ms
	TimeToFirstTokenMs *float64 `json:"time_to_first_token_ms,omitempty"`
}

// AiGatewayInferenceLogsGetOutputRequest - A summary of the request, without its content
type AiGatewayInferenceLogsGetOutputRequest struct {
	// MessageCount - Messages in the request
	MessageCount *float64 `json:"message_count,omitempty"`
	// ToolCount - Tools offered in the request
	ToolCount *float64 `json:"tool_count,omitempty"`
	// MaxOutputTokens - The output token limit set in the request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// UserAgent - The client's user agent
	UserAgent *string `json:"user_agent,omitempty"`
}

// AiGatewayInferenceLogsGetOutputContent - The request and response bodies. Only returned when requested with include_content and still stored.
type AiGatewayInferenceLogsGetOutputContent struct {
	// Request - The request body as sent by the client
	Request map[string]any `json:"request"`
	// Response - The response body. Null if there was none.
	Response *map[string]any `json:"response,omitempty"`
}

// AiGatewayInferenceLogsGetOutput represents the ai gateway inference logs get output type.
type AiGatewayInferenceLogsGetOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The inference log's unique identifier
	Id string `json:"id"`
	// TokenId - The AI gateway token the request was made with
	TokenId string `json:"token_id"`
	// Token - AI gateway token the request was made with. `null` once the token no longer exists, for example a playground token after it expired.
	Token *AiGatewayInferenceLogsGetOutputToken `json:"token,omitempty"`
	// Consumer - The consumer of the token at the time of the request. Null if the token had no consumer or the consumer no longer exists.
	Consumer *AiGatewayInferenceLogsGetOutputConsumer `json:"consumer,omitempty"`
	// Source - Where the request came from: `api` for requests made with an AI gateway token, `playground` for requests sent from the dashboard playground
	Source string `json:"source"`
	// ActorId - The dashboard member who sent a playground request. Null for API requests.
	ActorId *string `json:"actor_id,omitempty"`
	// Dialect - The API format the request was made in
	Dialect string `json:"dialect"`
	// Operation - What the request did
	Operation string `json:"operation"`
	// RequestId - The request id sent by the client, if any
	RequestId *string `json:"request_id,omitempty"`
	// RequestClass - Purpose reported by the client or recognized by the gateway. `auxiliary` covers other background work. `null` when unclassified.
	RequestClass *string `json:"request_class,omitempty"`
	// SessionId - Opaque session ID scoped to the gateway token and `session_source`. Use it to filter inference logs and usage. `null` when unavailable.
	SessionId *string `json:"session_id,omitempty"`
	// SessionSource - How the gateway identified the session. `explicit` means you supplied the session ID in metadata. `null` when no session was recorded.
	SessionSource *string `json:"session_source,omitempty"`
	// ConversationId - Opaque ID derived from `x-metorial-conversation-id`. Use it to filter requests across sessions that share the same gateway token. `null` when unavailable.
	ConversationId *string `json:"conversation_id,omitempty"`
	// ThreadId - Thread that sent this request. `null` when unavailable.
	ThreadId *string `json:"thread_id,omitempty"`
	// TurnId - Turn that produced this request. One turn can span several requests. `null` when unavailable.
	TurnId *string `json:"turn_id,omitempty"`
	// AgentId - Agent that sent this request. `null` when unavailable.
	AgentId *string `json:"agent_id,omitempty"`
	// ParentAgentId - Agent that delegated work to this agent. `null` when unavailable.
	ParentAgentId *string `json:"parent_agent_id,omitempty"`
	// ParentThreadId - Thread that started this thread. `null` when unavailable.
	ParentThreadId *string `json:"parent_thread_id,omitempty"`
	// ParentTurnId - Turn that started this turn. `null` when unavailable.
	ParentTurnId *string `json:"parent_turn_id,omitempty"`
	// RootTurnId - Top-level turn that started this chain of turns. `null` when unavailable.
	RootTurnId *string `json:"root_turn_id,omitempty"`
	// RequestedModel - The model or virtual model as given in the request
	RequestedModel string `json:"requested_model"`
	// Model - The model that was used. Null if no model was resolved.
	Model *AiGatewayInferenceLogsGetOutputModel `json:"model,omitempty"`
	// VirtualModel - How the virtual model routed the request. Null for direct requests.
	VirtualModel *AiGatewayInferenceLogsGetOutputVirtualModel `json:"virtual_model,omitempty"`
	// Metadata - Metadata sent with the request
	Metadata map[string]string `json:"metadata"`
	// CaseCode - Case code sent with the request, in uppercase. `null` without a usable code.
	CaseCode *string `json:"case_code,omitempty"`
	// CaseCodeInvalid - `true` when the request sent a malformed case code, which is not stored.
	CaseCodeInvalid bool `json:"case_code_invalid"`
	// Feedback - Flag that the person who made the request put on its answer. `null` when the answer is not flagged.
	Feedback *AiGatewayInferenceLogsGetOutputFeedback `json:"feedback,omitempty"`
	// CostGroup - Consumer group the cost was assigned to when the request was made. `null` when the consumer was in none of the groups listed for cost reports.
	CostGroup *AiGatewayInferenceLogsGetOutputCostGroup `json:"cost_group,omitempty"`
	// Route - Where the request was served. Null if it never reached a provider.
	Route *AiGatewayInferenceLogsGetOutputRoute `json:"route,omitempty"`
	// Attempts - Every provider the request was sent to, in order. More than one when fallbacks were used.
	Attempts []AiGatewayInferenceLogsGetOutputAttempts `json:"attempts"`
	// Status - How the request ended. rejected requests never reached a provider (invalid parameters, limits or routing); failed ones were refused or broken off by the provider.
	Status string `json:"status"`
	// FinishReason - Why the model stopped generating, as reported by it
	FinishReason *string `json:"finish_reason,omitempty"`
	// Error - Why the request did not succeed
	Error *AiGatewayInferenceLogsGetOutputError `json:"error,omitempty"`
	// ToolCalls - Tool calls in this response. `null` when no counts were recorded.
	ToolCalls *AiGatewayInferenceLogsGetOutputToolCalls `json:"tool_calls,omitempty"`
	// ClientToolResults - Tool results reported by your client. `null` when no counts were recorded.
	ClientToolResults *AiGatewayInferenceLogsGetOutputClientToolResults `json:"client_tool_results,omitempty"`
	// SafeguardReview - Gateway review of this response’s tool calls. `null` when no gateway review was recorded.
	SafeguardReview *AiGatewayInferenceLogsGetOutputSafeguardReview `json:"safeguard_review,omitempty"`
	// SafeguardParentId - Inference log ID of the request whose tool calls this request reviewed. `null` for other requests.
	SafeguardParentId *string `json:"safeguard_parent_id,omitempty"`
	// Usage - Token and hosted tool usage. `null` when no usage was reported. All zero for response cache hits.
	Usage *AiGatewayInferenceLogsGetOutputUsage `json:"usage,omitempty"`
	// TokenChargeStatus - How Metorial billed tokens on the final attempt. `unknown` when the provider did not report token usage. `null` for customer connections or when no status was recorded. Excludes hosted searches and routing decisions.
	TokenChargeStatus *string `json:"token_charge_status,omitempty"`
	// Cost - Reported cost at request time. A response cache hit skips generation but can still include the cost of classifying tool intent.
	Cost AiGatewayInferenceLogsGetOutputCost `json:"cost"`
	// BilledCost - How the cost of the model call was priced, without the routing decision. Null if no cost was recorded, e.g. when it never reached a provider.
	BilledCost *AiGatewayInferenceLogsGetOutputBilledCost `json:"billed_cost,omitempty"`
	// Cache - On a response cache hit, `usage` and `cost` are zero. `null` otherwise.
	Cache *AiGatewayInferenceLogsGetOutputCache `json:"cache,omitempty"`
	// Guardrails - What the guardrails found. Matched values are never stored. `null` when no guardrails applied to the request.
	Guardrails *AiGatewayInferenceLogsGetOutputGuardrails `json:"guardrails,omitempty"`
	// Rulesets - The rulesets that applied to the request, strongest first. Empty for requests logged before rulesets existed.
	Rulesets []AiGatewayInferenceLogsGetOutputRulesets `json:"rulesets"`
	// Timing - When the request ran and how long it took
	Timing AiGatewayInferenceLogsGetOutputTiming `json:"timing"`
	// Request - A summary of the request, without its content
	Request AiGatewayInferenceLogsGetOutputRequest `json:"request"`
	// HasContent - Whether the gateway stored the request and response bodies. It never stores bodies for safeguard review requests, even when content logging is enabled.
	HasContent bool `json:"has_content"`
	// Content - The request and response bodies. Only returned when requested with include_content and still stored.
	Content *AiGatewayInferenceLogsGetOutputContent `json:"content,omitempty"`
	// ReplayBody - The request body in its dialect with model set to the requested model, ready to send again. Only returned with content, and null for token counting requests.
	ReplayBody *map[string]any `json:"replay_body,omitempty"`
	// ExpiresAt - When the log is deleted
	ExpiresAt time.Time `json:"expires_at"`
	// CreatedAt - When the gateway received the request
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayInferenceLogsGetOutputFromJSON deserializes JSON data into a AiGatewayInferenceLogsGetOutput.
func MapAiGatewayInferenceLogsGetOutputFromJSON(data []byte) (*AiGatewayInferenceLogsGetOutput, error) {
	var v AiGatewayInferenceLogsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayInferenceLogsGetOutputToJSON serializes a AiGatewayInferenceLogsGetOutput to JSON.
func MapAiGatewayInferenceLogsGetOutputToJSON(v *AiGatewayInferenceLogsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayInferenceLogsGetQuery represents the ai gateway inference logs get query type.
type AiGatewayInferenceLogsGetQuery struct {
	// IncludeContent - Return the stored request and response bodies. They exist only for requests made while content logging was enabled, and until their retention ends.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// MapAiGatewayInferenceLogsGetQueryFromJSON deserializes JSON data into a AiGatewayInferenceLogsGetQuery.
func MapAiGatewayInferenceLogsGetQueryFromJSON(data []byte) (*AiGatewayInferenceLogsGetQuery, error) {
	var v AiGatewayInferenceLogsGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayInferenceLogsGetQueryToJSON serializes a AiGatewayInferenceLogsGetQuery to JSON.
func MapAiGatewayInferenceLogsGetQueryToJSON(v *AiGatewayInferenceLogsGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
