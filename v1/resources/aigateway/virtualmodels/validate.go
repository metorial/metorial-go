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
	// Code - `slug_shadows_model`: the slug also names a catalog model, which requests for it can no longer reach. `model_unavailable`: the instance cannot route to the model yet, e.g. because no provider connection serves it. `decision_unavailable`: no connection can run the decision model, so requests follow the decision's `onError` setting.
	Code string `json:"code"`
	// Message - Human-readable description of the warning.
	Message string `json:"message"`
	// Path - Where in the definition the warning is, e.g. `default.models.0.model`. `null` when it is about the slug.
	Path *string `json:"path,omitempty"`
	// Model - Slug of the model the warning is about.
	Model *string `json:"model,omitempty"`
}

// AiGatewayVirtualModelsValidateOutput represents the ai gateway virtual models validate output type.
type AiGatewayVirtualModelsValidateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Valid - Whether saving the definition would succeed, i.e. `errors` is empty.
	Valid bool `json:"valid"`
	// Errors - Problems that prevent saving the definition.
	Errors []AiGatewayVirtualModelsValidateOutputErrors `json:"errors"`
	// Warnings - Things to check that would not prevent saving.
	Warnings []AiGatewayVirtualModelsValidateOutputWarnings `json:"warnings"`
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
	// Slug - The slug the virtual model has or will have. Pass it to also check that the definition does not route to the virtual model itself and whether the slug shadows a catalog model.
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
