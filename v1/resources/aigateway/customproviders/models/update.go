package models

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayCustomProvidersModelsUpdateOutputCatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
type AiGatewayCustomProvidersModelsUpdateOutputCatalogModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - The slug of the catalog model, for example `meta/llama-3.3-70b`
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingTextCacheWrite represents the ai gateway custom providers models update output pricing text cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateOutputPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingImageCacheWrite represents the ai gateway custom providers models update output pricing image cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateOutputPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingAudioCacheWrite represents the ai gateway custom providers models update output pricing audio cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateOutputPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingVideoCacheWrite represents the ai gateway custom providers models update output pricing video cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateOutputPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiersCacheWrite represents the ai gateway custom providers models update output pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiers represents the ai gateway custom providers models update output pricing context tiers type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingUnits represents the ai gateway custom providers models update output pricing units type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRatesCacheWrite represents the ai gateway custom providers models update output pricing conditions rates cache write type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRates represents the ai gateway custom providers models update output pricing conditions rates type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricingConditions represents the ai gateway custom providers models update output pricing conditions type.
type AiGatewayCustomProvidersModelsUpdateOutputPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                           `json:"description"`
	Modality    string                                                           `json:"modality"`
	Rates       AiGatewayCustomProvidersModelsUpdateOutputPricingConditionsRates `json:"rates"`
}

// AiGatewayCustomProvidersModelsUpdateOutputPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayCustomProvidersModelsUpdateOutputPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsUpdateOutputPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsUpdateOutputPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsUpdateOutputPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsUpdateOutputPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayCustomProvidersModelsUpdateOutputPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayCustomProvidersModelsUpdateOutputPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayCustomProvidersModelsUpdateOutputPricingConditions `json:"conditions"`
}

// AiGatewayCustomProvidersModelsUpdateOutput represents the ai gateway custom providers models update output type.
type AiGatewayCustomProvidersModelsUpdateOutput struct {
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
	CatalogModel *AiGatewayCustomProvidersModelsUpdateOutputCatalogModel `json:"catalog_model,omitempty"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing *AiGatewayCustomProvidersModelsUpdateOutputPricing `json:"pricing,omitempty"`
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

// MapAiGatewayCustomProvidersModelsUpdateOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsUpdateOutput.
func MapAiGatewayCustomProvidersModelsUpdateOutputFromJSON(data []byte) (*AiGatewayCustomProvidersModelsUpdateOutput, error) {
	var v AiGatewayCustomProvidersModelsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsUpdateOutputToJSON serializes a AiGatewayCustomProvidersModelsUpdateOutput to JSON.
func MapAiGatewayCustomProvidersModelsUpdateOutputToJSON(v *AiGatewayCustomProvidersModelsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingTextCacheWrite represents the ai gateway custom providers models update body pricing text cache write type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingText - Token rates for text. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateBodyPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsUpdateBodyPricingTextCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingImageCacheWrite represents the ai gateway custom providers models update body pricing image cache write type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingImage - Token rates for images. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateBodyPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsUpdateBodyPricingImageCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingAudioCacheWrite represents the ai gateway custom providers models update body pricing audio cache write type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingAudio - Token rates for audio. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateBodyPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsUpdateBodyPricingAudioCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingVideoCacheWrite represents the ai gateway custom providers models update body pricing video cache write type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingVideo - Token rates for video. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsUpdateBodyPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsUpdateBodyPricingVideoCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiersCacheWrite represents the ai gateway custom providers models update body pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiers represents the ai gateway custom providers models update body pricing context tiers type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Omit to use the text rates.
	CacheWrite *[]AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiersCacheWrite `json:"cache_write,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricingUnits represents the ai gateway custom providers models update body pricing units type.
type AiGatewayCustomProvidersModelsUpdateBodyPricingUnits struct {
	// Modality - The modality the price applies to
	Modality string `json:"modality"`
	// Direction - Whether the price applies to input or output
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsUpdateBodyPricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
type AiGatewayCustomProvidersModelsUpdateBodyPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Omit or pass null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsUpdateBodyPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Omit or pass null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsUpdateBodyPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Omit or pass null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsUpdateBodyPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Omit or pass null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsUpdateBodyPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers *[]AiGatewayCustomProvidersModelsUpdateBodyPricingContextTiers `json:"context_tiers,omitempty"`
	// Units - Prices charged per unit instead of per token
	Units *[]AiGatewayCustomProvidersModelsUpdateBodyPricingUnits `json:"units,omitempty"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
}

// AiGatewayCustomProvidersModelsUpdateBody represents the ai gateway custom providers models update body type.
type AiGatewayCustomProvidersModelsUpdateBody struct {
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Enabled - Whether requests can be routed to the model. Defaults to true.
	Enabled *bool `json:"enabled,omitempty"`
	// CatalogModel - Catalog model to link to, by ID or slug. A linked model serves its requests and uses its price when it has none. `auto` links by model ID, `null` unlinks.
	CatalogModel *nullable.Nullable[string] `json:"catalog_model,omitempty"`
	// Pricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
	Pricing *nullable.Nullable[AiGatewayCustomProvidersModelsUpdateBodyPricing] `json:"pricing,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
	// OutputTokens - The most tokens the model generates in one response
	OutputTokens *float64 `json:"output_tokens,omitempty"`
}

// MapAiGatewayCustomProvidersModelsUpdateBodyFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsUpdateBody.
func MapAiGatewayCustomProvidersModelsUpdateBodyFromJSON(data []byte) (*AiGatewayCustomProvidersModelsUpdateBody, error) {
	var v AiGatewayCustomProvidersModelsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsUpdateBodyToJSON serializes a AiGatewayCustomProvidersModelsUpdateBody to JSON.
func MapAiGatewayCustomProvidersModelsUpdateBodyToJSON(v *AiGatewayCustomProvidersModelsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
