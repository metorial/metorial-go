package config

import (
	"encoding/json"
	"time"
)

// AiGatewayConfigUpdateOutputSettingsContentLogging - Storing prompts and responses.
type AiGatewayConfigUpdateOutputSettingsContentLogging struct {
	// RetentionDays - How many days stored request and response bodies are kept. Whether bodies are stored at all is set by rulesets.
	RetentionDays float64 `json:"retention_days"`
}

// AiGatewayConfigUpdateOutputSettingsMetorialModels - Models billed via Metorial.
type AiGatewayConfigUpdateOutputSettingsMetorialModels struct {
	// Enabled - Whether requests can use models billed via Metorial. Your own provider connections are always tried first.
	Enabled bool `json:"enabled"`
}

// AiGatewayConfigUpdateOutputSettingsFallbacks - Provider fallbacks
type AiGatewayConfigUpdateOutputSettingsFallbacks struct {
	// Enabled - Whether a failed request is retried with the next provider that serves the model. When disabled, only the first candidate is tried.
	Enabled bool `json:"enabled"`
}

// AiGatewayConfigUpdateOutputSettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigUpdateOutputSettingsClaude struct {
	// BackgroundModel - Preferred catalog or virtual model slug for the Haiku tier. `null` when no preference is set.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Reviewer for translated Claude Auto Mode tool calls. Returns `auto` for automatic selection, a catalog chat model slug for a specific reviewer, or `null` when disabled.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigUpdateOutputSettings - Settings for every request made through the AI gateway
type AiGatewayConfigUpdateOutputSettings struct {
	// ContentLogging - Storing prompts and responses.
	ContentLogging AiGatewayConfigUpdateOutputSettingsContentLogging `json:"content_logging"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels AiGatewayConfigUpdateOutputSettingsMetorialModels `json:"metorial_models"`
	// Fallbacks - Provider fallbacks
	Fallbacks AiGatewayConfigUpdateOutputSettingsFallbacks `json:"fallbacks"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude AiGatewayConfigUpdateOutputSettingsClaude `json:"claude"`
}

// AiGatewayConfigUpdateOutputPlanLimits represents the ai gateway config update output plan limits type.
type AiGatewayConfigUpdateOutputPlanLimits struct {
	// Metric - What the limit counts. metorial_spend_usd only counts what Metorial bills, not traffic over your own provider connections.
	Metric string `json:"metric"`
	// Amount - The most that can be used per interval
	Amount float64 `json:"amount"`
	// IntervalSeconds - The window the amount applies to
	IntervalSeconds float64 `json:"interval_seconds"`
	// Used - How much of the amount the current window has used. Requests still streaming are counted when they finish, so this can trail live traffic by a few seconds. Null when usage could not be read.
	Used *float64 `json:"used,omitempty"`
	// WindowStart - When the current window started
	WindowStart *time.Time `json:"window_start,omitempty"`
	// ResetsAt - When the current window ends and usage starts again from zero
	ResetsAt *time.Time `json:"resets_at,omitempty"`
}

// AiGatewayConfigUpdateOutputDisabled - Set when the AI gateway is disabled for the project, e.g. because it is not on your plan. Every request is rejected.
type AiGatewayConfigUpdateOutputDisabled struct {
	// Reason - Why the restriction applies
	Reason *string `json:"reason,omitempty"`
	// Since - When the restriction started
	Since time.Time `json:"since"`
}

// AiGatewayConfigUpdateOutputBillingRestriction - Set when the Metorial provider is unavailable because of billing, e.g. when you are out of credits. Requests over your own provider connections still work.
type AiGatewayConfigUpdateOutputBillingRestriction struct {
	// Reason - Why the restriction applies
	Reason *string `json:"reason,omitempty"`
	// Since - When the restriction started
	Since time.Time `json:"since"`
}

// AiGatewayConfigUpdateOutput represents the ai gateway config update output type.
type AiGatewayConfigUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// LogRetentionDays - How many days inference logs (metadata, usage and cost, without content) are kept. Usage timelines are built from these logs, so they reach back no further.
	LogRetentionDays float64 `json:"log_retention_days"`
	// Settings - Settings for every request made through the AI gateway
	Settings AiGatewayConfigUpdateOutputSettings `json:"settings"`
	// PlanLimits - Limits from your Metorial plan. They apply to all of the project's instances combined.
	PlanLimits []AiGatewayConfigUpdateOutputPlanLimits `json:"plan_limits"`
	// Disabled - Set when the AI gateway is disabled for the project, e.g. because it is not on your plan. Every request is rejected.
	Disabled *AiGatewayConfigUpdateOutputDisabled `json:"disabled,omitempty"`
	// BillingRestriction - Set when the Metorial provider is unavailable because of billing, e.g. when you are out of credits. Requests over your own provider connections still work.
	BillingRestriction *AiGatewayConfigUpdateOutputBillingRestriction `json:"billing_restriction,omitempty"`
	// InferenceUrl - The base URL to send inference requests to with an AI gateway token, e.g. for OpenAI and Anthropic SDKs. Null when this installation does not expose the gateway publicly.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayConfigUpdateOutputFromJSON deserializes JSON data into a AiGatewayConfigUpdateOutput.
func MapAiGatewayConfigUpdateOutputFromJSON(data []byte) (*AiGatewayConfigUpdateOutput, error) {
	var v AiGatewayConfigUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayConfigUpdateOutputToJSON serializes a AiGatewayConfigUpdateOutput to JSON.
func MapAiGatewayConfigUpdateOutputToJSON(v *AiGatewayConfigUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayConfigUpdateBodySettingsContentLogging - How long stored prompts and responses are kept. Turning storage on is a rule in a ruleset. Applies to requests made after the change.
type AiGatewayConfigUpdateBodySettingsContentLogging struct {
	// RetentionDays - How many days stored bodies are kept, from 1 to 90. Defaults to 7.
	RetentionDays *float64 `json:"retention_days,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsMetorialModels - Models billed via Metorial.
type AiGatewayConfigUpdateBodySettingsMetorialModels struct {
	// Enabled - Allow requests to use models billed via Metorial. Your own provider connections are always tried first.
	Enabled *bool `json:"enabled,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsFallbacks - Provider fallbacks
type AiGatewayConfigUpdateBodySettingsFallbacks struct {
	// Enabled - Retry a failed request with the next provider that serves the model. When disabled, only the first candidate is tried.
	Enabled *bool `json:"enabled,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigUpdateBodySettingsClaude struct {
	// BackgroundModel - Catalog or virtual model slug to recommend for the Haiku tier when the token can access it. Set to `null` to clear the preference.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Use `auto` to choose an eligible reviewer, a catalog chat model slug to pin one, or `null` to disable gateway review. On translated Claude Auto Mode requests, reviews send tool arguments and selected context to the reviewer and incur additional usage.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigUpdateBodySettings - The settings to change. Fields you omit keep their current value.
type AiGatewayConfigUpdateBodySettings struct {
	// ContentLogging - How long stored prompts and responses are kept. Turning storage on is a rule in a ruleset. Applies to requests made after the change.
	ContentLogging *AiGatewayConfigUpdateBodySettingsContentLogging `json:"content_logging,omitempty"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels *AiGatewayConfigUpdateBodySettingsMetorialModels `json:"metorial_models,omitempty"`
	// Fallbacks - Provider fallbacks
	Fallbacks *AiGatewayConfigUpdateBodySettingsFallbacks `json:"fallbacks,omitempty"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude *AiGatewayConfigUpdateBodySettingsClaude `json:"claude,omitempty"`
}

// AiGatewayConfigUpdateBody represents the ai gateway config update body type.
type AiGatewayConfigUpdateBody struct {
	// LogRetentionDays - How many days inference logs are kept, from 1 to 400. Usage timelines reach back no further. Applies to requests made after the change.
	LogRetentionDays *float64 `json:"log_retention_days,omitempty"`
	// Settings - The settings to change. Fields you omit keep their current value.
	Settings *AiGatewayConfigUpdateBodySettings `json:"settings,omitempty"`
}

// MapAiGatewayConfigUpdateBodyFromJSON deserializes JSON data into a AiGatewayConfigUpdateBody.
func MapAiGatewayConfigUpdateBodyFromJSON(data []byte) (*AiGatewayConfigUpdateBody, error) {
	var v AiGatewayConfigUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayConfigUpdateBodyToJSON serializes a AiGatewayConfigUpdateBody to JSON.
func MapAiGatewayConfigUpdateBodyToJSON(v *AiGatewayConfigUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
