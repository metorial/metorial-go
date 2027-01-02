package models

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayCustomProvidersModelsCreateOutputCatalogModel - Catalog model the model is linked to. It serves requests for that model and uses its price when it has none. `null` when not linked.
type AiGatewayCustomProvidersModelsCreateOutputCatalogModel struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - The slug of the catalog model, for example `meta/llama-3.3-70b`
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingTextCacheWrite represents the ai gateway custom providers models create output pricing text cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateOutputPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingImageCacheWrite represents the ai gateway custom providers models create output pricing image cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateOutputPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingAudioCacheWrite represents the ai gateway custom providers models create output pricing audio cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateOutputPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingVideoCacheWrite represents the ai gateway custom providers models create output pricing video cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateOutputPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingContextTiersCacheWrite represents the ai gateway custom providers models create output pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingContextTiers represents the ai gateway custom providers models create output pricing context tiers type.
type AiGatewayCustomProvidersModelsCreateOutputPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingUnits represents the ai gateway custom providers models create output pricing units type.
type AiGatewayCustomProvidersModelsCreateOutputPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRatesCacheWrite represents the ai gateway custom providers models create output pricing conditions rates cache write type.
type AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRates represents the ai gateway custom providers models create output pricing conditions rates type.
type AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricingConditions represents the ai gateway custom providers models create output pricing conditions type.
type AiGatewayCustomProvidersModelsCreateOutputPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                           `json:"description"`
	Modality    string                                                           `json:"modality"`
	Rates       AiGatewayCustomProvidersModelsCreateOutputPricingConditionsRates `json:"rates"`
}

// AiGatewayCustomProvidersModelsCreateOutputPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayCustomProvidersModelsCreateOutputPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsCreateOutputPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsCreateOutputPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsCreateOutputPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsCreateOutputPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayCustomProvidersModelsCreateOutputPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayCustomProvidersModelsCreateOutputPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayCustomProvidersModelsCreateOutputPricingConditions `json:"conditions"`
}

// AiGatewayCustomProvidersModelsCreateOutput represents the ai gateway custom providers models create output type.
type AiGatewayCustomProvidersModelsCreateOutput struct {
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
	CatalogModel *AiGatewayCustomProvidersModelsCreateOutputCatalogModel `json:"catalog_model,omitempty"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing *AiGatewayCustomProvidersModelsCreateOutputPricing `json:"pricing,omitempty"`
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

// MapAiGatewayCustomProvidersModelsCreateOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsCreateOutput.
func MapAiGatewayCustomProvidersModelsCreateOutputFromJSON(data []byte) (*AiGatewayCustomProvidersModelsCreateOutput, error) {
	var v AiGatewayCustomProvidersModelsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsCreateOutputToJSON serializes a AiGatewayCustomProvidersModelsCreateOutput to JSON.
func MapAiGatewayCustomProvidersModelsCreateOutputToJSON(v *AiGatewayCustomProvidersModelsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomProvidersModelsCreateBodyPricingTextCacheWrite represents the ai gateway custom providers models create body pricing text cache write type.
type AiGatewayCustomProvidersModelsCreateBodyPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingText - Token rates for text. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateBodyPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsCreateBodyPricingTextCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingImageCacheWrite represents the ai gateway custom providers models create body pricing image cache write type.
type AiGatewayCustomProvidersModelsCreateBodyPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingImage - Token rates for images. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateBodyPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsCreateBodyPricingImageCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingAudioCacheWrite represents the ai gateway custom providers models create body pricing audio cache write type.
type AiGatewayCustomProvidersModelsCreateBodyPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingAudio - Token rates for audio. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateBodyPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsCreateBodyPricingAudioCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingVideoCacheWrite represents the ai gateway custom providers models create body pricing video cache write type.
type AiGatewayCustomProvidersModelsCreateBodyPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingVideo - Token rates for video. Omit or pass null when the modality is not priced per token.
type AiGatewayCustomProvidersModelsCreateBodyPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayCustomProvidersModelsCreateBodyPricingVideoCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingContextTiersCacheWrite represents the ai gateway custom providers models create body pricing context tiers cache write type.
type AiGatewayCustomProvidersModelsCreateBodyPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingContextTiers represents the ai gateway custom providers models create body pricing context tiers type.
type AiGatewayCustomProvidersModelsCreateBodyPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Omit to use the text rates.
	CacheWrite *[]AiGatewayCustomProvidersModelsCreateBodyPricingContextTiersCacheWrite `json:"cache_write,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricingUnits represents the ai gateway custom providers models create body pricing units type.
type AiGatewayCustomProvidersModelsCreateBodyPricingUnits struct {
	// Modality - The modality the price applies to
	Modality string `json:"modality"`
	// Direction - Whether the price applies to input or output
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayCustomProvidersModelsCreateBodyPricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
type AiGatewayCustomProvidersModelsCreateBodyPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Omit or pass null when the modality is not priced per token.
	Text *AiGatewayCustomProvidersModelsCreateBodyPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Omit or pass null when the modality is not priced per token.
	Image *AiGatewayCustomProvidersModelsCreateBodyPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Omit or pass null when the modality is not priced per token.
	Audio *AiGatewayCustomProvidersModelsCreateBodyPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Omit or pass null when the modality is not priced per token.
	Video *AiGatewayCustomProvidersModelsCreateBodyPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers *[]AiGatewayCustomProvidersModelsCreateBodyPricingContextTiers `json:"context_tiers,omitempty"`
	// Units - Prices charged per unit instead of per token
	Units *[]AiGatewayCustomProvidersModelsCreateBodyPricingUnits `json:"units,omitempty"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
}

// AiGatewayCustomProvidersModelsCreateBody represents the ai gateway custom providers models create body type.
type AiGatewayCustomProvidersModelsCreateBody struct {
	// VendorModelId - The model ID the provider uses, sent to it unchanged
	VendorModelId string `json:"vendor_model_id"`
	// Name - Display name.
	Name *string `json:"name,omitempty"`
	// Enabled - Whether requests can be routed to the model. Defaults to true.
	Enabled *bool `json:"enabled,omitempty"`
	// CatalogModel - Catalog model to link to, by ID or slug. A linked model serves its requests and uses its price when it has none. `auto` links by model ID, `null` unlinks.
	CatalogModel *nullable.Nullable[string] `json:"catalog_model,omitempty"`
	// Pricing - The model's price, used to calculate the cost of requests. Null to use the linked catalog model's price, if any.
	Pricing *nullable.Nullable[AiGatewayCustomProvidersModelsCreateBodyPricing] `json:"pricing,omitempty"`
	// ContextTokens - The largest prompt the model accepts, in tokens
	ContextTokens *float64 `json:"context_tokens,omitempty"`
	// OutputTokens - The most tokens the model generates in one response
	OutputTokens *float64 `json:"output_tokens,omitempty"`
}

// MapAiGatewayCustomProvidersModelsCreateBodyFromJSON deserializes JSON data into a AiGatewayCustomProvidersModelsCreateBody.
func MapAiGatewayCustomProvidersModelsCreateBodyFromJSON(data []byte) (*AiGatewayCustomProvidersModelsCreateBody, error) {
	var v AiGatewayCustomProvidersModelsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersModelsCreateBodyToJSON serializes a AiGatewayCustomProvidersModelsCreateBody to JSON.
func MapAiGatewayCustomProvidersModelsCreateBodyToJSON(v *AiGatewayCustomProvidersModelsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
