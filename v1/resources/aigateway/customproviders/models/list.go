package models

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomProvidersModelsListOutputItemsCatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
type AiGatewayCustomProvidersModelsListOutputItemsCatalogModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - The slug of the catalog model, for example `meta/llama-3.3-70b`
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingTextCacheWrite represents the ai gateway custom providers models list output items pricing text cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsListOutputItemsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingImageCacheWrite represents the ai gateway custom providers models list output items pricing image cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsListOutputItemsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingAudioCacheWrite represents the ai gateway custom providers models list output items pricing audio cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsListOutputItemsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingVideoCacheWrite represents the ai gateway custom providers models list output items pricing video cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsListOutputItemsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiersCacheWrite represents the ai gateway custom providers models list output items pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiers represents the ai gateway custom providers models list output items pricing context tiers type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingUnits represents the ai gateway custom providers models list output items pricing units type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRatesCacheWrite represents the ai gateway custom providers models list output items pricing conditions rates cache write type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRates represents the ai gateway custom providers models list output items pricing conditions rates type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricingConditions represents the ai gateway custom providers models list output items pricing conditions type.
type AiGatewayCustomProvidersModelsListOutputItemsPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                              `json:"description"`
	Modality    string                                                              `json:"modality"`
	Rates       AiGatewayCustomProvidersModelsListOutputItemsPricingConditionsRates `json:"rates"`
}

// AiGatewayCustomProvidersModelsListOutputItemsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayCustomProvidersModelsListOutputItemsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsListOutputItemsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsListOutputItemsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsListOutputItemsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsListOutputItemsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayCustomProvidersModelsListOutputItemsPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayCustomProvidersModelsListOutputItemsPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayCustomProvidersModelsListOutputItemsPricingConditions `json:"conditions"`
}

// AiGatewayCustomProvidersModelsListOutputItems represents the ai gateway custom providers models list output items type.
type AiGatewayCustomProvidersModelsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// CustomProviderId - The ID of the custom provider that serves the model
	CustomProviderId string `json:"custom_provider_id"`
	// VendorModelId - The model ID the provider uses, sent to it unchanged
	VendorModelId string `json:"vendor_model_id"`
	// ModelName - The name to request the model by: `<provider slug>:<vendor model id>`
	ModelName string `json:"model_name"`
	// Name - Display name, as the provider reports it or you set it.
	Name *string `json:"name,omitempty"`
	// OwnedBy - The model's owner, as the provider's model list reports it
	OwnedBy *string `json:"owned_by,omitempty"`
	// Source - discovered: the model came from the provider's model list. manual: you added the model by hand.
	Source string `json:"source"`
	// Enabled - Whether requests can be routed to the model
	Enabled bool `json:"enabled"`
	// Availability - `missing` once the provider's model list drops the model. Missing models are not routed to and are removed after a week.
	Availability string `json:"availability"`
	// Mapping - How the model is linked to a catalog model: `auto` by matching the model ID, `manual` by your choice, `none` not linked.
	Mapping string `json:"mapping"`
	// CatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
	CatalogModel *AiGatewayCustomProvidersModelsListOutputItemsCatalogModel `json:"catalog_model,omitempty"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing *AiGatewayCustomProvidersModelsListOutputItemsPricing `json:"pricing,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
	// OutputTokens - The most tokens the model generates in one response
	OutputTokens *float64 `json:"output_tokens,omitempty"`
	// LastSeenAt - When the provider's model list last included the model
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	// MissingSince - When the provider's model list stopped including the model. Null while it is listed.
	MissingSince *time.Time `json:"missing_since,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayCustomProvidersModelsListOutputPagination represents the ai gateway custom providers models list output pagination type.
type AiGatewayCustomProvidersModelsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayCustomProvidersModelsListOutput represents the ai gateway custom providers models list output type.
type AiGatewayCustomProvidersModelsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                             `json:"object"`
	Items      []AiGatewayCustomProvidersModelsListOutputItems    `json:"items"`
	Pagination AiGatewayCustomProvidersModelsListOutputPagination `json:"pagination"`
}

// MapAiGatewayCustomProvidersModelsListOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsListOutput.
func MapAiGatewayCustomProvidersModelsListOutputFromJSON(data []byte) (*AiGatewayCustomProvidersModelsListOutput, error) {
	var v AiGatewayCustomProvidersModelsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsListOutputToJSON serializes a AiGatewayCustomProvidersModelsListOutput to JSON.
func MapAiGatewayCustomProvidersModelsListOutputToJSON(v *AiGatewayCustomProvidersModelsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomProvidersModelsListQuery represents the ai gateway custom providers models list query type.
type AiGatewayCustomProvidersModelsListQuery struct {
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

// MapAiGatewayCustomProvidersModelsListQueryFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsListQuery.
func MapAiGatewayCustomProvidersModelsListQueryFromJSON(data []byte) (*AiGatewayCustomProvidersModelsListQuery, error) {
	var v AiGatewayCustomProvidersModelsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsListQueryToJSON serializes a AiGatewayCustomProvidersModelsListQuery to JSON.
func MapAiGatewayCustomProvidersModelsListQueryToJSON(v *AiGatewayCustomProvidersModelsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
