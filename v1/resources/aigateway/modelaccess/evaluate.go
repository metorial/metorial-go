package modelaccess

import (
	"encoding/json"
)

// AiGatewayModelAccessEvaluateOutputModelLab - The lab behind the model.
type AiGatewayModelAccessEvaluateOutputModelLab struct {
	// Slug - Slug of the lab.
	Slug string `json:"slug"`
	// Name - Display name of the lab.
	Name string `json:"name"`
}

// AiGatewayModelAccessEvaluateOutputModel - The model the requested name resolved to.
type AiGatewayModelAccessEvaluateOutputModel struct {
	// Slug - Catalog slug of the model.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// FamilySlug - Slug of the model family. `null` when it has none.
	FamilySlug *string `json:"family_slug,omitempty"`
	// Lab - The lab behind the model.
	Lab AiGatewayModelAccessEvaluateOutputModelLab `json:"lab"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionStepsRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputModelDecisionStepsRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionStepsRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputModelDecisionStepsRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputModelDecisionStepsRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionSteps - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputModelDecisionSteps struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputModelDecisionStepsRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionDecidedBy - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputModelDecisionDecidedBy struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputModelDecisionDecidedByRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputModelDecisionBlockedBy - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputModelDecisionBlockedBy struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputModelDecisionBlockedByRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputModelDecision - How lab, family and model rules decided.
type AiGatewayModelAccessEvaluateOutputModelDecision struct {
	// Allowed - Whether the request is allowed after every ruleset.
	Allowed bool `json:"allowed"`
	// Enforced - Whether the outcome comes from an enforced rule or default.
	Enforced bool `json:"enforced"`
	// Steps - Each ruleset’s decision, in the order they apply: token, consumer, group, then global.
	Steps []AiGatewayModelAccessEvaluateOutputModelDecisionSteps `json:"steps"`
	// DecidedBy - One policy’s decision.
	DecidedBy *AiGatewayModelAccessEvaluateOutputModelDecisionDecidedBy `json:"decided_by,omitempty"`
	// BlockedBy - One policy’s decision.
	BlockedBy *AiGatewayModelAccessEvaluateOutputModelDecisionBlockedBy `json:"blocked_by,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputProvidersStepsRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputProvidersStepsRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputProvidersStepsRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputProvidersStepsRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputProvidersStepsRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputProvidersSteps - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputProvidersSteps struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputProvidersStepsRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputProvidersDecidedByRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputProvidersDecidedByRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputProvidersDecidedByRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputProvidersDecidedByRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputProvidersDecidedByRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputProvidersDecidedBy - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputProvidersDecidedBy struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputProvidersDecidedByRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputProvidersBlockedByRuleTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessEvaluateOutputProvidersBlockedByRuleTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessEvaluateOutputProvidersBlockedByRule - The rule that decided. `null` when the policy default decided.
type AiGatewayModelAccessEvaluateOutputProvidersBlockedByRule struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessEvaluateOutputProvidersBlockedByRuleTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether the rule is enforced.
	Enforced bool `json:"enforced"`
}

// AiGatewayModelAccessEvaluateOutputProvidersBlockedBy - One policy’s decision.
type AiGatewayModelAccessEvaluateOutputProvidersBlockedBy struct {
	// PolicyId - ID of the policy this step evaluated.
	PolicyId string `json:"policy_id"`
	// RulesetId - ID of the ruleset the policy belongs to.
	RulesetId string `json:"ruleset_id"`
	// Tier - Which part of the chain the ruleset applied through.
	Tier string `json:"tier"`
	// Allowed - Whether this policy allows the request. `null` when the policy has no opinion.
	Allowed *bool `json:"allowed,omitempty"`
	// Rule - The rule that decided. `null` when the policy default decided.
	Rule *AiGatewayModelAccessEvaluateOutputProvidersBlockedByRule `json:"rule,omitempty"`
	// Default - The policy default that applies when no rule matches.
	Default *string `json:"default,omitempty"`
}

// AiGatewayModelAccessEvaluateOutputProviders represents the ai gateway model access evaluate output providers type.
type AiGatewayModelAccessEvaluateOutputProviders struct {
	// Slug - Slug of the provider.
	Slug string `json:"slug"`
	// Name - Display name of the provider.
	Name string `json:"name"`
	// Allowed - Whether the request is allowed after every ruleset.
	Allowed bool `json:"allowed"`
	// Enforced - Whether the outcome comes from an enforced rule or default.
	Enforced bool `json:"enforced"`
	// Steps - Each ruleset’s decision, in the order they apply: token, consumer, group, then global.
	Steps []AiGatewayModelAccessEvaluateOutputProvidersSteps `json:"steps"`
	// DecidedBy - One policy’s decision.
	DecidedBy *AiGatewayModelAccessEvaluateOutputProvidersDecidedBy `json:"decided_by,omitempty"`
	// BlockedBy - One policy’s decision.
	BlockedBy *AiGatewayModelAccessEvaluateOutputProvidersBlockedBy `json:"blocked_by,omitempty"`
}

// AiGatewayModelAccessEvaluateOutput represents the ai gateway model access evaluate output type.
type AiGatewayModelAccessEvaluateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Model - The model the requested name resolved to.
	Model AiGatewayModelAccessEvaluateOutputModel `json:"model"`
	// Allowed - Whether a request could be served: the model is allowed and at least one of its providers is.
	Allowed bool `json:"allowed"`
	// ModelDecision - How lab, family and model rules decided.
	ModelDecision AiGatewayModelAccessEvaluateOutputModelDecision `json:"model_decision"`
	// Providers - How provider rules decided, for every provider that offers the model.
	Providers []AiGatewayModelAccessEvaluateOutputProviders `json:"providers"`
}

// MapAiGatewayModelAccessEvaluateOutputFromJSON deserializes JSON data into a AiGatewayModelAccessEvaluateOutput.
func MapAiGatewayModelAccessEvaluateOutputFromJSON(data []byte) (*AiGatewayModelAccessEvaluateOutput, error) {
	var v AiGatewayModelAccessEvaluateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessEvaluateOutputToJSON serializes a AiGatewayModelAccessEvaluateOutput to JSON.
func MapAiGatewayModelAccessEvaluateOutputToJSON(v *AiGatewayModelAccessEvaluateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessEvaluateQuery represents the ai gateway model access evaluate query type.
type AiGatewayModelAccessEvaluateQuery struct {
	// TokenId - Token to evaluate.
	TokenId string `json:"token_id"`
	// Model - Model name as a request would send it.
	Model string `json:"model"`
}

// MapAiGatewayModelAccessEvaluateQueryFromJSON deserializes JSON data into a AiGatewayModelAccessEvaluateQuery.
func MapAiGatewayModelAccessEvaluateQueryFromJSON(data []byte) (*AiGatewayModelAccessEvaluateQuery, error) {
	var v AiGatewayModelAccessEvaluateQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessEvaluateQueryToJSON serializes a AiGatewayModelAccessEvaluateQuery to JSON.
func MapAiGatewayModelAccessEvaluateQueryToJSON(v *AiGatewayModelAccessEvaluateQuery) ([]byte, error) {
	return json.Marshal(v)
}
