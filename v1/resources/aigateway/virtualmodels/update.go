package virtualmodels

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecisionContext - What the decision model sees of each request
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecisionContext struct {
	// PriorTurns - How many earlier user turns the decision model sees. Null uses 3.
	PriorTurns *float64 `json:"prior_turns,omitempty"`
	// MaxChars - The most characters of conversation the decision model sees. Null uses 8000.
	MaxChars *float64 `json:"max_chars,omitempty"`
	// IncludeSystem - Whether the decision model sees the system prompt. Null means true.
	IncludeSystem *bool `json:"include_system,omitempty"`
	// IncludeToolNames - Whether the decision model sees the names of the tools in the request. Null means true.
	IncludeToolNames *bool `json:"include_tool_names,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecision - The decision model that answers the signals. Null when the virtual model has no signals.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecision struct {
	// Model - The decision model that answers the signals. self-hosted runs the model of your own self-hosted-decisions connection.
	Model string `json:"model"`
	// ConnectionId - The ID of your own provider connection the decision model runs on. Null uses the instance's default connection for the model, or else Metorial's, billed per call. self-hosted never runs on Metorial's.
	ConnectionId *string `json:"connection_id,omitempty"`
	// TimeoutMs - How long to wait for the decision model, in milliseconds. Null uses 400.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// OnError - What happens when the decision model fails or times out: default skips the rules that read signals, fail rejects the request. Null means default.
	OnError *string `json:"on_error,omitempty"`
	// Context - What the decision model sees of each request
	Context *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecisionContext `json:"context,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesModels represents the ai gateway virtual models update output current version definition rules models type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Null counts as 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOptimization represents the ai gateway virtual models update output current version definition rules optimization type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOptimization struct {
	// Priority - How the gateway ranks eligible models. Defaults to weighted.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum approved comparison score, from 0 to 100.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOverrides - Request parameters replaced when these models are used
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOverrides struct {
	// ReasoningEffort - The reasoning effort to request. Null keeps what the request asks for.
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request. Null keeps what the request asks for.
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request. Null keeps what the request asks for.
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRules represents the ai gateway virtual models update output current version definition rules type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRules struct {
	// Id - The rule's identifier, unique within the definition
	Id string `json:"id"`
	// Description - What the rule is for
	Description *string `json:"description,omitempty"`
	// When - A CEL expression that selects the rule when it evaluates to true. It can read request, metadata, token, signals and now.
	When string `json:"when"`
	// Models - The models to use, picked by weight. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models       []AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesModels      `json:"models"`
	Optimization *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters replaced when these models are used
	Overrides *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRulesOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultModels represents the ai gateway virtual models update output current version definition default models type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Null counts as 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOptimization represents the ai gateway virtual models update output current version definition default optimization type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOptimization struct {
	// Priority - How the gateway ranks eligible models. Defaults to weighted.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum approved comparison score, from 0 to 100.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOverrides - Request parameters replaced when these models are used
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOverrides struct {
	// ReasoningEffort - The reasoning effort to request. Null keeps what the request asks for.
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request. Null keeps what the request asks for.
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request. Null keeps what the request asks for.
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefault - The models used when no rule matches
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefault struct {
	// Models - The models to use, picked by weight. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models       []AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultModels      `json:"models"`
	Optimization *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters replaced when these models are used
	Overrides *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefaultOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionStickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches. Null when disabled.
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionStickiness struct {
	// MetadataKey - The request metadata entry that identifies a conversation, e.g. a session id
	MetadataKey string `json:"metadata_key"`
	// TtlSeconds - How long a conversation stays on its model, in seconds. Null uses 3600.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinition - How the virtual model picks a model for each request
type AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinition struct {
	// MaxEstimatedRequestCostUsd - Maximum estimated cost in USD across classification, model attempts, safeguard reviews and the gateway fee. `null` means no request limit.
	MaxEstimatedRequestCostUsd *float64 `json:"max_estimated_request_cost_usd,omitempty"`
	// Decision - The decision model that answers the signals. Null when the virtual model has no signals.
	Decision *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDecision `json:"decision,omitempty"`
	// Signals - Questions a decision model answers about each request, keyed by name. Rules read the answers as signals.<name>. Null when there are none.
	Signals *map[string]any `json:"signals,omitempty"`
	// Rules - Rules evaluated in order. The first one that matches picks the models.
	Rules []AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionRules `json:"rules"`
	// Default - The models used when no rule matches
	Default AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionDefault `json:"default"`
	// Stickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches. Null when disabled.
	Stickiness *AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinitionStickiness `json:"stickiness,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutputCurrentVersion represents the ai gateway virtual models update output current version type.
type AiGatewayVirtualModelsUpdateOutputCurrentVersion struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The version's unique identifier
	Id string `json:"id"`
	// Number - The version number, counting up from 1 with every change to the definition
	Number float64 `json:"number"`
	// Definition - How the virtual model picks a model for each request
	Definition AiGatewayVirtualModelsUpdateOutputCurrentVersionDefinition `json:"definition"`
	// TargetModels - The catalog slugs of every model the definition can route to
	TargetModels []string `json:"target_models"`
	// ComparisonIds - Comparisons the version went live with. Empty when it needed none or was published without one.
	ComparisonIds []string `json:"comparison_ids"`
	// ComparisonMissing - Whether a model in the version still lacks a passing comparison, because it went live without one while the instance required them. Restoring such a version needs one.
	ComparisonMissing bool `json:"comparison_missing"`
	// BypassReason - Why the version was published without a comparison it needed. `null` when it was not.
	BypassReason *string `json:"bypass_reason,omitempty"`
	// CreatedAt - When the version was created
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayVirtualModelsUpdateOutputWarnings represents the ai gateway virtual models update output warnings type.
type AiGatewayVirtualModelsUpdateOutputWarnings struct {
	// Code - slug_shadows_model: the slug also names a catalog model, which requests for it can no longer reach. model_unavailable: a suggested model was used that the instance cannot route to yet, e.g. because no provider connection serves it. case_code_unavailable: a rule reads `case_code`, which rules can’t see.
	Code string `json:"code"`
	// Message - A human-readable description of the warning
	Message string `json:"message"`
	// Parameter - The template parameter the warning is about. Null for warnings about the definition.
	Parameter *string `json:"parameter,omitempty"`
	// Model - The model the warning is about, by slug
	Model *string `json:"model,omitempty"`
}

// AiGatewayVirtualModelsUpdateOutput represents the ai gateway virtual models update output type.
type AiGatewayVirtualModelsUpdateOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The virtual model's unique identifier
	Id string `json:"id"`
	// Slug - The model name to send in AI gateway requests to use this virtual model. Unique within the instance.
	Slug string `json:"slug"`
	// Name - The virtual model's name
	Name string `json:"name"`
	// Description - What the virtual model is for
	Description    *string                                           `json:"description,omitempty"`
	CurrentVersion *AiGatewayVirtualModelsUpdateOutputCurrentVersion `json:"current_version,omitempty"`
	// Warnings - Things to check that did not prevent saving, e.g. a slug that also names a catalog model or a model the instance cannot use yet. Only returned when the virtual model is created, updated or rolled back.
	Warnings []AiGatewayVirtualModelsUpdateOutputWarnings `json:"warnings"`
	// CreatedAt - When the virtual model was created
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - When the virtual model was last changed
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt - When the virtual model was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// MapAiGatewayVirtualModelsUpdateOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelsUpdateOutput.
func MapAiGatewayVirtualModelsUpdateOutputFromJSON(data []byte) (*AiGatewayVirtualModelsUpdateOutput, error) {
	var v AiGatewayVirtualModelsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsUpdateOutputToJSON serializes a AiGatewayVirtualModelsUpdateOutput to JSON.
func MapAiGatewayVirtualModelsUpdateOutputToJSON(v *AiGatewayVirtualModelsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDecisionContext - What the decision model sees of each request
type AiGatewayVirtualModelsUpdateBodyDefinitionDecisionContext struct {
	// PriorTurns - How many earlier user turns the decision model sees. Defaults to 3.
	PriorTurns *float64 `json:"prior_turns,omitempty"`
	// MaxChars - The most characters of conversation the decision model sees. Defaults to 8000.
	MaxChars *float64 `json:"max_chars,omitempty"`
	// IncludeSystem - Whether the decision model sees the system prompt. Defaults to true.
	IncludeSystem *bool `json:"include_system,omitempty"`
	// IncludeToolNames - Whether the decision model sees the names of the tools in the request. Defaults to true.
	IncludeToolNames *bool `json:"include_tool_names,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDecision - The decision model that answers the signals. Required with signals.
type AiGatewayVirtualModelsUpdateBodyDefinitionDecision struct {
	// Model - The decision model that answers the signals. self-hosted runs the model of your own self-hosted-decisions connection.
	Model string `json:"model"`
	// ConnectionId - The ID of your own provider connection to run the decision model on. Omit to use the instance's default connection for the model, or else Metorial's, billed per call. self-hosted never runs on Metorial's.
	ConnectionId *string `json:"connection_id,omitempty"`
	// TimeoutMs - How long to wait for the decision model, in milliseconds. Defaults to 400.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// OnError - What happens when the decision model fails or times out: default (the default) skips the rules that read signals, fail rejects the request
	OnError *string `json:"on_error,omitempty"`
	// Context - What the decision model sees of each request
	Context *AiGatewayVirtualModelsUpdateBodyDefinitionDecisionContext `json:"context,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionRulesModels represents the ai gateway virtual models update body definition rules models type.
type AiGatewayVirtualModelsUpdateBodyDefinitionRulesModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionRulesOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayVirtualModelsUpdateBodyDefinitionRulesOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionRulesOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayVirtualModelsUpdateBodyDefinitionRulesOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionRules represents the ai gateway virtual models update body definition rules type.
type AiGatewayVirtualModelsUpdateBodyDefinitionRules struct {
	// Id - An identifier for the rule, in lowercase kebab-case, unique in the definition
	Id string `json:"id"`
	// Description - What the rule is for
	Description *string `json:"description,omitempty"`
	// When - A CEL expression that selects the rule when it evaluates to true. It can read request (e.g. request.input_tokens, request.has_images, request.tool_count, request.last_user_text), metadata (the x-metorial-metadata header, except case_code), token (id, consumer_ref, which is the ID of the consumer the token was created for, and metadata except case_code), signals and now.
	When string `json:"when"`
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayVirtualModelsUpdateBodyDefinitionRulesModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayVirtualModelsUpdateBodyDefinitionRulesOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayVirtualModelsUpdateBodyDefinitionRulesOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDefaultModels represents the ai gateway virtual models update body definition default models type.
type AiGatewayVirtualModelsUpdateBodyDefinitionDefaultModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionDefault - The models to use when no rule matches
type AiGatewayVirtualModelsUpdateBodyDefinitionDefault struct {
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayVirtualModelsUpdateBodyDefinitionDefaultModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayVirtualModelsUpdateBodyDefinitionDefaultOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinitionStickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
type AiGatewayVirtualModelsUpdateBodyDefinitionStickiness struct {
	// MetadataKey - The request metadata entry that identifies a conversation, e.g. a session id. Case codes (case_code) are not allowed
	MetadataKey string `json:"metadata_key"`
	// TtlSeconds - How long a conversation stays on its model, in seconds. Defaults to 3600.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyDefinition - How the virtual model picks a model for each request
type AiGatewayVirtualModelsUpdateBodyDefinition struct {
	// MaxEstimatedRequestCostUsd - Maximum estimated cost in USD across classification, model attempts, safeguard reviews and the gateway fee. Calls without an estimate are blocked. Omit for no request limit.
	MaxEstimatedRequestCostUsd *float64 `json:"max_estimated_request_cost_usd,omitempty"`
	// Decision - The decision model that answers the signals. Required with signals.
	Decision *AiGatewayVirtualModelsUpdateBodyDefinitionDecision `json:"decision,omitempty"`
	// Signals - Questions a decision model answers about each request, keyed by a name of lowercase letters, digits and underscores. Rules read the answers as signals.<name>. The decision model is only called once a rule that reads signals is reached.
	Signals *map[string]any `json:"signals,omitempty"`
	// Rules - Rules evaluated in order. The first one that matches picks the models.
	Rules []AiGatewayVirtualModelsUpdateBodyDefinitionRules `json:"rules"`
	// Default - The models to use when no rule matches
	Default AiGatewayVirtualModelsUpdateBodyDefinitionDefault `json:"default"`
	// Stickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
	Stickiness *AiGatewayVirtualModelsUpdateBodyDefinitionStickiness `json:"stickiness,omitempty"`
}

// AiGatewayVirtualModelsUpdateBodyExpectedMetadata - Pass the name and description you read, including `null` for an unset description. The update fails with HTTP 409 if either value changed.
type AiGatewayVirtualModelsUpdateBodyExpectedMetadata struct {
	// Name - Display name, from 1 to 200 characters.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
}

// AiGatewayVirtualModelsUpdateBody represents the ai gateway virtual models update body type.
type AiGatewayVirtualModelsUpdateBody struct {
	// Name - Display name, from 1 to 200 characters.
	Name *string `json:"name,omitempty"`
	// Description - What the virtual model is for. Pass null to clear it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Definition - How the virtual model picks a model for each request
	Definition *AiGatewayVirtualModelsUpdateBodyDefinition `json:"definition,omitempty"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
	// ExpectedVersionId - The ID of the version you made your change from. Fails with a 409 error when another version is current by now.
	ExpectedVersionId *string `json:"expected_version_id,omitempty"`
	// ExpectedMetadata - Pass the name and description you read, including `null` for an unset description. The update fails with HTTP 409 if either value changed.
	ExpectedMetadata *AiGatewayVirtualModelsUpdateBodyExpectedMetadata `json:"expected_metadata,omitempty"`
}

// MapAiGatewayVirtualModelsUpdateBodyFromJSON deserializes JSON data into a AiGatewayVirtualModelsUpdateBody.
func MapAiGatewayVirtualModelsUpdateBodyFromJSON(data []byte) (*AiGatewayVirtualModelsUpdateBody, error) {
	var v AiGatewayVirtualModelsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsUpdateBodyToJSON serializes a AiGatewayVirtualModelsUpdateBody to JSON.
func MapAiGatewayVirtualModelsUpdateBodyToJSON(v *AiGatewayVirtualModelsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
