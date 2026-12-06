package modelaccessrules

import (
	"encoding/json"
	"time"
)

// AiGatewayModelAccessRulesListOutputItemsRuleset - The ruleset this belongs to.
type AiGatewayModelAccessRulesListOutputItemsRuleset struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Kind - The global ruleset, a shared one, or the custom rules of a token or consumer.
	Kind string `json:"kind"`
	// Name - Display name. `null` for the global and custom rulesets.
	Name *string `json:"name,omitempty"`
}

// AiGatewayModelAccessRulesListOutputItemsToken - Token the rule applies to. `null` unless `scope` is `token`.
type AiGatewayModelAccessRulesListOutputItemsToken struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayModelAccessRulesListOutputItemsConsumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
type AiGatewayModelAccessRulesListOutputItemsConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayModelAccessRulesListOutputItemsTarget - The lab, model family, model or provider the rule matches.
type AiGatewayModelAccessRulesListOutputItemsTarget struct {
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug of the lab, model family, model or provider.
	Slug string `json:"slug"`
}

// AiGatewayModelAccessRulesListOutputItems represents the ai gateway model access rules list output items type.
type AiGatewayModelAccessRulesListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Scope - Who owns it: the global rules (`instance`), the custom rules of one token or consumer, or a shared ruleset.
	Scope string `json:"scope"`
	// Ruleset - The ruleset this belongs to.
	Ruleset AiGatewayModelAccessRulesListOutputItemsRuleset `json:"ruleset"`
	// Token - Token the rule applies to. `null` unless `scope` is `token`.
	Token *AiGatewayModelAccessRulesListOutputItemsToken `json:"token,omitempty"`
	// Consumer - Consumer the rule applies to. `null` unless `scope` is `consumer`, or when the consumer no longer exists.
	Consumer *AiGatewayModelAccessRulesListOutputItemsConsumer `json:"consumer,omitempty"`
	// Target - The lab, model family, model or provider the rule matches.
	Target AiGatewayModelAccessRulesListOutputItemsTarget `json:"target"`
	// Effect - Whether matching requests are allowed or blocked.
	Effect string `json:"effect"`
	// Enforced - Whether a ruleset further down the chain can override this rule. Only `block` rules can be enforced.
	Enforced bool `json:"enforced"`
	// Note - Free-form note explaining the rule. `null` when unset.
	Note *string `json:"note,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayModelAccessRulesListOutputPagination represents the ai gateway model access rules list output pagination type.
type AiGatewayModelAccessRulesListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayModelAccessRulesListOutput represents the ai gateway model access rules list output type.
type AiGatewayModelAccessRulesListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                        `json:"object"`
	Items      []AiGatewayModelAccessRulesListOutputItems    `json:"items"`
	Pagination AiGatewayModelAccessRulesListOutputPagination `json:"pagination"`
}

// MapAiGatewayModelAccessRulesListOutputFromJSON deserializes JSON data into a AiGatewayModelAccessRulesListOutput.
func MapAiGatewayModelAccessRulesListOutputFromJSON(data []byte) (*AiGatewayModelAccessRulesListOutput, error) {
	var v AiGatewayModelAccessRulesListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesListOutputToJSON serializes a AiGatewayModelAccessRulesListOutput to JSON.
func MapAiGatewayModelAccessRulesListOutputToJSON(v *AiGatewayModelAccessRulesListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessRulesListQuery represents the ai gateway model access rules list query type.
type AiGatewayModelAccessRulesListQuery struct {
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
	// Scope - Pass `instance` to only return the global rules of the instance.
	Scope *string `json:"scope,omitempty"`
	// TokenId - Only the custom rules of this token.
	TokenId *string `json:"token_id,omitempty"`
	// ConsumerId - Only the custom rules of this consumer.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetId - Only the rules of this shared ruleset.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// TargetKind - Only rules that match one of these kinds of target.
	TargetKind *any `json:"target_kind,omitempty"`
	// Effect - Only rules with one of these effects.
	Effect *any `json:"effect,omitempty"`
	// Search - Only rules whose target slug or note contains this text.
	Search *string `json:"search,omitempty"`
	// Id - Only rules with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// MapAiGatewayModelAccessRulesListQueryFromJSON deserializes JSON data into a AiGatewayModelAccessRulesListQuery.
func MapAiGatewayModelAccessRulesListQueryFromJSON(data []byte) (*AiGatewayModelAccessRulesListQuery, error) {
	var v AiGatewayModelAccessRulesListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessRulesListQueryToJSON serializes a AiGatewayModelAccessRulesListQuery to JSON.
func MapAiGatewayModelAccessRulesListQueryToJSON(v *AiGatewayModelAccessRulesListQuery) ([]byte, error) {
	return json.Marshal(v)
}
