package comparisons

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayVirtualModelsComparisonsCreateOutputModels represents the ai gateway virtual models comparisons create output models type.
type AiGatewayVirtualModelsComparisonsCreateOutputModels struct {
	// Model - Slug of the model.
	Model string `json:"model"`
	// CompletedCases - How many cases the model answered.
	CompletedCases float64 `json:"completed_cases"`
	// Quality - Average score over all cases, from 0 to 100. `null` when the model did not answer every case.
	Quality *float64 `json:"quality,omitempty"`
	// ExactScores - Scores submitted as an exact match with an expected answer.
	ExactScores float64 `json:"exact_scores"`
	// PersonScores - Scores submitted as the judgement of a person.
	PersonScores float64 `json:"person_scores"`
	// CostUsd - Cost of the answers in USD, read from the inference logs. `null` when the price of an answer is not known, for example for a model you host.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// P95Ms - 95th percentile latency in milliseconds, read from the inference logs. `null` when there are no answers.
	P95Ms *float64 `json:"p95_ms,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateOutputResults represents the ai gateway virtual models comparisons create output results type.
type AiGatewayVirtualModelsComparisonsCreateOutputResults struct {
	// Case - Index of the case, counting from 0.
	Case float64 `json:"case"`
	// Model - Slug of the model.
	Model string `json:"model"`
	// RequestId - Inference log of the answer. `null` without access to inference logs or when the model did not answer the case.
	RequestId *string `json:"request_id,omitempty"`
	// Score - Submitted score of the answer, from 0 to 100.
	Score *float64 `json:"score,omitempty"`
	// ScoreSource - How the answer was scored.
	ScoreSource *string `json:"score_source,omitempty"`
	// CostUsd - Cost of the answer in USD. `null` when its price is not known.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// LatencyMs - How long the answer took, in milliseconds.
	LatencyMs *float64 `json:"latency_ms,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateOutput represents the ai gateway virtual models comparisons create output type.
type AiGatewayVirtualModelsComparisonsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique identifier for the comparison.
	Id string `json:"id"`
	// RuleId - Rule this is about. `null` for the default route.
	RuleId *string `json:"rule_id,omitempty"`
	// Condition - Expression of the rule when it was compared. `null` for the default route.
	Condition *string `json:"condition,omitempty"`
	// SuiteKey - Key of the approved cases, used to require this suite for future comparisons. Older comparisons without verified requests return `null`.
	SuiteKey *string `json:"suite_key,omitempty"`
	// BaselineModel - Slug of the model the others were compared with.
	BaselineModel string `json:"baseline_model"`
	// CaseCount - How many cases were compared.
	CaseCount float64 `json:"case_count"`
	// ImportedCases - How many cases were submitted with the logged request they come from.
	ImportedCases float64 `json:"imported_cases"`
	// FlaggedCases - How many cases came from requests that their authors had flagged when the comparison was saved. `null` without access to inference logs.
	FlaggedCases *float64 `json:"flagged_cases,omitempty"`
	// Models - Result per model, starting with the baseline.
	Models []AiGatewayVirtualModelsComparisonsCreateOutputModels `json:"models"`
	// Results - Result of every case and model, without prompts or answers. `null` in lists.
	Results *[]AiGatewayVirtualModelsComparisonsCreateOutputResults `json:"results,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayVirtualModelsComparisonsCreateOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelsComparisonsCreateOutput.
func MapAiGatewayVirtualModelsComparisonsCreateOutputFromJSON(data []byte) (*AiGatewayVirtualModelsComparisonsCreateOutput, error) {
	var v AiGatewayVirtualModelsComparisonsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsComparisonsCreateOutputToJSON serializes a AiGatewayVirtualModelsComparisonsCreateOutput to JSON.
func MapAiGatewayVirtualModelsComparisonsCreateOutputToJSON(v *AiGatewayVirtualModelsComparisonsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecisionContext - What the decision model sees of each request
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecisionContext struct {
	// PriorTurns - How many earlier user turns the decision model sees. Defaults to 3.
	PriorTurns *float64 `json:"prior_turns,omitempty"`
	// MaxChars - The most characters of conversation the decision model sees. Defaults to 8000.
	MaxChars *float64 `json:"max_chars,omitempty"`
	// IncludeSystem - Whether the decision model sees the system prompt. Defaults to true.
	IncludeSystem *bool `json:"include_system,omitempty"`
	// IncludeToolNames - Whether the decision model sees the names of the tools in the request. Defaults to true.
	IncludeToolNames *bool `json:"include_tool_names,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecision - The decision model that answers the signals. Required with signals.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecision struct {
	// Model - The decision model that answers the signals. self-hosted runs the model of your own self-hosted-decisions connection.
	Model string `json:"model"`
	// ConnectionId - The ID of your own provider connection to run the decision model on. Omit to use the instance's default connection for the model, or else Metorial's, billed per call. self-hosted never runs on Metorial's.
	ConnectionId *string `json:"connection_id,omitempty"`
	// TimeoutMs - How long to wait for the decision model, in milliseconds. Defaults to 400.
	TimeoutMs *float64 `json:"timeout_ms,omitempty"`
	// OnError - What happens when the decision model fails or times out: default (the default) skips the rules that read signals, fail rejects the request
	OnError *string `json:"on_error,omitempty"`
	// Context - What the decision model sees of each request
	Context *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecisionContext `json:"context,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesModels represents the ai gateway virtual models comparisons create body definition rules models type.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRules represents the ai gateway virtual models comparisons create body definition rules type.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRules struct {
	// Id - An identifier for the rule, in lowercase kebab-case, unique in the definition
	Id string `json:"id"`
	// Description - What the rule is for
	Description *string `json:"description,omitempty"`
	// When - A CEL expression that selects the rule when it evaluates to true. It can read request (e.g. request.input_tokens, request.has_images, request.tool_count, request.last_user_text), metadata (the x-metorial-metadata header, except case_code), token (id, consumer_ref, which is the ID of the consumer the token was created for, and metadata except case_code), signals and now.
	When string `json:"when"`
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRulesOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultModels represents the ai gateway virtual models comparisons create body definition default models type.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultModels struct {
	// Model - The model, by catalog slug or name, or pinned to a provider as <provider>:<vendor model id>. Cannot be another virtual model.
	Model string `json:"model"`
	// Weight - The relative share of requests this model receives among the listed models. Defaults to 1.
	Weight *float64 `json:"weight,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOptimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOptimization struct {
	// Priority - How to select among eligible models. Defaults to weighted. Lowest cost and highest quality use weights to break ties.
	Priority *string `json:"priority,omitempty"`
	// MaxEstimatedCostUsd - Maximum estimated cost in USD per attempt, based on uncached input and the output token limit. Models without an estimate are skipped.
	MaxEstimatedCostUsd *float64 `json:"max_estimated_cost_usd,omitempty"`
	// MinQuality - Minimum quality score from an approved comparison, from 0 to 100. Models without a current score are skipped.
	MinQuality *float64 `json:"min_quality,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOverrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOverrides struct {
	// ReasoningEffort - The reasoning effort to request
	ReasoningEffort *string `json:"reasoning_effort,omitempty"`
	// MaxOutputTokens - The output token limit to request
	MaxOutputTokens *float64 `json:"max_output_tokens,omitempty"`
	// Temperature - The temperature to request
	Temperature *float64 `json:"temperature,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefault - The models to use when no rule matches
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefault struct {
	// Models - The models to use, picked by weight unless a routing priority is set. Models that cannot handle a request (images, tools, context size) are skipped and the rest serve as fallbacks.
	Models []AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultModels `json:"models"`
	// Optimization - How to rank models and limit the cost or quality of each attempt. Active optimization disables stickiness and response caching for this virtual model.
	Optimization *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOptimization `json:"optimization,omitempty"`
	// Overrides - Request parameters to replace when these models are used. Omitted ones keep the request's values.
	Overrides *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefaultOverrides `json:"overrides,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinitionStickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
type AiGatewayVirtualModelsComparisonsCreateBodyDefinitionStickiness struct {
	// MetadataKey - The request metadata entry that identifies a conversation, e.g. a session id. Case codes (case_code) are not allowed
	MetadataKey string `json:"metadata_key"`
	// TtlSeconds - How long a conversation stays on its model, in seconds. Defaults to 3600.
	TtlSeconds *float64 `json:"ttl_seconds,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyDefinition - How the virtual model picks a model for each request
type AiGatewayVirtualModelsComparisonsCreateBodyDefinition struct {
	// MaxEstimatedRequestCostUsd - Maximum estimated cost in USD across classification, model attempts, safeguard reviews and the gateway fee. Calls without an estimate are blocked. Omit for no request limit.
	MaxEstimatedRequestCostUsd *float64 `json:"max_estimated_request_cost_usd,omitempty"`
	// Decision - The decision model that answers the signals. Required with signals.
	Decision *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDecision `json:"decision,omitempty"`
	// Signals - Questions a decision model answers about each request, keyed by a name of lowercase letters, digits and underscores. Rules read the answers as signals.<name>. The decision model is only called once a rule that reads signals is reached.
	Signals *map[string]any `json:"signals,omitempty"`
	// Rules - Rules evaluated in order. The first one that matches picks the models.
	Rules []AiGatewayVirtualModelsComparisonsCreateBodyDefinitionRules `json:"rules"`
	// Default - The models to use when no rule matches
	Default AiGatewayVirtualModelsComparisonsCreateBodyDefinitionDefault `json:"default"`
	// Stickiness - Keeps every request of a conversation on the model its first request was routed to, which preserves prompt caches
	Stickiness *AiGatewayVirtualModelsComparisonsCreateBodyDefinitionStickiness `json:"stickiness,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBodyResults represents the ai gateway virtual models comparisons create body results type.
type AiGatewayVirtualModelsComparisonsCreateBodyResults struct {
	// Case - Index of the case, counting from 0.
	Case float64 `json:"case"`
	// Model - Slug of the model that answered.
	Model string `json:"model"`
	// RequestId - Inference log of the answer. `null` when the model did not answer the case.
	RequestId *string `json:"request_id,omitempty"`
	// Score - Quality of the answer, from 0 to 100. Required with `request_id`.
	Score *float64 `json:"score,omitempty"`
	// ScoreSource - How the answer was scored. `exact` is 100 for a match with the expected answer and 0 otherwise. `person` is the judgement of a person.
	ScoreSource *string `json:"score_source,omitempty"`
}

// AiGatewayVirtualModelsComparisonsCreateBody represents the ai gateway virtual models comparisons create body type.
type AiGatewayVirtualModelsComparisonsCreateBody struct {
	// Definition - How the virtual model picks a model for each request
	Definition AiGatewayVirtualModelsComparisonsCreateBodyDefinition `json:"definition"`
	// RuleId - Rule that was compared. `null` for the default route.
	RuleId *string `json:"rule_id,omitempty"`
	// LeavesRule - Set to `true` to compare the requests that `rule_id` handles in the current version and `definition` no longer sends to it, for example because the rule is removed. Defaults to `false`.
	LeavesRule *bool `json:"leaves_rule,omitempty"`
	// NextRuleId - Destination rule for requests leaving a live rule. Use `null` for the default route. Required when more than one destination takes over.
	NextRuleId *nullable.Nullable[string] `json:"next_rule_id,omitempty"`
	// BaseVersionId - Live virtual model version used to run the comparison. A newer version requires a fresh comparison.
	BaseVersionId *string `json:"base_version_id,omitempty"`
	// BaselineModel - Slug of the model the others are compared with.
	BaselineModel string `json:"baseline_model"`
	// CandidateModels - Models that were compared with the baseline, at most 3.
	CandidateModels []string `json:"candidate_models"`
	// CaseCount - How many cases were compared, from 1 to 500.
	CaseCount float64 `json:"case_count"`
	// Results - One result per case and model. The baseline needs an answer for every case.
	Results []AiGatewayVirtualModelsComparisonsCreateBodyResults `json:"results"`
	// SourceRequestIds - Where each case comes from, one entry per case in order. A comparison is refused when more than half of its cases are flagged requests. Like the scores, this is recorded as submitted.
	SourceRequestIds *[]*string `json:"source_request_ids,omitempty"`
}

// MapAiGatewayVirtualModelsComparisonsCreateBodyFromJSON deserializes JSON data into a AiGatewayVirtualModelsComparisonsCreateBody.
func MapAiGatewayVirtualModelsComparisonsCreateBodyFromJSON(data []byte) (*AiGatewayVirtualModelsComparisonsCreateBody, error) {
	var v AiGatewayVirtualModelsComparisonsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsComparisonsCreateBodyToJSON serializes a AiGatewayVirtualModelsComparisonsCreateBody to JSON.
func MapAiGatewayVirtualModelsComparisonsCreateBodyToJSON(v *AiGatewayVirtualModelsComparisonsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
