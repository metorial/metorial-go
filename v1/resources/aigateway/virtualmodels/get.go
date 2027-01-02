package virtualmodels

import (
	"encoding/json"
	"time"
)

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecisionContext - What the decision model sees of each request
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecisionContext struct {
	// PriorTurns - How many earlier user turns the decision model sees. Null uses 3.
	PriorTurns *float64 `json:"prior_turns,omitempty"`
	// MaxChars - The most characters of conversation the decision model sees. Null uses 8000.
	MaxChars *float64 `json:"max_chars,omitempty"`
	// IncludeSystem - Whether the decision model sees the system prompt. Null means true.
	IncludeSystem *bool `json:"include_system,omitempty"`
	// IncludeToolNames - Whether the decision model sees the names of the tools in the request. Null means true.
	IncludeToolNames *bool `json:"include_tool_names,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecision - The decision model that answers the signals. Null when the virtual model has no signals.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecision struct {
	// Model - The decision model that answers the signals. self-hosted runs the model of your own self-hosted-decisions connection.
	Model string `json:"model"`
	// ConnectionId - The ID of your own provider connection the decision model runs on. Null uses the instance's default connection for the model, or else Metorial's, billed per call. self-hosted never runs on Metorial's.
	ConnectionId *string `json:"connection_id,omitempty"`
	// TimeoutMs - How long to wait for the decision model, in milliseconds. Null uses 400.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// OnError - What happens when the decision model fails or times out: default skips the rules that read signals, fail rejects the request. Null means default.
	OnError *string `json:"on_error,omitempty"`
	// Context - What the decision model sees of each request
	Context *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecisionContext `json:"context,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesModels represents the ai gateway virtual models get output current version definition rules models type.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Null counts as 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOptimization represents the ai gateway virtual models get output current version definition rules optimization type.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOptimization struct {
	// Priority - How the gateway ranks eligible models. Defaults to weighted.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum approved comparison score, from 0 to 100.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOverrides - Request parameters replaced when these models are used
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOverrides struct {
	// ReasoningEffort - The reasoning effort to request. Null keeps what the request asks for.
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request. Null keeps what the request asks for.
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request. Null keeps what the request asks for.
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRules represents the ai gateway virtual models get output current version definition rules type.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRules struct {
	// Id - The rule's identifier, unique within the definition
	Id string `json:"id"`
	// Description - What the rule is for
	Description *string `json:"description,omitempty"`
	// When - A CEL expression that selects the rule when it evaluates to true. It can read request, metadata, token, signals and now.
	When string `json:"when"`
	// Models - The models to use, picked by weight. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models       []AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesModels      `json:"models"`
	Optimization *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters replaced when these models are used
	Overrides *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRulesOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultModels represents the ai gateway virtual models get output current version definition default models type.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Null counts as 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOptimization represents the ai gateway virtual models get output current version definition default optimization type.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOptimization struct {
	// Priority - How the gateway ranks eligible models. Defaults to weighted.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum approved comparison score, from 0 to 100.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOverrides - Request parameters replaced when these models are used
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOverrides struct {
	// ReasoningEffort - The reasoning effort to request. Null keeps what the request asks for.
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request. Null keeps what the request asks for.
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request. Null keeps what the request asks for.
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefault - The models used when no rule matches
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefault struct {
	// Models - The models to use, picked by weight. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models       []AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultModels      `json:"models"`
	Optimization *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters replaced when these models are used
	Overrides *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefaultOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionStickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches. Null when disabled.
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionStickiness struct {
	// MetadataKey - The request metadata entry that identifies a conversation, e.g. a session id
	MetadataKey string `json:"metadata_key"`
	// TtlSeconds - How long a conversation stays on its model, in seconds. Null uses 3600.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersionDefinition - How the virtual model picks a model for each request
type AiGatewayVirtualModelsGetOutputCurrentVersionDefinition struct {
	// MaxEstimatedRequestCostUsd - Maximum estimated cost in USD across classification, model attempts, safeguard reviews and the gateway fee. `null` means no request limit.
	MaxEstimatedRequestCostUsd *float64 `json:"max_estimated_request_cost_usd,omitempty"`
	// Decision - The decision model that answers the signals. Null when the virtual model has no signals.
	Decision *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDecision `json:"decision,omitempty"`
	// Signals - Questions a decision model answers about each request, keyed by name. Rules read the answers as signals.<name>. Null when there are none.
	Signals *map[string]any `json:"signals,omitempty"`
	// Rules - Rules evaluated in order. The first one that matches picks the models.
	Rules []AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionRules `json:"rules"`
	// Default - The models used when no rule matches
	Default AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionDefault `json:"default"`
	// Stickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches. Null when disabled.
	Stickiness *AiGatewayVirtualModelsGetOutputCurrentVersionDefinitionStickiness `json:"stickiness,omitempty"`
}

// AiGatewayVirtualModelsGetOutputCurrentVersion represents the ai gateway virtual models get output current version type.
type AiGatewayVirtualModelsGetOutputCurrentVersion struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The version's unique identifier
	Id string `json:"id"`
	// Number - The version number, counting up from 1 with every change to the definition
	Number float64 `json:"number"`
	// Definition - How the virtual model picks a model for each request
	Definition AiGatewayVirtualModelsGetOutputCurrentVersionDefinition `json:"definition"`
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

// AiGatewayVirtualModelsGetOutputWarnings represents the ai gateway virtual models get output warnings type.
type AiGatewayVirtualModelsGetOutputWarnings struct {
	// Code - slug_shadows_model: the slug also names a catalog model, which requests for it can no longer reach. model_unavailable: a suggested model was used that the instance cannot route to yet, e.g. because no provider connection serves it. case_code_unavailable: a rule reads `case_code`, which rules can’t see.
	Code string `json:"code"`
	// Message - A human-readable description of the warning
	Message string `json:"message"`
	// Parameter - The template parameter the warning is about. Null for warnings about the definition.
	Parameter *string `json:"parameter,omitempty"`
	// Model - The model the warning is about, by slug
	Model *string `json:"model,omitempty"`
}

// AiGatewayVirtualModelsGetOutput represents the ai gateway virtual models get output type.
type AiGatewayVirtualModelsGetOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The virtual model's unique identifier
	Id string `json:"id"`
	// Slug - The model name to send in AI gateway requests to use this virtual model. Unique within the instance.
	Slug string `json:"slug"`
	// Name - The virtual model's name
	Name string `json:"name"`
	// Description - What the virtual model is for
	Description    *string                                        `json:"description,omitempty"`
	CurrentVersion *AiGatewayVirtualModelsGetOutputCurrentVersion `json:"current_version,omitempty"`
	// Warnings - Things to check that did not prevent saving, e.g. a slug that also names a catalog model or a model the instance cannot use yet. Only returned when the virtual model is created, updated or rolled back.
	Warnings []AiGatewayVirtualModelsGetOutputWarnings `json:"warnings"`
	// CreatedAt - When the virtual model was created
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - When the virtual model was last changed
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt - When the virtual model was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// MapAiGatewayVirtualModelsGetOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelsGetOutput.
func MapAiGatewayVirtualModelsGetOutputFromJSON(data []byte) (*AiGatewayVirtualModelsGetOutput, error) {
	var v AiGatewayVirtualModelsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsGetOutputToJSON serializes a AiGatewayVirtualModelsGetOutput to JSON.
func MapAiGatewayVirtualModelsGetOutputToJSON(v *AiGatewayVirtualModelsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
