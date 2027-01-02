package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/customproviders"
)

// AiGatewayCustomProvidersEndpoint provides access to an OpenAI or Anthropic compatible endpoint you run or rent, such as vLLM, Ollama or a hosted inference service. Connect it with credentials like any provider; the gateway fetches its model list about every hour.
type AiGatewayCustomProvidersEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayCustomProvidersEndpoint creates a new AiGatewayCustomProvidersEndpoint.
func NewAiGatewayCustomProvidersEndpoint(client *endpoint.Client) *AiGatewayCustomProvidersEndpoint {
	return &AiGatewayCustomProvidersEndpoint{client: client}
}

// AiGatewayCustomProvidersEndpointListParams contains optional query parameters for List.
type AiGatewayCustomProvidersEndpointListParams struct {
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
	// Id - Only custom providers with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayCustomProvidersEndpointCreateBody contains the request body for Create.
type AiGatewayCustomProvidersEndpointCreateBody struct {
	// Slug - A unique slug for the provider: lowercase letters, digits and dashes. Requests name its models as `<slug>:<model id>`. Cannot be changed later.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect string `json:"dialect"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https and resolve to a public address outside on-prem installations.
	BaseUrl string `json:"base_url"`
	// AllowUndeclaredModels - Whether requests may name models the provider's model list does not include. They are sent to the provider as named and are not priced. Defaults to true.
	AllowUndeclaredModels *bool `json:"allow_undeclared_models,omitempty"`
}

// AiGatewayCustomProvidersEndpointUpdateBody contains the request body for Update.
type AiGatewayCustomProvidersEndpointUpdateBody struct {
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect *string `json:"dialect,omitempty"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https and resolve to a public address outside on-prem installations.
	BaseUrl *string `json:"base_url,omitempty"`
	// AllowUndeclaredModels - Whether requests may name models the provider's model list does not include. They are sent to the provider as named and are not priced. Defaults to true.
	AllowUndeclaredModels *bool `json:"allow_undeclared_models,omitempty"`
}

// AiGatewayCustomProvidersEndpointDiscoverModelsBody contains the request body for DiscoverModels.
type AiGatewayCustomProvidersEndpointDiscoverModelsBody struct {
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect string `json:"dialect"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https and resolve to a public address outside on-prem installations.
	BaseUrl string `json:"base_url"`
	// Credentials - Credentials for the provider. `mode` picks the sign-in method of a provider with several. A custom provider takes `headers` and `queryParams` maps sent with every request. Checked with the provider before they are saved, stored encrypted and never returned.
	Credentials *map[string]any `json:"credentials,omitempty"`
}

// List returns a paginated list of custom providers. Deleted custom providers are not included.
func (e *AiGatewayCustomProvidersEndpoint) List(instanceId string, params *AiGatewayCustomProvidersEndpointListParams) (*customproviders.AiGatewayCustomProvidersListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "custom-providers"},
		Query: query,
	}
	var result customproviders.AiGatewayCustomProvidersListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a custom provider by ID or slug.
func (e *AiGatewayCustomProvidersEndpoint) Get(instanceId string, customProviderId string) (*customproviders.AiGatewayCustomProvidersGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId},
	}
	var result customproviders.AiGatewayCustomProvidersGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create adds a custom provider. Create a provider connection with its slug to give the gateway credentials for it; its models are fetched once a connection exists.
func (e *AiGatewayCustomProvidersEndpoint) Create(instanceId string, body *AiGatewayCustomProvidersEndpointCreateBody) (*customproviders.AiGatewayCustomProvidersCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers"},
		Body: body,
	}
	var result customproviders.AiGatewayCustomProvidersCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a custom provider. Changing the dialect or base URL re-checks its connections and fetches its model list again. When the instance requires comparisons, changing them for a provider that a virtual model uses requires permission to manage the AI gateway.
func (e *AiGatewayCustomProvidersEndpoint) Update(instanceId string, customProviderId string, body *AiGatewayCustomProvidersEndpointUpdateBody) (*customproviders.AiGatewayCustomProvidersUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId},
		Body: body,
	}
	var result customproviders.AiGatewayCustomProvidersUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a custom provider and its connections. Requests are no longer routed to it.
func (e *AiGatewayCustomProvidersEndpoint) Delete(instanceId string, customProviderId string) (*customproviders.AiGatewayCustomProvidersDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId},
	}
	var result customproviders.AiGatewayCustomProvidersDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RefreshModels fetches the provider's model list now instead of waiting for the hourly refresh. The fetch runs in the background; `model_sync` shows its progress.
func (e *AiGatewayCustomProvidersEndpoint) RefreshModels(instanceId string, customProviderId string) (*customproviders.AiGatewayCustomProvidersRefreshModelsOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "refresh-models"},
	}
	var result customproviders.AiGatewayCustomProvidersRefreshModelsOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DiscoverModels fetches the first page of an endpoint's model list without saving anything, to test a base URL and credentials before creating a custom provider.
func (e *AiGatewayCustomProvidersEndpoint) DiscoverModels(instanceId string, body *AiGatewayCustomProvidersEndpointDiscoverModelsBody) (*customproviders.AiGatewayCustomProvidersDiscoverModelsOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", "discover-models"},
		Body: body,
	}
	var result customproviders.AiGatewayCustomProvidersDiscoverModelsOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
