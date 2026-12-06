package rulesetassignments

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetAssignmentsListOutputItemsRuleset - The assigned ruleset.
type AiGatewayRulesetAssignmentsListOutputItemsRuleset struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Kind - Kind of ruleset.
	Kind string `json:"kind"`
	// Name - Ruleset name.
	Name *string `json:"name,omitempty"`
	// Priority - Position among shared rulesets.
	Priority float64 `json:"priority"`
}

// AiGatewayRulesetAssignmentsListOutputItemsSubject - Who the ruleset is assigned to.
type AiGatewayRulesetAssignmentsListOutputItemsSubject struct {
	// Kind - What the ruleset is assigned to.
	Kind string `json:"kind"`
	// Id - ID of the group, consumer or token.
	Id string `json:"id"`
	// Name - Name of the group, consumer or token.
	Name *string `json:"name,omitempty"`
}

// AiGatewayRulesetAssignmentsListOutputItems represents the ai gateway ruleset assignments list output items type.
type AiGatewayRulesetAssignmentsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Ruleset - The assigned ruleset.
	Ruleset AiGatewayRulesetAssignmentsListOutputItemsRuleset `json:"ruleset"`
	// Subject - Who the ruleset is assigned to.
	Subject AiGatewayRulesetAssignmentsListOutputItemsSubject `json:"subject"`
	// CreatedAt - When the ruleset was assigned.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayRulesetAssignmentsListOutputPagination represents the ai gateway ruleset assignments list output pagination type.
type AiGatewayRulesetAssignmentsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayRulesetAssignmentsListOutput represents the ai gateway ruleset assignments list output type.
type AiGatewayRulesetAssignmentsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                          `json:"object"`
	Items      []AiGatewayRulesetAssignmentsListOutputItems    `json:"items"`
	Pagination AiGatewayRulesetAssignmentsListOutputPagination `json:"pagination"`
}

// MapAiGatewayRulesetAssignmentsListOutputFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsListOutput.
func MapAiGatewayRulesetAssignmentsListOutputFromJSON(data []byte) (*AiGatewayRulesetAssignmentsListOutput, error) {
	var v AiGatewayRulesetAssignmentsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsListOutputToJSON serializes a AiGatewayRulesetAssignmentsListOutput to JSON.
func MapAiGatewayRulesetAssignmentsListOutputToJSON(v *AiGatewayRulesetAssignmentsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetAssignmentsListQuery represents the ai gateway ruleset assignments list query type.
type AiGatewayRulesetAssignmentsListQuery struct {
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
	// RulesetId - Only assignments of this ruleset.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// SubjectKind - What the ruleset is assigned to: a consumer group, a single consumer, or a single token. Assigning to a person assigns to their consumer.
	SubjectKind *string `json:"subject_kind,omitempty"`
	// SubjectId - Only assignments to this group, consumer or token.
	SubjectId *string `json:"subject_id,omitempty"`
}

// MapAiGatewayRulesetAssignmentsListQueryFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsListQuery.
func MapAiGatewayRulesetAssignmentsListQueryFromJSON(data []byte) (*AiGatewayRulesetAssignmentsListQuery, error) {
	var v AiGatewayRulesetAssignmentsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsListQueryToJSON serializes a AiGatewayRulesetAssignmentsListQuery to JSON.
func MapAiGatewayRulesetAssignmentsListQueryToJSON(v *AiGatewayRulesetAssignmentsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
