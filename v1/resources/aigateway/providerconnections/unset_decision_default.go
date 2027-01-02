package providerconnections

import (
	"encoding/json"
	"time"
)

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputProvider - The provider the connection sends requests to
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputProvider struct {
	// Id - The provider's unique identifier
	Id string `json:"id"`
	// Slug - The provider's slug, e.g. openai or anthropic
	Slug string `json:"slug"`
	// Name - The provider's display name
	Name string `json:"name"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputCustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputCustomProvider struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance.
	Slug string `json:"slug"`
	// Dialect - The API the custom provider speaks
	Dialect string `json:"dialect"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputFeatures - Capabilities of the provider account behind the connection
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputFeatures struct {
	// Zdr - Whether the provider account does not retain prompts or completions. Requests that require zero data retention only route to connections with it enabled.
	Zdr bool `json:"zdr"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingTextCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing text cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingTextCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingText - Token rates for text. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingText struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingTextCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImageCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing image cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImageCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImage - Token rates for images. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImage struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImageCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudioCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing audio cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudioCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudio - Token rates for audio. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudio struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudioCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideoCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing video cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideoCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideo - Token rates for video. Null when the modality is not priced per token.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideo struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideoCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiersCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing context tiers cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiersCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiers represents the ai gateway provider connections unset decision default output pricing override models pricing context tiers type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiers struct {
	// MinInputTokens - The tier applies to requests with at least this many input tokens
	MinInputTokens float64 `json:"min_input_tokens"`
	// Input - USD per million input tokens in this tier
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens in this tier
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million cached input tokens in this tier
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates in this tier, by cache lifetime. Empty when the text rates apply.
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiersCacheWrite `json:"cache_write"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingUnits represents the ai gateway provider connections unset decision default output pricing override models pricing units type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingUnits struct {
	Modality  string `json:"modality"`
	Direction string `json:"direction"`
	// Unit - What is counted, e.g. image or second
	Unit string `json:"unit"`
	// Price - USD per unit
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRatesCacheWrite represents the ai gateway provider connections unset decision default output pricing override models pricing conditions rates cache write type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRatesCacheWrite struct {
	// Ttl - The cache lifetime this rate applies to, e.g. 5m or 1h
	Ttl *string `json:"ttl,omitempty"`
	// Price - USD per million tokens written to the prompt cache
	Price float64 `json:"price"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRates represents the ai gateway provider connections unset decision default output pricing override models pricing conditions rates type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRates struct {
	// Input - USD per million input tokens
	Input *float64 `json:"input,omitempty"`
	// Output - USD per million output tokens
	Output *float64 `json:"output,omitempty"`
	// CacheRead - USD per million input tokens read from the prompt cache
	CacheRead *float64 `json:"cache_read,omitempty"`
	// CacheWrite - Prompt cache write rates, by cache lifetime
	CacheWrite []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRatesCacheWrite `json:"cache_write"`
	// Reasoning - USD per million reasoning tokens. Null when reasoning is billed as output.
	Reasoning *float64 `json:"reasoning,omitempty"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditions represents the ai gateway provider connections unset decision default output pricing override models pricing conditions type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditions struct {
	// Label - A short name for the condition
	Label string `json:"label"`
	// Description - When the condition applies
	Description string                                                                                            `json:"description"`
	Modality    string                                                                                            `json:"modality"`
	Rates       AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditionsRates `json:"rates"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricing - Prices in USD. Token rates are per million tokens.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricing struct {
	// Currency - The currency of every price
	Currency string `json:"currency"`
	// Text - Token rates for text. Null when the modality is not priced per token.
	Text *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingText `json:"text,omitempty"`
	// Image - Token rates for images. Null when the modality is not priced per token.
	Image *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingImage `json:"image,omitempty"`
	// Audio - Token rates for audio. Null when the modality is not priced per token.
	Audio *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingAudio `json:"audio,omitempty"`
	// Video - Token rates for video. Null when the modality is not priced per token.
	Video *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingVideo `json:"video,omitempty"`
	// ContextTiers - Rates that replace the text rates for long prompts
	ContextTiers []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingContextTiers `json:"context_tiers"`
	// Units - Prices charged per unit instead of per token
	Units []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingUnits `json:"units"`
	// WebSearchPer1K - USD per thousand web searches
	WebSearchPer1K *float64 `json:"web_search_per_1k,omitempty"`
	// Conditions - Rates that apply only under the described conditions
	Conditions []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricingConditions `json:"conditions"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModels represents the ai gateway provider connections unset decision default output pricing override models type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModels struct {
	// Model - The slug of the model, e.g. `anthropic/claude-sonnet-5`.
	Model string `json:"model"`
	// Pricing - Prices in USD. Token rates are per million tokens.
	Pricing AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModelsPricing `json:"pricing"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverride struct {
	// Multiplier - Factor applied to the catalog price of every model without its own price below, e.g. 0.8 for a 20% discount
	Multiplier *float64 `json:"multiplier,omitempty"`
	// Models - Prices that replace the catalog price of single models, sorted by model slug.
	Models []AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverrideModels `json:"models"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutputLastCheck - The latest check of the credentials with the provider. Null until the first check.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutputLastCheck struct {
	// Status - What the check found: valid if the provider accepted the credentials, invalid if it rejected them, unreachable if it could not be reached or answered with an error
	Status string `json:"status"`
	// Message - Why the check failed, e.g. the error the provider returned. Null after a successful check.
	Message *string `json:"message,omitempty"`
	// CheckedAt - When the check ran
	CheckedAt time.Time `json:"checked_at"`
}

// AiGatewayProviderConnectionsUnsetDecisionDefaultOutput represents the ai gateway provider connections unset decision default output type.
type AiGatewayProviderConnectionsUnsetDecisionDefaultOutput struct {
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
	Provider AiGatewayProviderConnectionsUnsetDecisionDefaultOutputProvider `json:"provider"`
	// CustomProvider - The custom provider the connection belongs to. Null for connections to catalog providers.
	CustomProvider *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputCustomProvider `json:"custom_provider,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. the resource name of an Azure deployment
	Config map[string]any `json:"config"`
	// Features - Capabilities of the provider account behind the connection
	Features AiGatewayProviderConnectionsUnsetDecisionDefaultOutputFeatures `json:"features"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Null to use catalog prices.
	PricingOverride *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputPricingOverride `json:"pricing_override,omitempty"`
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
	LastCheck *AiGatewayProviderConnectionsUnsetDecisionDefaultOutputLastCheck `json:"last_check,omitempty"`
	// LastValidAt - When the provider last accepted the credentials
	LastValidAt *time.Time `json:"last_valid_at,omitempty"`
	// NextCheckAt - When the credentials are checked next. Null when no check is scheduled, e.g. for disabled or deleted connections.
	NextCheckAt *time.Time `json:"next_check_at,omitempty"`
	// DeletedAt - When the connection was deleted
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// MapAiGatewayProviderConnectionsUnsetDecisionDefaultOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsUnsetDecisionDefaultOutput.
func MapAiGatewayProviderConnectionsUnsetDecisionDefaultOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsUnsetDecisionDefaultOutput, error) {
	var v AiGatewayProviderConnectionsUnsetDecisionDefaultOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsUnsetDecisionDefaultOutputToJSON serializes a AiGatewayProviderConnectionsUnsetDecisionDefaultOutput to JSON.
func MapAiGatewayProviderConnectionsUnsetDecisionDefaultOutputToJSON(v *AiGatewayProviderConnectionsUnsetDecisionDefaultOutput) ([]byte, error) {
	return json.Marshal(v)
}
