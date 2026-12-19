package models

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomProvidersModelsDeleteOutputCatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
type AiGatewayCustomProvidersModelsDeleteOutputCatalogModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - The slug of the catalog model, for example `meta/llama-3.3-70b`
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingTextCacheWrite represents the ai gateway custom providers models delete output pricing text cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsDeleteOutputPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingImageCacheWrite represents the ai gateway custom providers models delete output pricing image cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsDeleteOutputPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingAudioCacheWrite represents the ai gateway custom providers models delete output pricing audio cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsDeleteOutputPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingVideoCacheWrite represents the ai gateway custom providers models delete output pricing video cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsDeleteOutputPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiersCacheWrite represents the ai gateway custom providers models delete output pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiers represents the ai gateway custom providers models delete output pricing context tiers type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingUnits represents the ai gateway custom providers models delete output pricing units type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRatesCacheWrite represents the ai gateway custom providers models delete output pricing conditions rates cache write type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRates represents the ai gateway custom providers models delete output pricing conditions rates type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricingConditions represents the ai gateway custom providers models delete output pricing conditions type.
type AiGatewayCustomProvidersModelsDeleteOutputPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                           `json:"description"`
	Modality    string                                                           `json:"modality"`
	Rates       AiGatewayCustomProvidersModelsDeleteOutputPricingConditionsRates `json:"rates"`
}

// AiGatewayCustomProvidersModelsDeleteOutputPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayCustomProvidersModelsDeleteOutputPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsDeleteOutputPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsDeleteOutputPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsDeleteOutputPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsDeleteOutputPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayCustomProvidersModelsDeleteOutputPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayCustomProvidersModelsDeleteOutputPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayCustomProvidersModelsDeleteOutputPricingConditions `json:"conditions"`
}

// AiGatewayCustomProvidersModelsDeleteOutput represents the ai gateway custom providers models delete output type.
type AiGatewayCustomProvidersModelsDeleteOutput struct {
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
	CatalogModel *AiGatewayCustomProvidersModelsDeleteOutputCatalogModel `json:"catalog_model,omitempty"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing *AiGatewayCustomProvidersModelsDeleteOutputPricing `json:"pricing,omitempty"`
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

// MapAiGatewayCustomProvidersModelsDeleteOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsDeleteOutput.
func MapAiGatewayCustomProvidersModelsDeleteOutputFromJSON(data []byte) (*AiGatewayCustomProvidersModelsDeleteOutput, error) {
	var v AiGatewayCustomProvidersModelsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsDeleteOutputToJSON serializes a AiGatewayCustomProvidersModelsDeleteOutput to JSON.
func MapAiGatewayCustomProvidersModelsDeleteOutputToJSON(v *AiGatewayCustomProvidersModelsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
