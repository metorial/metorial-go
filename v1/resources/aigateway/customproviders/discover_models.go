package customproviders

import (
	"encoding/json"
)

// AiGatewayCustomProvidersDiscoverModelsOutputModels represents the ai gateway custom providers discover models output models type.
type AiGatewayCustomProvidersDiscoverModelsOutputModels struct {
	// VendorModelId - The model ID the provider uses
	VendorModelId string `json:"vendor_model_id"`
	// Name - Display name, as the provider reports it or you set it.
	Name *string `json:"name,omitempty"`
	// OwnedBy - The model's owner
	OwnedBy *string `json:"owned_by,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
}

// AiGatewayCustomProvidersDiscoverModelsOutput represents the ai gateway custom providers discover models output type.
type AiGatewayCustomProvidersDiscoverModelsOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Status - `unauthorized` when the provider rejected the credentials, `unsupported` when it has no model list, `failed` on any other error, see `message`.
	Status string `json:"status"`
	// HttpStatus - The HTTP status the provider answered with, if it answered
	HttpStatus *float64 `json:"http_status,omitempty"`
	// Message - Why the fetch failed. Null on success.
	Message *string `json:"message,omitempty"`
	// HasMore - Whether the provider lists more models than were returned
	HasMore bool `json:"has_more"`
	// Models - The models the provider listed
	Models []AiGatewayCustomProvidersDiscoverModelsOutputModels `json:"models"`
}

// MapAiGatewayCustomProvidersDiscoverModelsOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersDiscoverModelsOutput.
func MapAiGatewayCustomProvidersDiscoverModelsOutputFromJSON(data []byte) (*AiGatewayCustomProvidersDiscoverModelsOutput, error) {
	var v AiGatewayCustomProvidersDiscoverModelsOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersDiscoverModelsOutputToJSON serializes a AiGatewayCustomProvidersDiscoverModelsOutput to JSON.
func MapAiGatewayCustomProvidersDiscoverModelsOutputToJSON(v *AiGatewayCustomProvidersDiscoverModelsOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomProvidersDiscoverModelsBody represents the ai gateway custom providers discover models body type.
type AiGatewayCustomProvidersDiscoverModelsBody struct {
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect string `json:"dialect"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https and resolve to a public address outside on-prem installations.
	BaseUrl string `json:"base_url"`
	// Credentials - Credentials for the provider. `mode` picks the sign-in method of a provider with several. A custom provider takes `headers` and `queryParams` maps sent with every request. Checked with the provider before they are saved, stored encrypted and never returned.
	Credentials *map[string]any `json:"credentials,omitempty"`
}

// MapAiGatewayCustomProvidersDiscoverModelsBodyFromJSON deserializes JSON data into a AiGatewayCustomProvidersDiscoverModelsBody.
func MapAiGatewayCustomProvidersDiscoverModelsBodyFromJSON(data []byte) (*AiGatewayCustomProvidersDiscoverModelsBody, error) {
	var v AiGatewayCustomProvidersDiscoverModelsBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersDiscoverModelsBodyToJSON serializes a AiGatewayCustomProvidersDiscoverModelsBody to JSON.
func MapAiGatewayCustomProvidersDiscoverModelsBodyToJSON(v *AiGatewayCustomProvidersDiscoverModelsBody) ([]byte, error) {
	return json.Marshal(v)
}
