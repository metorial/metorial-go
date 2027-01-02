package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/customproviders/models"
)

// AiGatewayCustomProvidersModelsEndpoint provides access to a model a custom provider serves: fetched from its model list or added by hand. Request it as `<provider slug>:<model id>`, or link it to a catalog model to serve that model's requests.
type AiGatewayCustomProvidersModelsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayCustomProvidersModelsEndpoint creates a new AiGatewayCustomProvidersModelsEndpoint.
func NewAiGatewayCustomProvidersModelsEndpoint(client *endpoint.Client) *AiGatewayCustomProvidersModelsEndpoint {
	return &AiGatewayCustomProvidersModelsEndpoint{client: client}
}

// AiGatewayCustomProvidersModelsEndpointListParams contains optional query parameters for List.
type AiGatewayCustomProvidersModelsEndpointListParams struct {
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
	// Availability - Only models with one of these availabilities
	Availability *any `json:"availability,omitempty"`
	// Search - Only models whose ID or name contains this text
	Search *string `json:"search,omitempty"`
}

// AiGatewayCustomProvidersModelsEndpointCreateBody contains the request body for Create.
type AiGatewayCustomProvidersModelsEndpointCreateBody struct {
	// VendorModelId - The model ID the provider uses, sent to it unchanged
	VendorModelId string `json:"vendor_model_id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Enabled - Whether requests can be routed to the model. Defaults to true.
	Enabled *bool `json:"enabled,omitempty"`
	// CatalogModel - Catalog model to link to, by ID or slug. A linked model serves its requests and uses its price when it has none. `auto` links by model ID, `null` unlinks.
	CatalogModel *nullable.Nullable[string] `json:"catalog_model,omitempty"`
	// Pricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
	Pricing *nullable.Nullable[map[string]any] `json:"pricing,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
	// OutputTokens - The most tokens the model generates in one response
	OutputTokens *float64 `json:"output_tokens,omitempty"`
}

// AiGatewayCustomProvidersModelsEndpointUpdateBody contains the request body for Update.
type AiGatewayCustomProvidersModelsEndpointUpdateBody struct {
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Enabled - Whether requests can be routed to the model. Defaults to true.
	Enabled *bool `json:"enabled,omitempty"`
	// CatalogModel - Catalog model to link to, by ID or slug. A linked model serves its requests and uses its price when it has none. `auto` links by model ID, `null` unlinks.
	CatalogModel *nullable.Nullable[string] `json:"catalog_model,omitempty"`
	// Pricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
	Pricing *nullable.Nullable[map[string]any] `json:"pricing,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
	// OutputTokens - The most tokens the model generates in one response
	OutputTokens *float64 `json:"output_tokens,omitempty"`
}

// List returns a paginated list of a custom provider's models.
func (e *AiGatewayCustomProvidersModelsEndpoint) List(instanceId string, customProviderId string, params *AiGatewayCustomProvidersModelsEndpointListParams) (*models.AiGatewayCustomProvidersModelsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "models"},
		Query: query,
	}
	var result models.AiGatewayCustomProvidersModelsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a custom provider model by ID.
func (e *AiGatewayCustomProvidersModelsEndpoint) Get(instanceId string, customProviderId string, modelId string) (*models.AiGatewayCustomProvidersModelsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "models", modelId},
	}
	var result models.AiGatewayCustomProvidersModelsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create adds a model by hand, for a provider without a model list endpoint or a model its list leaves out. Models added by hand stay when the provider's list doesn't include them.
func (e *AiGatewayCustomProvidersModelsEndpoint) Create(instanceId string, customProviderId string, body *AiGatewayCustomProvidersModelsEndpointCreateBody) (*models.AiGatewayCustomProvidersModelsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "models"},
		Body: body,
	}
	var result models.AiGatewayCustomProvidersModelsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a custom provider model's name, price, limits or catalog link, or turns it on or off. When the instance requires comparisons, changing the catalog link of a model that a virtual model uses requires permission to manage the AI gateway.
func (e *AiGatewayCustomProvidersModelsEndpoint) Update(instanceId string, customProviderId string, modelId string, body *AiGatewayCustomProvidersModelsEndpointUpdateBody) (*models.AiGatewayCustomProvidersModelsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "models", modelId},
		Body: body,
	}
	var result models.AiGatewayCustomProvidersModelsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a model you added by hand, or one the provider's list no longer includes. Turn listed models off instead.
func (e *AiGatewayCustomProvidersModelsEndpoint) Delete(instanceId string, customProviderId string, modelId string) (*models.AiGatewayCustomProvidersModelsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "custom-providers", customProviderId, "models", modelId},
	}
	var result models.AiGatewayCustomProvidersModelsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
