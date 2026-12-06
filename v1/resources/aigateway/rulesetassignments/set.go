package rulesetassignments

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetAssignmentsSetOutputItemsRuleset - The assigned ruleset.
type AiGatewayRulesetAssignmentsSetOutputItemsRuleset struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Kind - Kind of ruleset.
	Kind string `json:"kind"`
	// Name - Ruleset name.
	Name *string `json:"name,omitempty"`
	// Priority - Position among shared rulesets.
	Priority float64 `json:"priority"`
}

// AiGatewayRulesetAssignmentsSetOutputItemsSubject - Who the ruleset is assigned to.
type AiGatewayRulesetAssignmentsSetOutputItemsSubject struct {
	// Kind - What the ruleset is assigned to.
	Kind string `json:"kind"`
	// Id - ID of the group, consumer or token.
	Id string `json:"id"`
	// Name - Name of the group, consumer or token.
	Name *string `json:"name,omitempty"`
}

// AiGatewayRulesetAssignmentsSetOutputItems represents the ai gateway ruleset assignments set output items type.
type AiGatewayRulesetAssignmentsSetOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Ruleset - The assigned ruleset.
	Ruleset AiGatewayRulesetAssignmentsSetOutputItemsRuleset `json:"ruleset"`
	// Subject - Who the ruleset is assigned to.
	Subject AiGatewayRulesetAssignmentsSetOutputItemsSubject `json:"subject"`
	// CreatedAt - When the ruleset was assigned.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayRulesetAssignmentsSetOutputPagination represents the ai gateway ruleset assignments set output pagination type.
type AiGatewayRulesetAssignmentsSetOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayRulesetAssignmentsSetOutput represents the ai gateway ruleset assignments set output type.
type AiGatewayRulesetAssignmentsSetOutput struct {
	// Object - String representing the object’s type.
	Object     string                                         `json:"object"`
	Items      []AiGatewayRulesetAssignmentsSetOutputItems    `json:"items"`
	Pagination AiGatewayRulesetAssignmentsSetOutputPagination `json:"pagination"`
}

// MapAiGatewayRulesetAssignmentsSetOutputFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsSetOutput.
func MapAiGatewayRulesetAssignmentsSetOutputFromJSON(data []byte) (*AiGatewayRulesetAssignmentsSetOutput, error) {
	var v AiGatewayRulesetAssignmentsSetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsSetOutputToJSON serializes a AiGatewayRulesetAssignmentsSetOutput to JSON.
func MapAiGatewayRulesetAssignmentsSetOutputToJSON(v *AiGatewayRulesetAssignmentsSetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetAssignmentsSetBodySubject represents the ai gateway ruleset assignments set body subject type.
type AiGatewayRulesetAssignmentsSetBodySubject struct {
	// Kind - What the ruleset is assigned to: a consumer group, a single consumer, or a single token. Assigning to a person assigns to their consumer.
	Kind string `json:"kind"`
	// Id - ID of the consumer group, consumer or token.
	Id string `json:"id"`
}

// AiGatewayRulesetAssignmentsSetBody represents the ai gateway ruleset assignments set body type.
type AiGatewayRulesetAssignmentsSetBody struct {
	Subject AiGatewayRulesetAssignmentsSetBodySubject `json:"subject"`
	// RulesetIds - IDs of the shared rulesets the subject should have.
	RulesetIds []string `json:"ruleset_ids"`
}

// MapAiGatewayRulesetAssignmentsSetBodyFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsSetBody.
func MapAiGatewayRulesetAssignmentsSetBodyFromJSON(data []byte) (*AiGatewayRulesetAssignmentsSetBody, error) {
	var v AiGatewayRulesetAssignmentsSetBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsSetBodyToJSON serializes a AiGatewayRulesetAssignmentsSetBody to JSON.
func MapAiGatewayRulesetAssignmentsSetBodyToJSON(v *AiGatewayRulesetAssignmentsSetBody) ([]byte, error) {
	return json.Marshal(v)
}
