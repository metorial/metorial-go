package providerconnections

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayProviderConnectionsCreateOutputProvider - The provider the connection sends requests to
type AiGatewayProviderConnectionsCreateOutputProvider struct {
	// Id - The provider's unique identifier
	Id string `json:"id"`
	// Slug - The provider's slug, e.g. openai or anthropic
	Slug string `json:"slug"`
	// Name - The provider's display name
	Name string `json:"name"`
}

// AiGatewayProviderConnectionsCreateOutputCustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
type AiGatewayProviderConnectionsCreateOutputCustomProvider struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Dialect - The API the custom provider speaks
	Dialect string `json:"dialect"`
}

// AiGatewayProviderConnectionsCreateOutputFeatures - Capabilities of the provider account behind the connection
type AiGatewayProviderConnectionsCreateOutputFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr bool `json:"zdr"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections create output pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections create output pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections create output pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections create output pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections create output pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections create output pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingUnits represents the ai gateway provider connections create output pricing override models pricing units type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite represents the ai gateway provider connections create output pricing override models pricing conditions rates cache write type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRates represents the ai gateway provider connections create output pricing override models pricing conditions rates type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditions represents the ai gateway provider connections create output pricing override models pricing conditions type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                                              `json:"description"`
	Modality    string                                                                              `json:"modality"`
	Rates       AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditionsRates `json:"rates"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricingConditions `json:"conditions"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverrideModels represents the ai gateway provider connections create output pricing override models type.
type AiGatewayProviderConnectionsCreateOutputPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsCreateOutputPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsCreateOutputPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
type AiGatewayProviderConnectionsCreateOutputPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price below, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models, sorted by model slug.
	Models []AiGatewayProviderConnectionsCreateOutputPricingOverrideModels `json:"models"`
}

// AiGatewayProviderConnectionsCreateOutputLastCheck - The latest check of the credentials with the provider. Null until the first check.
type AiGatewayProviderConnectionsCreateOutputLastCheck struct {
	// Status - What the check found: valid if the provider accepted the credentials, invalid if it rejected them, unreachable if it could not be reached or answered with an error
	Status string `json:"status"`
	// Message - Why the check failed, e.g. the error the provider returned. Null after a successful check.
	Message *string `json:"message,omitempty"`
	// CheckedAt - When the check ran
	CheckedAt time.Time `json:"checked_at"`
}

// AiGatewayProviderConnectionsCreateOutput represents the ai gateway provider connections create output type.
type AiGatewayProviderConnectionsCreateOutput struct {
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
	Provider AiGatewayProviderConnectionsCreateOutputProvider `json:"provider"`
	// CustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
	CustomProvider *AiGatewayProviderConnectionsCreateOutputCustomProvider `json:"custom_provider,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. the resource name of an Azure deployment
	Config map[string]any `json:"config"`
	// Features - Capabilities of the provider account behind the connection
	Features AiGatewayProviderConnectionsCreateOutputFeatures `json:"features"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
	PricingOverride *AiGatewayProviderConnectionsCreateOutputPricingOverride `json:"pricing_override,omitempty"`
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
	LastCheck *AiGatewayProviderConnectionsCreateOutputLastCheck `json:"last_check,omitempty"`
	// LastValidAt - When the provider last accepted the credentials
	LastValidAt *time.Time `json:"last_valid_at,omitempty"`
	// NextCheckAt - When the credentials are checked next. Null when no check is scheduled, e.g. for disabled or deleted connections.
	NextCheckAt *time.Time `json:"next_check_at,omitempty"`
	// DeletedAt - When the connection was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// MapAiGatewayProviderConnectionsCreateOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsCreateOutput.
func MapAiGatewayProviderConnectionsCreateOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsCreateOutput, error) {
	var v AiGatewayProviderConnectionsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsCreateOutputToJSON serializes a AiGatewayProviderConnectionsCreateOutput to JSON.
func MapAiGatewayProviderConnectionsCreateOutputToJSON(v *AiGatewayProviderConnectionsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayProviderConnectionsCreateBodyFeatures - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
type AiGatewayProviderConnectionsCreateBodyFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr *bool `json:"zdr,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections create body pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingText - Token rates for text. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingTextCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections create body pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImage - Token rates for images. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImageCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections create body pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudio - Token rates for audio. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections create body pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideo - Token rates for video. Omit or pass null when the modality is not priced per token.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write,omitempty"`
	// Reasoning - USD per million reasoning tokens. Omit or pass null to bill reasoning as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections create body pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections create body pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Omit to use the text rates.
	CacheWrite *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingUnits represents the ai gateway provider connections create body pricing override models pricing units type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingUnits struct {
	// Modality - The modality the price applies to
	Modality string `json:"modality"`
	// Direction - Whether the price applies to input or output
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Omit or pass null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Omit or pass null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Omit or pass null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Omit or pass null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingContextTiers `json:"context_tiers,omitempty"`
	// Units - Prices charged per unit instead of per token
	Units *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricingUnits `json:"units,omitempty"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverrideModels represents the ai gateway provider connections create body pricing override models type.
type AiGatewayProviderConnectionsCreateBodyPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`. The model must be offered by the connection's provider.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsCreateBodyPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsCreateBodyPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
type AiGatewayProviderConnectionsCreateBodyPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price in models, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models. Each model can appear only once.
	Models *[]AiGatewayProviderConnectionsCreateBodyPricingOverrideModels `json:"models,omitempty"`
}

// AiGatewayProviderConnectionsCreateBody represents the ai gateway provider connections create body type.
type AiGatewayProviderConnectionsCreateBody struct {
	// Provider - The slug of the provider to connect, e.g. openai or anthropic, or the slug or ID of a custom provider
	Provider string `json:"provider"`
	// ConnectionId - The `connection_id` from the federation setup endpoint, for a connection that signs in through identity federation.
	ConnectionId *string `json:"connection_id,omitempty"`
	// Name - A name for the connection. Defaults to the provider's name, with a number added when another connection already uses it.
	Name *string `json:"name,omitempty"`
	// Description - A description of the connection
	Description *string `json:"description,omitempty"`
	// Priority - Connections with a higher priority are tried first when several connections can serve a request. Between -1000 and 1000, defaults to 0.
	Priority *float64 `json:"priority,omitempty"`
	// Credentials - Credentials for the provider. `mode` picks the sign-in method of a provider with several. A custom provider takes `headers` and `queryParams` maps sent with every request. Checked with the provider before they are saved, stored encrypted and never returned.
	Credentials map[string]any `json:"credentials"`
	// Config - Provider-specific settings that are not secret, e.g. { "resourceName": "my-resource" } for Azure
	Config *map[string]any `json:"config,omitempty"`
	// Features - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
	Features *AiGatewayProviderConnectionsCreateBodyFeatures `json:"features,omitempty"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
	PricingOverride *nullable.Nullable[AiGatewayProviderConnectionsCreateBodyPricingOverride] `json:"pricing_override,omitempty"`
}

// MapAiGatewayProviderConnectionsCreateBodyFromJSON deserializes JSON data into a AiGatewayProviderConnectionsCreateBody.
func MapAiGatewayProviderConnectionsCreateBodyFromJSON(data []byte) (*AiGatewayProviderConnectionsCreateBody, error) {
	var v AiGatewayProviderConnectionsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsCreateBodyToJSON serializes a AiGatewayProviderConnectionsCreateBody to JSON.
func MapAiGatewayProviderConnectionsCreateBodyToJSON(v *AiGatewayProviderConnectionsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
