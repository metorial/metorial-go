package inferencelogs

import (
	"encoding/json"
	"time"
)

// AiGatewayInferenceLogsListOutputItemsToken - AI gateway token the request was made with. `null` once the token no longer exists, for example a playground token after it expired.
type AiGatewayInferenceLogsListOutputItemsToken struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Prefix - The first characters of the secret, to recognize the token by.
	Prefix string `json:"prefix"`
}

// AiGatewayInferenceLogsListOutputItemsConsumer - The consumer of the token at the time of the request. Null if the token had no consumer or the consumer no longer exists.
type AiGatewayInferenceLogsListOutputItemsConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayInferenceLogsListOutputItemsModel - The model that was used. Null if no model was resolved.
type AiGatewayInferenceLogsListOutputItemsModel struct {
	// Id - The model's unique identifier
	Id *string `json:"id,omitempty"`
	// Slug - The model's slug
	Slug string `json:"slug"`
	// LabSlug - The lab that makes the model
	LabSlug string `json:"lab_slug"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModelTrace represents the ai gateway inference logs list output items virtual model trace type.
type AiGatewayInferenceLogsListOutputItemsVirtualModelTrace struct {
	// RuleId - The rule that was evaluated
	RuleId string `json:"rule_id"`
	// Outcome - What evaluating the rule resulted in
	Outcome string `json:"outcome"`
	// Error - Why evaluating the rule failed
	Error *string `json:"error,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModelSkippedTargets represents the ai gateway inference logs list output items virtual model skipped targets type.
type AiGatewayInferenceLogsListOutputItemsVirtualModelSkippedTargets struct {
	// Model - The model that was skipped
	Model string `json:"model"`
	// Reason - Why it was skipped
	Reason string `json:"reason"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionConnection - The provider connection the decision ran over. Null when it ran on the Metorial provider or failed before a connection was chosen.
type AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionConnection struct {
	// Id - The ID of the provider connection the decision ran over
	Id string `json:"id"`
	// Scope - pinned if the virtual model names the connection, instance_default if it is the instance's default connection for the decision model's provider
	Scope string `json:"scope"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionError - Why the decision failed
type AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionError struct {
	// Code - A machine-readable error code
	Code string `json:"code"`
	// Message - A human-readable description
	Message string `json:"message"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModelDecision - The model-made routing decision, when a rule asked for one
type AiGatewayInferenceLogsListOutputItemsVirtualModelDecision struct {
	// Model - The model that made the decision
	Model string `json:"model"`
	// Source - customer if the decision ran over your provider connection, platform for the Metorial provider
	Source *string `json:"source,omitempty"`
	// Connection - The provider connection the decision ran over. Null when it ran on the Metorial provider or failed before a connection was chosen.
	Connection *AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionConnection `json:"connection,omitempty"`
	// Cached - Whether a cached decision was reused
	Cached bool `json:"cached"`
	// Forced - Signals whose values were forced when testing the virtual model instead of coming from the decision model
	Forced []string `json:"forced"`
	// LatencyMs - How long the decision took, in ms
	LatencyMs float64 `json:"latency_ms"`
	// InputTokens - Input tokens the decision used
	InputTokens float64 `json:"input_tokens"`
	// CostUsd - What the decision cost, in USD
	CostUsd float64 `json:"cost_usd"`
	// Signals - The signals the decision produced
	Signals *map[string]any `json:"signals,omitempty"`
	// Error - Why the decision failed
	Error *AiGatewayInferenceLogsListOutputItemsVirtualModelDecisionError `json:"error,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsVirtualModel - How the virtual model routed the request. Null for direct requests.
type AiGatewayInferenceLogsListOutputItemsVirtualModel struct {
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
	// Reason - Why the targets were chosen: a rule matched, the version's defaults applied, or an earlier choice was reused
	Reason string `json:"reason"`
	// Trace - Every rule that was evaluated, in order
	Trace []AiGatewayInferenceLogsListOutputItemsVirtualModelTrace `json:"trace"`
	// Targets - The models the request could be routed to
	Targets []string `json:"targets"`
	// SkippedTargets - Targets that could not be used
	SkippedTargets []AiGatewayInferenceLogsListOutputItemsVirtualModelSkippedTargets `json:"skipped_targets"`
	// Decision - The model-made routing decision, when a rule asked for one
	Decision *AiGatewayInferenceLogsListOutputItemsVirtualModelDecision `json:"decision,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsRoute - Where the request was served. Null if it never reached a provider.
type AiGatewayInferenceLogsListOutputItemsRoute struct {
	// Provider - The provider that served the request, by slug. metorial for the Metorial provider.
	Provider string `json:"provider"`
	// ConnectionOwner - customer for one of your provider connections, platform for Metorial's own provider accounts
	ConnectionOwner string `json:"connection_owner"`
	// ConnectionId - Your provider connection. Null for the Metorial provider.
	ConnectionId *string `json:"connection_id,omitempty"`
	// VendorModelId - The provider's own model id. Null for the Metorial provider.
	VendorModelId *string `json:"vendor_model_id,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsAttemptsError - Why the request did not succeed
type AiGatewayInferenceLogsListOutputItemsAttemptsError struct {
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

// AiGatewayInferenceLogsListOutputItemsAttempts represents the ai gateway inference logs list output items attempts type.
type AiGatewayInferenceLogsListOutputItemsAttempts struct {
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
	Error *AiGatewayInferenceLogsListOutputItemsAttemptsError `json:"error,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsError - Why the request did not succeed
type AiGatewayInferenceLogsListOutputItemsError struct {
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

// AiGatewayInferenceLogsListOutputItemsToolCalls - Tool calls in this response. `null` when no counts were recorded.
type AiGatewayInferenceLogsListOutputItemsToolCalls struct {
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

// AiGatewayInferenceLogsListOutputItemsClientToolResults - Tool results reported by your client. `null` when no counts were recorded.
type AiGatewayInferenceLogsListOutputItemsClientToolResults struct {
	// Reported - Distinct tool call IDs with completed results in the latest batch you sent. Excludes results from earlier turns.
	Reported float64 `json:"reported"`
	// Errors - Results in `reported` explicitly marked with `is_error` in Anthropic Messages. The gateway does not infer failures from result text.
	Errors float64 `json:"errors"`
}

// AiGatewayInferenceLogsListOutputItemsSafeguardReviewVerdicts represents the ai gateway inference logs list output items safeguard review verdicts type.
type AiGatewayInferenceLogsListOutputItemsSafeguardReviewVerdicts struct {
	// ToolUseId - ID of the tool call in the Messages response.
	ToolUseId string `json:"tool_use_id"`
	// Outcome - Whether the reviewer flagged the call as dangerous. `unavailable` means the gateway could not obtain a verdict.
	Outcome string `json:"outcome"`
}

// AiGatewayInferenceLogsListOutputItemsSafeguardReview - Gateway review of this response’s tool calls. `null` when no gateway review was recorded.
type AiGatewayInferenceLogsListOutputItemsSafeguardReview struct {
	// Model - Model selected to review the tool calls for Claude Auto Mode.
	Model string `json:"model"`
	// RequestId - Inference log ID of the review request. `null` when no review request was recorded.
	RequestId *string `json:"request_id,omitempty"`
	// DurationMs - Time spent reviewing the tool calls, in milliseconds.
	DurationMs float64 `json:"duration_ms"`
	// CostUsd - Cost in USD recorded on the separate review request. Excluded from this request’s `cost`. `null` when unavailable.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// Verdicts - Outcomes for the tool calls in this response.
	Verdicts []AiGatewayInferenceLogsListOutputItemsSafeguardReviewVerdicts `json:"verdicts"`
}

// AiGatewayInferenceLogsListOutputItemsUsageInputCacheWriteByTtl represents the ai gateway inference logs list output items usage input cache write by ttl type.
type AiGatewayInferenceLogsListOutputItemsUsageInputCacheWriteByTtl struct {
	// Ttl - How long the provider keeps the cached tokens, for example `5m` or `1h`. `null` when the provider didn't say; those tokens are priced at the provider's default lifetime.
	Ttl *string `json:"ttl,omitempty"`
	// Tokens - Tokens written with this lifetime.
	Tokens float64 `json:"tokens"`
}

// AiGatewayInferenceLogsListOutputItemsUsageInputCacheWrite - Input tokens written to the prompt cache.
type AiGatewayInferenceLogsListOutputItemsUsageInputCacheWrite struct {
	// Total - All input tokens written to the prompt cache.
	Total float64 `json:"total"`
	// ByTtl - Cache writes split by cache lifetime. Sums to `total`.
	ByTtl []AiGatewayInferenceLogsListOutputItemsUsageInputCacheWriteByTtl `json:"by_ttl"`
}

// AiGatewayInferenceLogsListOutputItemsUsageInput - Input token counts.
type AiGatewayInferenceLogsListOutputItemsUsageInput struct {
	// Total - All input tokens.
	Total float64 `json:"total"`
	// NoCache - Input tokens not read from the cache.
	NoCache float64 `json:"no_cache"`
	// CacheRead - Input tokens read from the prompt cache.
	CacheRead float64 `json:"cache_read"`
	// CacheWrite - Input tokens written to the prompt cache.
	CacheWrite AiGatewayInferenceLogsListOutputItemsUsageInputCacheWrite `json:"cache_write"`
}

// AiGatewayInferenceLogsListOutputItemsUsageOutput - Output token counts.
type AiGatewayInferenceLogsListOutputItemsUsageOutput struct {
	// Total - All output tokens.
	Total float64 `json:"total"`
	// Text - Output tokens of generated text.
	Text float64 `json:"text"`
	// Reasoning - Output tokens used for reasoning.
	Reasoning float64 `json:"reasoning"`
}

// AiGatewayInferenceLogsListOutputItemsUsage - Token and hosted tool usage. `null` when no usage was reported. All zero for response cache hits.
type AiGatewayInferenceLogsListOutputItemsUsage struct {
	// WebSearchCalls - Hosted web searches completed by the provider. Opening a page or finding text on a page does not count as a search.
	WebSearchCalls float64 `json:"web_search_calls"`
	// Input - Input token counts.
	Input AiGatewayInferenceLogsListOutputItemsUsageInput `json:"input"`
	// Output - Output token counts.
	Output AiGatewayInferenceLogsListOutputItemsUsageOutput `json:"output"`
}

// AiGatewayInferenceLogsListOutputItemsCost - What the request cost, split by who bills it. Zero for cache hits.
type AiGatewayInferenceLogsListOutputItemsCost struct {
	// TotalUsd - What the request cost in total, in USD, including the routing decision
	TotalUsd float64 `json:"total_usd"`
	// CustomerUsd - The part billed on your own provider connections, in USD
	CustomerUsd float64 `json:"customer_usd"`
	// MetorialUsd - The part Metorial bills: requests served by the Metorial provider and decisions that ran on it, in USD
	MetorialUsd float64 `json:"metorial_usd"`
	// DecisionUsd - The virtual model's routing decision, in USD, whichever side paid for it
	DecisionUsd float64 `json:"decision_usd"`
}

// AiGatewayInferenceLogsListOutputItemsBilledCostComponents - The cost of each type of token and hosted tool call.
type AiGatewayInferenceLogsListOutputItemsBilledCostComponents struct {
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

// AiGatewayInferenceLogsListOutputItemsBilledCost - How the cost of the model call was priced, without the routing decision. Null if no cost was recorded, e.g. when it never reached a provider.
type AiGatewayInferenceLogsListOutputItemsBilledCost struct {
	// Currency - The currency of every amount
	Currency string `json:"currency"`
	// Priced - Whether every part of the request could be priced. Parts without a known price count as 0.
	Priced bool `json:"priced"`
	// UnpricedComponents - Usage without a known rate. These components contribute zero to the total.
	UnpricedComponents []string `json:"unpriced_components"`
	// TotalUsd - What the request cost, in USD
	TotalUsd float64 `json:"total_usd"`
	// Components - The cost of each type of token and hosted tool call.
	Components AiGatewayInferenceLogsListOutputItemsBilledCostComponents `json:"components"`
	// PricingSource - Where the prices came from: the provider's list price, your connection's pricing override, or the Metorial provider's price
	PricingSource string `json:"pricing_source"`
}

// AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWriteByTtl represents the ai gateway inference logs list output items cache served usage input cache write by ttl type.
type AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWriteByTtl struct {
	// Ttl - How long the provider keeps the cached tokens, for example `5m` or `1h`. `null` when the provider didn't say; those tokens are priced at the provider's default lifetime.
	Ttl *string `json:"ttl,omitempty"`
	// Tokens - Tokens written with this lifetime.
	Tokens float64 `json:"tokens"`
}

// AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWrite - Input tokens written to the prompt cache.
type AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWrite struct {
	// Total - All input tokens written to the prompt cache.
	Total float64 `json:"total"`
	// ByTtl - Cache writes split by cache lifetime. Sums to `total`.
	ByTtl []AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWriteByTtl `json:"by_ttl"`
}

// AiGatewayInferenceLogsListOutputItemsCacheServedUsageInput - Input token counts.
type AiGatewayInferenceLogsListOutputItemsCacheServedUsageInput struct {
	// Total - All input tokens.
	Total float64 `json:"total"`
	// NoCache - Input tokens not read from the cache.
	NoCache float64 `json:"no_cache"`
	// CacheRead - Input tokens read from the prompt cache.
	CacheRead float64 `json:"cache_read"`
	// CacheWrite - Input tokens written to the prompt cache.
	CacheWrite AiGatewayInferenceLogsListOutputItemsCacheServedUsageInputCacheWrite `json:"cache_write"`
}

// AiGatewayInferenceLogsListOutputItemsCacheServedUsageOutput - Output token counts.
type AiGatewayInferenceLogsListOutputItemsCacheServedUsageOutput struct {
	// Total - All output tokens.
	Total float64 `json:"total"`
	// Text - Output tokens of generated text.
	Text float64 `json:"text"`
	// Reasoning - Output tokens used for reasoning.
	Reasoning float64 `json:"reasoning"`
}

// AiGatewayInferenceLogsListOutputItemsCacheServedUsage - Usage of the original request. A cache hit incurs no additional provider usage.
type AiGatewayInferenceLogsListOutputItemsCacheServedUsage struct {
	// WebSearchCalls - Hosted web searches completed by the provider. Opening a page or finding text on a page does not count as a search.
	WebSearchCalls float64 `json:"web_search_calls"`
	// Input - Input token counts.
	Input AiGatewayInferenceLogsListOutputItemsCacheServedUsageInput `json:"input"`
	// Output - Output token counts.
	Output AiGatewayInferenceLogsListOutputItemsCacheServedUsageOutput `json:"output"`
}

// AiGatewayInferenceLogsListOutputItemsCache - Set when the response came from the response cache. No provider was called, so `usage` is all zero and the request costs nothing. Null otherwise.
type AiGatewayInferenceLogsListOutputItemsCache struct {
	// Hit - Whether the response was served from the response cache
	Hit bool `json:"hit"`
	// SourceLogId - The inference log of the request whose response was stored
	SourceLogId string `json:"source_log_id"`
	// AgeMs - How old the stored response was when it was served, in milliseconds
	AgeMs float64 `json:"age_ms"`
	// SavedUsd - What the request would have cost without the cache: what the source request cost, in USD
	SavedUsd float64 `json:"saved_usd"`
	// ServedUsage - Usage of the original request. A cache hit incurs no additional provider usage.
	ServedUsage AiGatewayInferenceLogsListOutputItemsCacheServedUsage `json:"served_usage"`
}

// AiGatewayInferenceLogsListOutputItemsGuardrailsMatches represents the ai gateway inference logs list output items guardrails matches type.
type AiGatewayInferenceLogsListOutputItemsGuardrailsMatches struct {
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

// AiGatewayInferenceLogsListOutputItemsGuardrails - What the guardrails found. Matched values are never stored. `null` when no guardrails applied to the request.
type AiGatewayInferenceLogsListOutputItemsGuardrails struct {
	// Blocked - Whether a guardrail rejected the request. Content is never stored for blocked requests.
	Blocked bool `json:"blocked"`
	// Matches - Matches grouped by check, kind of value, direction and action.
	Matches []AiGatewayInferenceLogsListOutputItemsGuardrailsMatches `json:"matches"`
	// Truncated - Whether the text was too long to scan completely.
	Truncated bool `json:"truncated"`
}

// AiGatewayInferenceLogsListOutputItemsRulesets represents the ai gateway inference logs list output items rulesets type.
type AiGatewayInferenceLogsListOutputItemsRulesets struct {
	// Id - Unique ID of the ruleset.
	Id string `json:"id"`
	// Kind - Whether the ruleset is the global one, a shared one, or custom to a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
}

// AiGatewayInferenceLogsListOutputItemsTiming - When the request ran and how long it took
type AiGatewayInferenceLogsListOutputItemsTiming struct {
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

// AiGatewayInferenceLogsListOutputItemsRequest - A summary of the request, without its content
type AiGatewayInferenceLogsListOutputItemsRequest struct {
	// MessageCount - Messages in the request
	MessageCount *float64 `json:"message_count,omitempty"`
	// ToolCount - Tools offered in the request
	ToolCount *float64 `json:"tool_count,omitempty"`
	// MaxOutputTokens - The output token limit set in the request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// UserAgent - The client's user agent
	UserAgent *string `json:"user_agent,omitempty"`
}

// AiGatewayInferenceLogsListOutputItemsContent - The request and response bodies. Only returned when requested with include_content and still stored.
type AiGatewayInferenceLogsListOutputItemsContent struct {
	// Request - The request body as sent by the client
	Request map[string]any `json:"request"`
	// Response - The response body. Null if there was none.
	Response *map[string]any `json:"response,omitempty"`
}

// AiGatewayInferenceLogsListOutputItems represents the ai gateway inference logs list output items type.
type AiGatewayInferenceLogsListOutputItems struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The inference log's unique identifier
	Id string `json:"id"`
	// TokenId - The AI gateway token the request was made with
	TokenId string `json:"token_id"`
	// Token - AI gateway token the request was made with. `null` once the token no longer exists, for example a playground token after it expired.
	Token *AiGatewayInferenceLogsListOutputItemsToken `json:"token,omitempty"`
	// Consumer - The consumer of the token at the time of the request. Null if the token had no consumer or the consumer no longer exists.
	Consumer *AiGatewayInferenceLogsListOutputItemsConsumer `json:"consumer,omitempty"`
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
	Model *AiGatewayInferenceLogsListOutputItemsModel `json:"model,omitempty"`
	// VirtualModel - How the virtual model routed the request. Null for direct requests.
	VirtualModel *AiGatewayInferenceLogsListOutputItemsVirtualModel `json:"virtual_model,omitempty"`
	// Metadata - Metadata sent with the request
	Metadata map[string]string `json:"metadata"`
	// Route - Where the request was served. Null if it never reached a provider.
	Route *AiGatewayInferenceLogsListOutputItemsRoute `json:"route,omitempty"`
	// Attempts - Every provider the request was sent to, in order. More than one when fallbacks were used.
	Attempts []AiGatewayInferenceLogsListOutputItemsAttempts `json:"attempts"`
	// Status - How the request ended. rejected requests never reached a provider (invalid parameters, limits or routing); failed ones were refused or broken off by the provider.
	Status string `json:"status"`
	// FinishReason - Why the model stopped generating, as reported by it
	FinishReason *string `json:"finish_reason,omitempty"`
	// Error - Why the request did not succeed
	Error *AiGatewayInferenceLogsListOutputItemsError `json:"error,omitempty"`
	// ToolCalls - Tool calls in this response. `null` when no counts were recorded.
	ToolCalls *AiGatewayInferenceLogsListOutputItemsToolCalls `json:"tool_calls,omitempty"`
	// ClientToolResults - Tool results reported by your client. `null` when no counts were recorded.
	ClientToolResults *AiGatewayInferenceLogsListOutputItemsClientToolResults `json:"client_tool_results,omitempty"`
	// SafeguardReview - Gateway review of this response’s tool calls. `null` when no gateway review was recorded.
	SafeguardReview *AiGatewayInferenceLogsListOutputItemsSafeguardReview `json:"safeguard_review,omitempty"`
	// SafeguardParentId - Inference log ID of the request whose tool calls this request reviewed. `null` for other requests.
	SafeguardParentId *string `json:"safeguard_parent_id,omitempty"`
	// Usage - Token and hosted tool usage. `null` when no usage was reported. All zero for response cache hits.
	Usage *AiGatewayInferenceLogsListOutputItemsUsage `json:"usage,omitempty"`
	// TokenChargeStatus - How Metorial billed tokens on the final attempt. `unknown` when the provider did not report token usage. `null` for customer connections or when no status was recorded. Excludes hosted searches and routing decisions.
	TokenChargeStatus *string `json:"token_charge_status,omitempty"`
	// Cost - What the request cost, split by who bills it. Zero for cache hits.
	Cost AiGatewayInferenceLogsListOutputItemsCost `json:"cost"`
	// BilledCost - How the cost of the model call was priced, without the routing decision. Null if no cost was recorded, e.g. when it never reached a provider.
	BilledCost *AiGatewayInferenceLogsListOutputItemsBilledCost `json:"billed_cost,omitempty"`
	// Cache - Set when the response came from the response cache. No provider was called, so `usage` is all zero and the request costs nothing. Null otherwise.
	Cache *AiGatewayInferenceLogsListOutputItemsCache `json:"cache,omitempty"`
	// Guardrails - What the guardrails found. Matched values are never stored. `null` when no guardrails applied to the request.
	Guardrails *AiGatewayInferenceLogsListOutputItemsGuardrails `json:"guardrails,omitempty"`
	// Rulesets - The rulesets that applied to the request, strongest first. Empty for requests logged before rulesets existed.
	Rulesets []AiGatewayInferenceLogsListOutputItemsRulesets `json:"rulesets"`
	// Timing - When the request ran and how long it took
	Timing AiGatewayInferenceLogsListOutputItemsTiming `json:"timing"`
	// Request - A summary of the request, without its content
	Request AiGatewayInferenceLogsListOutputItemsRequest `json:"request"`
	// HasContent - Whether the gateway stored the request and response bodies. It never stores bodies for safeguard review requests, even when content logging is enabled.
	HasContent bool `json:"has_content"`
	// Content - The request and response bodies. Only returned when requested with include_content and still stored.
	Content *AiGatewayInferenceLogsListOutputItemsContent `json:"content,omitempty"`
	// ReplayBody - The request body in its dialect with model set to the requested model, ready to send again. Only returned with content, and null for token counting requests.
	ReplayBody *map[string]any `json:"replay_body,omitempty"`
	// ExpiresAt - When the log is deleted
	ExpiresAt time.Time `json:"expires_at"`
	// CreatedAt - When the gateway received the request
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayInferenceLogsListOutputPagination represents the ai gateway inference logs list output pagination type.
type AiGatewayInferenceLogsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayInferenceLogsListOutput represents the ai gateway inference logs list output type.
type AiGatewayInferenceLogsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                     `json:"object"`
	Items      []AiGatewayInferenceLogsListOutputItems    `json:"items"`
	Pagination AiGatewayInferenceLogsListOutputPagination `json:"pagination"`
}

// MapAiGatewayInferenceLogsListOutputFromJSON deserializes JSON data into a AiGatewayInferenceLogsListOutput.
func MapAiGatewayInferenceLogsListOutputFromJSON(data []byte) (*AiGatewayInferenceLogsListOutput, error) {
	var v AiGatewayInferenceLogsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayInferenceLogsListOutputToJSON serializes a AiGatewayInferenceLogsListOutput to JSON.
func MapAiGatewayInferenceLogsListOutputToJSON(v *AiGatewayInferenceLogsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayInferenceLogsListQuery represents the ai gateway inference logs list query type.
type AiGatewayInferenceLogsListQuery struct {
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
	// TokenId - Only requests made with these AI gateway tokens. Repeat the parameter to match any of several values.
	TokenId *any `json:"token_id,omitempty"`
	// ConsumerId - Only requests made with tokens of these consumers. Repeat the parameter to match any of several values.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// SessionId - Only requests from one of these sessions. Use up to 50 `session_id` values from inference logs.
	SessionId *any `json:"session_id,omitempty"`
	// ConversationId - Only requests from one of these conversations. Use up to 50 `conversation_id` values from inference logs.
	ConversationId *any `json:"conversation_id,omitempty"`
	// RequestClass - Only requests with one of these recorded purposes. Excludes unclassified requests. Repeat the parameter to match any of several values.
	RequestClass *any `json:"request_class,omitempty"`
	// UnattributedBackground - Use `true` for `auxiliary`, `connection_check` and `title_generation` requests with neither a session ID nor a conversation ID. Use `false` to exclude them.
	UnattributedBackground *bool `json:"unattributed_background,omitempty"`
	// Model - Only requests served by these models, by slug. Repeat the parameter to match any of several values.
	Model *any `json:"model,omitempty"`
	// VirtualModelId - Only requests routed by these virtual models. Repeat the parameter to match any of several values.
	VirtualModelId *any `json:"virtual_model_id,omitempty"`
	// RuleId - Only requests routed by these virtual model rules, as `<virtual_model_id>:<rule_id>` since rule ids are only unique within a virtual model. Repeat the parameter to match any of several values.
	RuleId *any `json:"rule_id,omitempty"`
	// Provider - Only requests served by these providers, by slug. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	Provider *any `json:"provider,omitempty"`
	// ProviderConnectionId - Only requests served through these provider connections. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	ProviderConnectionId *any `json:"provider_connection_id,omitempty"`
	// Status - Only requests that ended this way. Repeat the parameter to match any of several values.
	Status *any `json:"status,omitempty"`
	// Source - Only requests from these sources: `api` for AI gateway tokens, `playground` for the dashboard playground. Repeat the parameter to match any of several values.
	Source *any `json:"source,omitempty"`
	// CacheHit - true for only requests served from the response cache, false for only requests that were not
	CacheHit *bool `json:"cache_hit,omitempty"`
	// GuardrailCheck - Only requests where this guardrail check matched, e.g. `pii`
	GuardrailCheck *string `json:"guardrail_check,omitempty"`
	// GuardrailAction - Only requests where a guardrail matched and took this action
	GuardrailAction *string `json:"guardrail_action,omitempty"`
	// Id - Only requests with one of these inference log IDs.
	Id *any `json:"id,omitempty"`
	// From - Only requests received at or after this time. Defaults to the start of log retention.
	From *time.Time `json:"from,omitempty"`
	// To - Only requests received before this time. Defaults to now.
	To *time.Time `json:"to,omitempty"`
	// RequestId - The request id the client sent in x-request-id, or an inference log's id. Every other filter is ignored when set.
	RequestId *string `json:"request_id,omitempty"`
}

// MapAiGatewayInferenceLogsListQueryFromJSON deserializes JSON data into a AiGatewayInferenceLogsListQuery.
func MapAiGatewayInferenceLogsListQueryFromJSON(data []byte) (*AiGatewayInferenceLogsListQuery, error) {
	var v AiGatewayInferenceLogsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayInferenceLogsListQueryToJSON serializes a AiGatewayInferenceLogsListQuery to JSON.
func MapAiGatewayInferenceLogsListQueryToJSON(v *AiGatewayInferenceLogsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
