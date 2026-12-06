package rulesetassignments

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetAssignmentsUnassignOutputItemsRuleset - The assigned ruleset.
type AiGatewayRulesetAssignmentsUnassignOutputItemsRuleset struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Kind - Kind of ruleset.
	Kind string `json:"kind"`
	// Name - Ruleset name.
	Name *string `json:"name,omitempty"`
	// Priority - Position among shared rulesets.
	Priority float64 `json:"priority"`
}

// AiGatewayRulesetAssignmentsUnassignOutputItemsSubject - Who the ruleset is assigned to.
type AiGatewayRulesetAssignmentsUnassignOutputItemsSubject struct {
	// Kind - What the ruleset is assigned to.
	Kind string `json:"kind"`
	// Id - ID of the group, consumer or token.
	Id string `json:"id"`
	// Name - Name of the group, consumer or token.
	Name *string `json:"name,omitempty"`
}

// AiGatewayRulesetAssignmentsUnassignOutputItems represents the ai gateway ruleset assignments unassign output items type.
type AiGatewayRulesetAssignmentsUnassignOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Ruleset - The assigned ruleset.
	Ruleset AiGatewayRulesetAssignmentsUnassignOutputItemsRuleset `json:"ruleset"`
	// Subject - Who the ruleset is assigned to.
	Subject AiGatewayRulesetAssignmentsUnassignOutputItemsSubject `json:"subject"`
	// CreatedAt - When the ruleset was assigned.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayRulesetAssignmentsUnassignOutputPagination represents the ai gateway ruleset assignments unassign output pagination type.
type AiGatewayRulesetAssignmentsUnassignOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayRulesetAssignmentsUnassignOutput represents the ai gateway ruleset assignments unassign output type.
type AiGatewayRulesetAssignmentsUnassignOutput struct {
	// Object - String representing the object’s type.
	Object     string                                              `json:"object"`
	Items      []AiGatewayRulesetAssignmentsUnassignOutputItems    `json:"items"`
	Pagination AiGatewayRulesetAssignmentsUnassignOutputPagination `json:"pagination"`
}

// MapAiGatewayRulesetAssignmentsUnassignOutputFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsUnassignOutput.
func MapAiGatewayRulesetAssignmentsUnassignOutputFromJSON(data []byte) (*AiGatewayRulesetAssignmentsUnassignOutput, error) {
	var v AiGatewayRulesetAssignmentsUnassignOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsUnassignOutputToJSON serializes a AiGatewayRulesetAssignmentsUnassignOutput to JSON.
func MapAiGatewayRulesetAssignmentsUnassignOutputToJSON(v *AiGatewayRulesetAssignmentsUnassignOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetAssignmentsUnassignBodySubjects represents the ai gateway ruleset assignments unassign body subjects type.
type AiGatewayRulesetAssignmentsUnassignBodySubjects struct {
	// Kind - What the ruleset is assigned to: a consumer group, a single consumer, or a single token. Assigning to a person assigns to their consumer.
	Kind string `json:"kind"`
	// Id - ID of the consumer group, consumer or token.
	Id string `json:"id"`
}

// AiGatewayRulesetAssignmentsUnassignBody represents the ai gateway ruleset assignments unassign body type.
type AiGatewayRulesetAssignmentsUnassignBody struct {
	// Subjects - What to remove the ruleset from.
	Subjects []AiGatewayRulesetAssignmentsUnassignBodySubjects `json:"subjects"`
}

// MapAiGatewayRulesetAssignmentsUnassignBodyFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsUnassignBody.
func MapAiGatewayRulesetAssignmentsUnassignBodyFromJSON(data []byte) (*AiGatewayRulesetAssignmentsUnassignBody, error) {
	var v AiGatewayRulesetAssignmentsUnassignBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsUnassignBodyToJSON serializes a AiGatewayRulesetAssignmentsUnassignBody to JSON.
func MapAiGatewayRulesetAssignmentsUnassignBodyToJSON(v *AiGatewayRulesetAssignmentsUnassignBody) ([]byte, error) {
	return json.Marshal(v)
}
