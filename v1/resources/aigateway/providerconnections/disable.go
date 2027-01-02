package providerconnections

import (
	"encoding/json"
	"time"
)

// AiGatewayProviderConnectionsDisableOutputProvider - The provider the connection sends requests to
type AiGatewayProviderConnectionsDisableOutputProvider struct {
	// Id - The provider's unique identifier
	Id string `json:"id"`
	// Slug - The provider's slug, e.g. openai or anthropic
	Slug string `json:"slug"`
	// Name - The provider's display name
	Name string `json:"name"`
}

// AiGatewayProviderConnectionsDisableOutputCustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
type AiGatewayProviderConnectionsDisableOutputCustomProvider struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Dialect - The API the custom provider speaks
	Dialect string `json:"dialect"`
}

// AiGatewayProviderConnectionsDisableOutputFeatures - Capabilities of the provider account behind the connection
type AiGatewayProviderConnectionsDisableOutputFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr bool `json:"zdr"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections disable output pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections disable output pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections disable output pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections disable output pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections disable output pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections disable output pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingUnits represents the ai gateway provider connections disable output pricing override models pricing units type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRatesCacheWrite represents the ai gateway provider connections disable output pricing override models pricing conditions rates cache write type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRates represents the ai gateway provider connections disable output pricing override models pricing conditions rates type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditions represents the ai gateway provider connections disable output pricing override models pricing conditions type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                                               `json:"description"`
	Modality    string                                                                               `json:"modality"`
	Rates       AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditionsRates `json:"rates"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricingConditions `json:"conditions"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverrideModels represents the ai gateway provider connections disable output pricing override models type.
type AiGatewayProviderConnectionsDisableOutputPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsDisableOutputPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsDisableOutputPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
type AiGatewayProviderConnectionsDisableOutputPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price below, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models, sorted by model slug.
	Models []AiGatewayProviderConnectionsDisableOutputPricingOverrideModels `json:"models"`
}

// AiGatewayProviderConnectionsDisableOutputLastCheck - The latest check of the credentials with the provider. Null until the first check.
type AiGatewayProviderConnectionsDisableOutputLastCheck struct {
	// Status - What the check found: valid if the provider accepted the credentials, invalid if it rejected them, unreachable if it could not be reached or answered with an error
	Status string `json:"status"`
	// Message - Why the check failed, e.g. the error the provider returned. Null after a successful check.
	Message *string `json:"message,omitempty"`
	// CheckedAt - When the check ran
	CheckedAt time.Time `json:"checked_at"`
}

// AiGatewayProviderConnectionsDisableOutput represents the ai gateway provider connections disable output type.
type AiGatewayProviderConnectionsDisableOutput struct {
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
	Provider AiGatewayProviderConnectionsDisableOutputProvider `json:"provider"`
	// CustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
	CustomProvider *AiGatewayProviderConnectionsDisableOutputCustomProvider `json:"custom_provider,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. the resource name of an Azure deployment
	Config map[string]any `json:"config"`
	// Features - Capabilities of the provider account behind the connection
	Features AiGatewayProviderConnectionsDisableOutputFeatures `json:"features"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
	PricingOverride *AiGatewayProviderConnectionsDisableOutputPricingOverride `json:"pricing_override,omitempty"`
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
	LastCheck *AiGatewayProviderConnectionsDisableOutputLastCheck `json:"last_check,omitempty"`
	// LastValidAt - When the provider last accepted the credentials
	LastValidAt *time.Time `json:"last_valid_at,omitempty"`
	// NextCheckAt - When the credentials are checked next. Null when no check is scheduled, e.g. for disabled or deleted connections.
	NextCheckAt *time.Time `json:"next_check_at,omitempty"`
	// DeletedAt - When the connection was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// MapAiGatewayProviderConnectionsDisableOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsDisableOutput.
func MapAiGatewayProviderConnectionsDisableOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsDisableOutput, error) {
	var v AiGatewayProviderConnectionsDisableOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsDisableOutputToJSON serializes a AiGatewayProviderConnectionsDisableOutput to JSON.
func MapAiGatewayProviderConnectionsDisableOutputToJSON(v *AiGatewayProviderConnectionsDisableOutput) ([]byte, error) {
	return json.Marshal(v)
}
