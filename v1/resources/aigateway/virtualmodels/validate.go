package virtualmodels

import (
	"encoding/json"
)

// AiGatewayVirtualModelsValidateOutputErrors represents the ai gateway virtual models validate output errors type.
type AiGatewayVirtualModelsValidateOutputErrors struct {
	// Path - Where in the definition the problem is, as dot-separated keys and array indexes, e.g. `rules.0.when`. Empty when it is about the whole definition.
	Path string `json:"path"`
	// Message - Human-readable description of the problem.
	Message string `json:"message"`
}

// AiGatewayVirtualModelsValidateOutputWarnings represents the ai gateway virtual models validate output warnings type.
type AiGatewayVirtualModelsValidateOutputWarnings struct {
	// Code - `slug_shadows_model`: the slug also names a catalog model, which requests for it can no longer reach. `model_unavailable`: the instance cannot route to the model yet, e.g. because no provider connection serves it. `decision_unavailable`: no connection can run the decision model, so requests follow the decision's `onError` setting. `case_code_unavailable`: a rule reads `case_code`, which rules can’t see.
	Code string `json:"code"`
	// Message - Human-readable description of the warning.
	Message string `json:"message"`
	// Path - Where in the definition the warning is, e.g. `default.models.0.model`. `null` when it is about the slug.
	Path *string `json:"path,omitempty"`
	// Model - Slug of the model the warning is about.
	Model *string `json:"model,omitempty"`
}

// AiGatewayVirtualModelsValidateOutputModelChangesRoutesModels represents the ai gateway virtual models validate output model changes routes models type.
type AiGatewayVirtualModelsValidateOutputModelChangesRoutesModels struct {
	// Model - Slug of the model.
	Model string `json:"model"`
	// Status - `missing`: never compared for this route. `outdated`: the comparison is too old, or the conditions, baseline or settings changed since. `failed`: the latest comparison misses a threshold. `passed`: ready to go live.
	Status string `json:"status"`
	// Message - Human-readable description of the status.
	Message string `json:"message"`
	// ComparisonId - Comparison the status is based on.
	ComparisonId *string `json:"comparison_id,omitempty"`
	// FlaggedCases - How many cases of that comparison came from flagged requests. `null` without access to inference logs.
	FlaggedCases *float64 `json:"flagged_cases,omitempty"`
}

// AiGatewayVirtualModelsValidateOutputModelChangesRoutes represents the ai gateway virtual models validate output model changes routes type.
type AiGatewayVirtualModelsValidateOutputModelChangesRoutes struct {
	// RuleId - Rule this is about. `null` for the default route.
	RuleId *string `json:"rule_id,omitempty"`
	// LeavesRule - Whether this is about requests that the rule `rule_id` of the current version no longer handles, because it was removed or its conditions changed.
	LeavesRule bool `json:"leaves_rule"`
	// NextRuleId - Rule of the checked definition that handles these requests. `null` for the default route.
	NextRuleId *string `json:"next_rule_id,omitempty"`
	// BaselineRuleId - Rule this is about. `null` for the default route.
	BaselineRuleId *string `json:"baseline_rule_id,omitempty"`
	// BaselineModel - Slug of the live model that these requests go to now.
	BaselineModel string `json:"baseline_model"`
	// Models - Models of the route that need a comparison.
	Models []AiGatewayVirtualModelsValidateOutputModelChangesRoutesModels `json:"models"`
}

// AiGatewayVirtualModelsValidateOutputModelChangesTrafficChanges represents the ai gateway virtual models validate output model changes traffic changes type.
type AiGatewayVirtualModelsValidateOutputModelChangesTrafficChanges struct {
	// Code - What changed.
	Code string `json:"code"`
	// RuleId - Rule that changed. `null` for the default route and for changes to the whole definition.
	RuleId *string `json:"rule_id,omitempty"`
	// Message - Human-readable description of the change.
	Message string `json:"message"`
}

// AiGatewayVirtualModelsValidateOutputModelChanges - Comparison and routing checks for this change. Reusing the `slug` of a deleted model compares against that model. `null` when no check applies, the definition has errors or no model has had the `slug`.
type AiGatewayVirtualModelsValidateOutputModelChanges struct {
	// Required - Whether saving requires comparison evidence. A route with a minimum quality score needs at least one eligible model, even before its first request.
	Required bool `json:"required"`
	// CanBypass - Whether an administrator can supply `bypass_reason` to skip a required comparison. A pinned suite or a route with no eligible quality score prevents a bypass.
	CanBypass bool `json:"can_bypass"`
	// Routes - Routes whose requests move to a new model.
	Routes []AiGatewayVirtualModelsValidateOutputModelChangesRoutes `json:"routes"`
	// TrafficChanges - Changes that can send requests to another model. Those without an entry in `routes` need no comparison.
	TrafficChanges []AiGatewayVirtualModelsValidateOutputModelChangesTrafficChanges `json:"traffic_changes"`
}

// AiGatewayVirtualModelsValidateOutput represents the ai gateway virtual models validate output type.
type AiGatewayVirtualModelsValidateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Valid - Whether the definition has no errors. Check `model_changes` for comparison requirements before saving.
	Valid bool `json:"valid"`
	// Errors - Problems that prevent saving the definition.
	Errors []AiGatewayVirtualModelsValidateOutputErrors `json:"errors"`
	// Warnings - Things to check that would not prevent saving.
	Warnings []AiGatewayVirtualModelsValidateOutputWarnings `json:"warnings"`
	// SupportsOptimization - Whether the gateway can enforce cost and quality policies on routing targets.
	SupportsOptimization bool `json:"supports_optimization"`
	// SupportsRequestCostLimit - When `true`, the gateway enforces `max_estimated_request_cost_usd` across model attempts.
	SupportsRequestCostLimit bool `json:"supports_request_cost_limit"`
	// SupportsMetadataPrecondition - When `true`, updates can use `expected_metadata` to prevent overwriting a concurrent name or description change.
	SupportsMetadataPrecondition bool `json:"supports_metadata_precondition"`
	// CurrentVersionId - Current version of the virtual model with this `slug`. Pass it as `expected_version_id` when you save, so that you do not overwrite a newer version. `null` when `slug` is not an existing virtual model.
	CurrentVersionId *string `json:"current_version_id,omitempty"`
	// ModelChanges - Comparison and routing checks for this change. Reusing the `slug` of a deleted model compares against that model. `null` when no check applies, the definition has errors or no model has had the `slug`.
	ModelChanges *AiGatewayVirtualModelsValidateOutputModelChanges `json:"model_changes,omitempty"`
}

// MapAiGatewayVirtualModelsValidateOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelsValidateOutput.
func MapAiGatewayVirtualModelsValidateOutputFromJSON(data []byte) (*AiGatewayVirtualModelsValidateOutput, error) {
	var v AiGatewayVirtualModelsValidateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsValidateOutputToJSON serializes a AiGatewayVirtualModelsValidateOutput to JSON.
func MapAiGatewayVirtualModelsValidateOutputToJSON(v *AiGatewayVirtualModelsValidateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayVirtualModelsValidateBody represents the ai gateway virtual models validate body type.
type AiGatewayVirtualModelsValidateBody struct {
	// Definition - The definition to check, in the shape `definition` has when you create or update a virtual model.
	Definition map[string]any `json:"definition"`
	// Slug - The slug the virtual model has or will have. Pass it to also check that the definition does not route to the virtual model itself, whether the slug shadows a catalog model, and which comparisons are missing.
	Slug *string `json:"slug,omitempty"`
}

// MapAiGatewayVirtualModelsValidateBodyFromJSON deserializes JSON data into a AiGatewayVirtualModelsValidateBody.
func MapAiGatewayVirtualModelsValidateBodyFromJSON(data []byte) (*AiGatewayVirtualModelsValidateBody, error) {
	var v AiGatewayVirtualModelsValidateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsValidateBodyToJSON serializes a AiGatewayVirtualModelsValidateBody to JSON.
func MapAiGatewayVirtualModelsValidateBodyToJSON(v *AiGatewayVirtualModelsValidateBody) ([]byte, error) {
	return json.Marshal(v)
}
