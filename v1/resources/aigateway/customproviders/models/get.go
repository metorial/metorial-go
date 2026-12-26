package models

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomProvidersModelsGetOutputCatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
type AiGatewayCustomProvidersModelsGetOutputCatalogModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - The slug of the catalog model, for example `meta/llama-3.3-70b`
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingTextCacheWrite represents the ai gateway custom providers models get output pricing text cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsGetOutputPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingImageCacheWrite represents the ai gateway custom providers models get output pricing image cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsGetOutputPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingAudioCacheWrite represents the ai gateway custom providers models get output pricing audio cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsGetOutputPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingVideoCacheWrite represents the ai gateway custom providers models get output pricing video cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsGetOutputPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingContextTiersCacheWrite represents the ai gateway custom providers models get output pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingContextTiers represents the ai gateway custom providers models get output pricing context tiers type.
type AiGatewayCustomProvidersModelsGetOutputPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingUnits represents the ai gateway custom providers models get output pricing units type.
type AiGatewayCustomProvidersModelsGetOutputPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingConditionsRatesCacheWrite represents the ai gateway custom providers models get output pricing conditions rates cache write type.
type AiGatewayCustomProvidersModelsGetOutputPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingConditionsRates represents the ai gateway custom providers models get output pricing conditions rates type.
type AiGatewayCustomProvidersModelsGetOutputPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsGetOutputPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsGetOutputPricingConditions represents the ai gateway custom providers models get output pricing conditions type.
type AiGatewayCustomProvidersModelsGetOutputPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                        `json:"description"`
	Modality    string                                                        `json:"modality"`
	Rates       AiGatewayCustomProvidersModelsGetOutputPricingConditionsRates `json:"rates"`
}

// AiGatewayCustomProvidersModelsGetOutputPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayCustomProvidersModelsGetOutputPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsGetOutputPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsGetOutputPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsGetOutputPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsGetOutputPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayCustomProvidersModelsGetOutputPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayCustomProvidersModelsGetOutputPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayCustomProvidersModelsGetOutputPricingConditions `json:"conditions"`
}

// AiGatewayCustomProvidersModelsGetOutput represents the ai gateway custom providers models get output type.
type AiGatewayCustomProvidersModelsGetOutput struct {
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
	CatalogModel *AiGatewayCustomProvidersModelsGetOutputCatalogModel `json:"catalog_model,omitempty"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing *AiGatewayCustomProvidersModelsGetOutputPricing `json:"pricing,omitempty"`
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

// MapAiGatewayCustomProvidersModelsGetOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsGetOutput.
func MapAiGatewayCustomProvidersModelsGetOutputFromJSON(data []byte) (*AiGatewayCustomProvidersModelsGetOutput, error) {
	var v AiGatewayCustomProvidersModelsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsGetOutputToJSON serializes a AiGatewayCustomProvidersModelsGetOutput to JSON.
func MapAiGatewayCustomProvidersModelsGetOutputToJSON(v *AiGatewayCustomProvidersModelsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
