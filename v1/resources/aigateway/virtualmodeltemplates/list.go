package virtualmodeltemplates

import (
	"encoding/json"
)

// AiGatewayVirtualModelTemplatesListOutputItemsParameters represents the ai gateway virtual model templates list output items parameters type.
type AiGatewayVirtualModelTemplatesListOutputItemsParameters struct {
	// Key - The key to pass the model under when creating from the template
	Key string `json:"key"`
	// Name - The parameter's name
	Name string `json:"name"`
	// Description - What the model is used for
	Description string `json:"description"`
	// SuggestedModel - The model used when the parameter is left out on creation: the first of the suggested models the instance can route to. When it can route to none of them, the first suggestion that is still in the catalog, or else any model the instance can route to.
	SuggestedModel string `json:"suggested_model"`
	// Available - Whether the instance can route to suggested_model, e.g. through the Metorial provider or one of its provider connections
	Available bool `json:"available"`
}

// AiGatewayVirtualModelTemplatesListOutputItemsDecisionModel - The decision model the template uses. Null when it uses none.
type AiGatewayVirtualModelTemplatesListOutputItemsDecisionModel struct {
	// Model - The default decision model, by slug
	Model string `json:"model"`
	// Available - Whether the instance can use it through the Metorial provider. Pass decision_connection_id on creation to run decisions over your own provider connection instead.
	Available bool `json:"available"`
}

// AiGatewayVirtualModelTemplatesListOutputItems represents the ai gateway virtual model templates list output items type.
type AiGatewayVirtualModelTemplatesListOutputItems struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Slug - The identifier to create a virtual model from the template with
	Slug string `json:"slug"`
	// Name - The template's name
	Name string `json:"name"`
	// Description - How virtual models made from it route requests
	Description string `json:"description"`
	// Parameters - The models to choose when creating a virtual model from the template
	Parameters []AiGatewayVirtualModelTemplatesListOutputItemsParameters `json:"parameters"`
	// UsesDecisionModel - The template uses a decision model when a rule needs signals. Metorial bills calls through its own provider.
	UsesDecisionModel bool `json:"uses_decision_model"`
	// DecisionModel - The decision model the template uses. Null when it uses none.
	DecisionModel *AiGatewayVirtualModelTemplatesListOutputItemsDecisionModel `json:"decision_model,omitempty"`
}

// AiGatewayVirtualModelTemplatesListOutputPagination represents the ai gateway virtual model templates list output pagination type.
type AiGatewayVirtualModelTemplatesListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayVirtualModelTemplatesListOutput represents the ai gateway virtual model templates list output type.
type AiGatewayVirtualModelTemplatesListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                             `json:"object"`
	Items      []AiGatewayVirtualModelTemplatesListOutputItems    `json:"items"`
	Pagination AiGatewayVirtualModelTemplatesListOutputPagination `json:"pagination"`
}

// MapAiGatewayVirtualModelTemplatesListOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelTemplatesListOutput.
func MapAiGatewayVirtualModelTemplatesListOutputFromJSON(data []byte) (*AiGatewayVirtualModelTemplatesListOutput, error) {
	var v AiGatewayVirtualModelTemplatesListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelTemplatesListOutputToJSON serializes a AiGatewayVirtualModelTemplatesListOutput to JSON.
func MapAiGatewayVirtualModelTemplatesListOutputToJSON(v *AiGatewayVirtualModelTemplatesListOutput) ([]byte, error) {
	return json.Marshal(v)
}
