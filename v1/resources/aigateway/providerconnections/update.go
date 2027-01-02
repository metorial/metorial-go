package providerconnections

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayProviderConnectionsUpdateOutputProvider - The provider the connection sends requests to
type AiGatewayProviderConnectionsUpdateOutputProvider struct {
	// Id - The provider's unique identifier
	Id string `json:"id"`
	// Slug - The provider's slug, e.g. openai or anthropic
	Slug string `json:"slug"`
	// Name - The provider's display name
	Name string `json:"name"`
}

// AiGatewayProviderConnectionsUpdateOutputCustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
type AiGatewayProviderConnectionsUpdateOutputCustomProvider struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Dialect - The API the custom provider speaks
	Dialect string `json:"dialect"`
}

// AiGatewayProviderConnectionsUpdateOutputFeatures - Capabilities of the provider account behind the connection
type AiGatewayProviderConnectionsUpdateOutputFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr bool `json:"zdr"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections update output pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections update output pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections update output pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections update output pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections update output pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections update output pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingUnits represents the ai gateway provider connections update output pricing override models pricing units type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite represents the ai gateway provider connections update output pricing override models pricing conditions rates cache write type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRates represents the ai gateway provider connections update output pricing override models pricing conditions rates type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditions represents the ai gateway provider connections update output pricing override models pricing conditions type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                                              `json:"description"`
	Modality    string                                                                              `json:"modality"`
	Rates       AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditionsRates `json:"rates"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricingConditions `json:"conditions"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverrideModels represents the ai gateway provider connections update output pricing override models type.
type AiGatewayProviderConnectionsUpdateOutputPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsUpdateOutputPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsUpdateOutputPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
type AiGatewayProviderConnectionsUpdateOutputPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price below, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models, sorted by model slug.
	Models []AiGatewayProviderConnectionsUpdateOutputPricingOverrideModels `json:"models"`
}

// AiGatewayProviderConnectionsUpdateOutputLastCheck - The latest check of the credentials with the provider. Null until the first check.
type AiGatewayProviderConnectionsUpdateOutputLastCheck struct {
	// Status - What the check found: valid if the provider accepted the credentials, invalid if it rejected them, unreachable if it could not be reached or answered with an error
	Status string `json:"status"`
	// Message - Why the check failed, e.g. the error the provider returned. Null after a successful check.
	Message *string `json:"message,omitempty"`
	// CheckedAt - When the check ran
	CheckedAt time.Time `json:"checked_at"`
}

// AiGatewayProviderConnectionsUpdateOutput represents the ai gateway provider connections update output type.
type AiGatewayProviderConnectionsUpdateOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The provider connection's unique identifier
	Id string `json:"id"`
	// Name - The connection's name
	Name string `json:"name"`
	// Description - The connection's description
	Description *string `json:"description,omitempty"`
	// Priority - Connections with a higher priority are tried first when several connections can serve a request. Defaults to 0.
	Priority float64 `json:"priority"`
	// Provider - The provider the connection sends requests to
	Provider AiGatewayProviderConnectionsUpdateOutputProvider `json:"provider"`
	// CustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
	CustomProvider *AiGatewayProviderConnectionsUpdateOutputCustomProvider `json:"custom_provider,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. the resource name of an Azure deployment
	Config map[string]any `json:"config"`
	// Features - Capabilities of the provider account behind the connection
	Features AiGatewayProviderConnectionsUpdateOutputFeatures `json:"features"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
	PricingOverride *AiGatewayProviderConnectionsUpdateOutputPricingOverride `json:"pricing_override,omitempty"`
	// CredentialHint - The last characters of the credentials, to recognize them by. The credentials themselves are never returned.
	CredentialHint *string `json:"credential_hint,omitempty"`
	// CredentialMode - The sign-in method the connection uses, one of the provider's `auth_methods` ids. `null` for providers with a single method.
	CredentialMode *string `json:"credential_mode,omitempty"`
	// ModelCount - How many catalog models the connection can serve: the models its provider offers that are in preview, active or deprecated
	ModelCount float64 `json:"model_count"`
	// IsDecisionDefault - Whether virtual models in the instance run their decision model through this connection when they don't name one. Only connections to decision model providers, such as Cloudflare Workers AI, TypeSafe or your own server, can be the default, one per provider.
	IsDecisionDefault bool `json:"is_decision_default"`
	// Status - Whether the gateway can use the connection. valid: the provider accepted the credentials at the last check. pending: the credentials have not been confirmed yet, e.g. because the provider could not be reached; the connection is still used for routing, after valid ones. invalid: the provider rejected the credentials; routing skips the connection, and it is re-checked daily for a week before it waits for new credentials. disabled: you turned the connection off; it is neither routed to nor checked.
	Status string `json:"status"`
	// ConsecutiveFailures - How many checks in a row have failed, either because the provider rejected the credentials or could not be reached. Reset by a successful check.
	ConsecutiveFailures float64 `json:"consecutive_failures"`
	// LastCheck - The latest check of the credentials with the provider. Null until the first check.
	LastCheck *AiGatewayProviderConnectionsUpdateOutputLastCheck `json:"last_check,omitempty"`
	// LastValidAt - When the provider last accepted the credentials
	LastValidAt *time.Time `json:"last_valid_at,omitempty"`
	// NextCheckAt - When the credentials are checked next. Null when no check is scheduled, e.g. for disabled or deleted connections.
	NextCheckAt *time.Time `json:"next_check_at,omitempty"`
	// DeletedAt - When the connection was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// MapAiGatewayProviderConnectionsUpdateOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsUpdateOutput.
func MapAiGatewayProviderConnectionsUpdateOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsUpdateOutput, error) {
	var v AiGatewayProviderConnectionsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsUpdateOutputToJSON serializes a AiGatewayProviderConnectionsUpdateOutput to JSON.
func MapAiGatewayProviderConnectionsUpdateOutputToJSON(v *AiGatewayProviderConnectionsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayProviderConnectionsUpdateBodyFeatures - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
type AiGatewayProviderConnectionsUpdateBodyFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr *bool `json:"zdr,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections update body pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingText - Token rates for text. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingTextCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections update body pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImage - Token rates for images. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImageCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections update body pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudio - Token rates for audio. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections update body pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideo - Token rates for video. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections update body pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections update body pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Omit to use the text rates.
	CacheWrite *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingUnits represents the ai gateway provider connections update body pricing override models pricing units type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingUnits struct {
	// Modality - The modality the price applies to
	Modality string `json:"modality"`
	// Direction - Whether the price applies to input or output
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Omit or pass null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Omit or pass null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Omit or pass null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Omit or pass null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingContextTiers `json:"context_tiers,omitempty"`
	// Units - Prices charged per unit instead of per token
	Units *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricingUnits `json:"units,omitempty"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverrideModels represents the ai gateway provider connections update body pricing override models type.
type AiGatewayProviderConnectionsUpdateBodyPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`. The model must be offered by the connection's provider.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsUpdateBodyPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsUpdateBodyPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
type AiGatewayProviderConnectionsUpdateBodyPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price in models, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models. Each model can appear only once.
	Models *[]AiGatewayProviderConnectionsUpdateBodyPricingOverrideModels `json:"models,omitempty"`
}

// AiGatewayProviderConnectionsUpdateBody represents the ai gateway provider connections update body type.
type AiGatewayProviderConnectionsUpdateBody struct {
	// Name - A name for the connection
	Name *string `json:"name,omitempty"`
	// Description - A description of the connection
	Description *string `json:"description,omitempty"`
	// Priority - Connections with a higher priority are tried first when several connections can serve a request. Between -1000 and 1000, defaults to 0.
	Priority *float64 `json:"priority,omitempty"`
	// Credentials - New credentials that replace the stored ones. Checked with the provider before they are saved, and never returned.
	Credentials *map[string]any `json:"credentials,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. { "resourceName": "my-resource" } for Azure
	Config *map[string]any `json:"config,omitempty"`
	// Features - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
	Features *AiGatewayProviderConnectionsUpdateBodyFeatures `json:"features,omitempty"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
	PricingOverride *nullable.Nullable[AiGatewayProviderConnectionsUpdateBodyPricingOverride] `json:"pricing_override,omitempty"`
}

// MapAiGatewayProviderConnectionsUpdateBodyFromJSON deserializes JSON data into a AiGatewayProviderConnectionsUpdateBody.
func MapAiGatewayProviderConnectionsUpdateBodyFromJSON(data []byte) (*AiGatewayProviderConnectionsUpdateBody, error) {
	var v AiGatewayProviderConnectionsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsUpdateBodyToJSON serializes a AiGatewayProviderConnectionsUpdateBody to JSON.
func MapAiGatewayProviderConnectionsUpdateBodyToJSON(v *AiGatewayProviderConnectionsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
