package sessions

import (
	"encoding/json"
	"time"
)

// AiGatewayPlaygroundSessionsCreateOutputDialects represents the ai gateway playground sessions create output dialects type.
type AiGatewayPlaygroundSessionsCreateOutputDialects struct {
	// Dialect - The API format
	Dialect string `json:"dialect"`
	// Path - The path to append to inference_url
	Path string `json:"path"`
}

// AiGatewayPlaygroundSessionsCreateOutput represents the ai gateway playground sessions create output type.
type AiGatewayPlaygroundSessionsCreateOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Token - A short-lived AI gateway token to send playground requests with, as a bearer token. It is not listed with your tokens, has no limits of its own, and requests made with it are billed and logged with source `playground`.
	Token string `json:"token"`
	// ExpiresAt - When the token stops working, 15 minutes after it was created
	ExpiresAt time.Time `json:"expires_at"`
	// InferenceUrl - The base URL of the inference API to send requests to
	InferenceUrl string `json:"inference_url"`
	// Dialects - The API formats the inference API accepts and where to send each
	Dialects []AiGatewayPlaygroundSessionsCreateOutputDialects `json:"dialects"`
	// CreatedAt - When the session was created
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayPlaygroundSessionsCreateOutputFromJSON deserializes JSON data into a AiGatewayPlaygroundSessionsCreateOutput.
func MapAiGatewayPlaygroundSessionsCreateOutputFromJSON(data []byte) (*AiGatewayPlaygroundSessionsCreateOutput, error) {
	var v AiGatewayPlaygroundSessionsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayPlaygroundSessionsCreateOutputToJSON serializes a AiGatewayPlaygroundSessionsCreateOutput to JSON.
func MapAiGatewayPlaygroundSessionsCreateOutputToJSON(v *AiGatewayPlaygroundSessionsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecisionContext - What the decision model sees of each request
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecisionContext struct {
	// PriorTurns - How many earlier user turns the decision model sees. Defaults to 3.
	PriorTurns *float64 `json:"prior_turns,omitempty"`
	// MaxChars - The most characters of conversation the decision model sees. Defaults to 8000.
	MaxChars *float64 `json:"max_chars,omitempty"`
	// IncludeSystem - Whether the decision model sees the system prompt. Defaults to true.
	IncludeSystem *bool `json:"include_system,omitempty"`
	// IncludeToolNames - Whether the decision model sees the names of the tools in the request. Defaults to true.
	IncludeToolNames *bool `json:"include_tool_names,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecision - The decision model that answers the signals. Required with signals.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecision struct {
	// Model - The decision model that answers the signals. self-hosted runs the model of your own self-hosted-decisions connection.
	Model string `json:"model"`
	// ConnectionId - The ID of your own provider connection to run the decision model on. Omit to use the instance's default connection for the model, or else Metorial's, billed per call. self-hosted never runs on Metorial's.
	ConnectionId *string `json:"connection_id,omitempty"`
	// TimeoutMs - How long to wait for the decision model, in milliseconds. Defaults to 400.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// OnError - What happens when the decision model fails or times out: default (the default) skips the rules that read signals, fail rejects the request
	OnError *string `json:"on_error,omitempty"`
	// Context - What the decision model sees of each request
	Context *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecisionContext `json:"context,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesModels represents the ai gateway playground sessions create body draft definition rules models type.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRules represents the ai gateway playground sessions create body draft definition rules type.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRules struct {
	// Id - An identifier for the rule, in lowercase kebab-case, unique in the definition
	Id string `json:"id"`
	// Description - What the rule is for
	Description *string `json:"description,omitempty"`
	// When - A CEL expression that selects the rule when it evaluates to true. It can read request (e.g. request.input_tokens, request.has_images, request.tool_count, request.last_user_text), metadata (the x-metorial-metadata header, except case_code), token (id, consumer_ref, which is the ID of the consumer the token was created for, and metadata except case_code), signals and now.
	When string `json:"when"`
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRulesOverrides `json:"overrides,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultModels represents the ai gateway playground sessions create body draft definition default models type.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefault - The models to use when no rule matches
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefault struct {
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefaultOverrides `json:"overrides,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionStickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionStickiness struct {
	// MetadataKey - The request metadata entry that identifies a conversation, e.g. a session id. Case codes (case_code) are not allowed
	MetadataKey string `json:"metadata_key"`
	// TtlSeconds - How long a conversation stays on its model, in seconds. Defaults to 3600.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBodyDraftDefinition - Route the virtual model with this unsaved definition. Needs virtual_model_id and takes precedence over version_id.
type AiGatewayPlaygroundSessionsCreateBodyDraftDefinition struct {
	// MaxEstimatedRequestCostUsd - Maximum estimated cost in USD across classification, model attempts, safeguard reviews and the gateway fee. Calls without an estimate are blocked. Omit for no request limit.
	MaxEstimatedRequestCostUsd *float64 `json:"max_estimated_request_cost_usd,omitempty"`
	// Decision - The decision model that answers the signals. Required with signals.
	Decision *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDecision `json:"decision,omitempty"`
	// Signals - Questions a decision model answers about each request, keyed by a name of lowercase letters, digits and underscores. Rules read the answers as signals.<name>. The decision model is only called once a rule that reads signals is reached.
	Signals *map[string]any `json:"signals,omitempty"`
	// Rules - Rules evaluated in order. The first one that matches picks the models.
	Rules []AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionRules `json:"rules"`
	// Default - The models to use when no rule matches
	Default AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionDefault `json:"default"`
	// Stickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
	Stickiness *AiGatewayPlaygroundSessionsCreateBodyDraftDefinitionStickiness `json:"stickiness,omitempty"`
}

// AiGatewayPlaygroundSessionsCreateBody represents the ai gateway playground sessions create body type.
type AiGatewayPlaygroundSessionsCreateBody struct {
	// VirtualModelId - A virtual model whose requests should use the session's version, draft or forced signals. Requests for other models are routed as usual.
	VirtualModelId *string `json:"virtual_model_id,omitempty"`
	// VersionId - Route the virtual model with this version instead of its current one. Needs virtual_model_id.
	VersionId *string `json:"version_id,omitempty"`
	// DraftDefinition - Route the virtual model with this unsaved definition. Needs virtual_model_id and takes precedence over version_id.
	DraftDefinition *AiGatewayPlaygroundSessionsCreateBodyDraftDefinition `json:"draft_definition,omitempty"`
	// ForcedSignals - Signal values to use instead of asking the decision model, keyed by signal name, e.g. to see where `complexity` at its highest level routes. The decision model is not called when every signal is forced. Unknown signals, wrong types and unknown options or levels are rejected.
	ForcedSignals *map[string]any `json:"forced_signals,omitempty"`
	// Metadata - Request metadata to add to every request of the session, e.g. a stickiness key. Metadata sent with a request takes precedence.
	Metadata *map[string]string `json:"metadata,omitempty"`
}

// MapAiGatewayPlaygroundSessionsCreateBodyFromJSON deserializes JSON data into a AiGatewayPlaygroundSessionsCreateBody.
func MapAiGatewayPlaygroundSessionsCreateBodyFromJSON(data []byte) (*AiGatewayPlaygroundSessionsCreateBody, error) {
	var v AiGatewayPlaygroundSessionsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayPlaygroundSessionsCreateBodyToJSON serializes a AiGatewayPlaygroundSessionsCreateBody to JSON.
func MapAiGatewayPlaygroundSessionsCreateBodyToJSON(v *AiGatewayPlaygroundSessionsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
