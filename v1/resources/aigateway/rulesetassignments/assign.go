package rulesetassignments

import (
	"encoding/json"
	"time"
)

// AiGatewayRulesetAssignmentsAssignOutputItemsRuleset - The assigned ruleset.
type AiGatewayRulesetAssignmentsAssignOutputItemsRuleset struct {
	// Id - Ruleset ID.
	Id string `json:"id"`
	// Kind - Kind of ruleset.
	Kind string `json:"kind"`
	// Name - Ruleset name.
	Name *string `json:"name,omitempty"`
	// Priority - Position among shared rulesets.
	Priority float64 `json:"priority"`
}

// AiGatewayRulesetAssignmentsAssignOutputItemsSubject - Who the ruleset is assigned to.
type AiGatewayRulesetAssignmentsAssignOutputItemsSubject struct {
	// Kind - What the ruleset is assigned to.
	Kind string `json:"kind"`
	// Id - ID of the group, consumer or token.
	Id string `json:"id"`
	// Name - Name of the group, consumer or token.
	Name *string `json:"name,omitempty"`
}

// AiGatewayRulesetAssignmentsAssignOutputItems represents the ai gateway ruleset assignments assign output items type.
type AiGatewayRulesetAssignmentsAssignOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Ruleset - The assigned ruleset.
	Ruleset AiGatewayRulesetAssignmentsAssignOutputItemsRuleset `json:"ruleset"`
	// Subject - Who the ruleset is assigned to.
	Subject AiGatewayRulesetAssignmentsAssignOutputItemsSubject `json:"subject"`
	// CreatedAt - When the ruleset was assigned.
	CreatedAt time.Time `json:"created_at"`
}

// AiGatewayRulesetAssignmentsAssignOutputPagination represents the ai gateway ruleset assignments assign output pagination type.
type AiGatewayRulesetAssignmentsAssignOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayRulesetAssignmentsAssignOutput represents the ai gateway ruleset assignments assign output type.
type AiGatewayRulesetAssignmentsAssignOutput struct {
	// Object - String representing the object’s type.
	Object     string                                            `json:"object"`
	Items      []AiGatewayRulesetAssignmentsAssignOutputItems    `json:"items"`
	Pagination AiGatewayRulesetAssignmentsAssignOutputPagination `json:"pagination"`
}

// MapAiGatewayRulesetAssignmentsAssignOutputFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsAssignOutput.
func MapAiGatewayRulesetAssignmentsAssignOutputFromJSON(data []byte) (*AiGatewayRulesetAssignmentsAssignOutput, error) {
	var v AiGatewayRulesetAssignmentsAssignOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsAssignOutputToJSON serializes a AiGatewayRulesetAssignmentsAssignOutput to JSON.
func MapAiGatewayRulesetAssignmentsAssignOutputToJSON(v *AiGatewayRulesetAssignmentsAssignOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayRulesetAssignmentsAssignBodySubjects represents the ai gateway ruleset assignments assign body subjects type.
type AiGatewayRulesetAssignmentsAssignBodySubjects struct {
	// Kind - What the ruleset is assigned to: a consumer group, a single consumer, or a single token. Assigning to a person assigns to their consumer.
	Kind string `json:"kind"`
	// Id - ID of the consumer group, consumer or token.
	Id string `json:"id"`
}

// AiGatewayRulesetAssignmentsAssignBody represents the ai gateway ruleset assignments assign body type.
type AiGatewayRulesetAssignmentsAssignBody struct {
	// Subjects - What to assign the ruleset to.
	Subjects []AiGatewayRulesetAssignmentsAssignBodySubjects `json:"subjects"`
}

// MapAiGatewayRulesetAssignmentsAssignBodyFromJSON deserializes JSON data into a AiGatewayRulesetAssignmentsAssignBody.
func MapAiGatewayRulesetAssignmentsAssignBodyFromJSON(data []byte) (*AiGatewayRulesetAssignmentsAssignBody, error) {
	var v AiGatewayRulesetAssignmentsAssignBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayRulesetAssignmentsAssignBodyToJSON serializes a AiGatewayRulesetAssignmentsAssignBody to JSON.
func MapAiGatewayRulesetAssignmentsAssignBodyToJSON(v *AiGatewayRulesetAssignmentsAssignBody) ([]byte, error) {
	return json.Marshal(v)
}
