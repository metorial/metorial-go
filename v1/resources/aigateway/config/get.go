package config

import (
	"encoding/json"
	"time"
)

// AiGatewayConfigGetOutputSettingsContentLogging - Storing prompts and responses.
type AiGatewayConfigGetOutputSettingsContentLogging struct {
	// RetentionDays - How many days stored request and response bodies are kept. Whether bodies are stored at all is set by rulesets.
	RetentionDays float64 `json:"retention_days"`
}

// AiGatewayConfigGetOutputSettingsMetorialModels - Models billed via Metorial.
type AiGatewayConfigGetOutputSettingsMetorialModels struct {
	// Enabled - Whether requests can use models billed via Metorial. Your own provider connections are always tried first.
	Enabled bool `json:"enabled"`
}

// AiGatewayConfigGetOutputSettingsFallbacks - Provider fallbacks
type AiGatewayConfigGetOutputSettingsFallbacks struct {
	// Enabled - Whether a failed request is retried with the next provider that serves the model. When disabled, only the first candidate is tried.
	Enabled bool `json:"enabled"`
}

// AiGatewayConfigGetOutputSettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigGetOutputSettingsClaude struct {
	// BackgroundModel - Preferred catalog or virtual model slug for the Haiku tier. `null` when no preference is set.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Reviewer for translated Claude Auto Mode tool calls. Returns `auto` for automatic selection, a catalog chat model slug for a specific reviewer, or `null` when disabled.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigGetOutputSettings - Settings for every request made through the AI gateway
type AiGatewayConfigGetOutputSettings struct {
	// ContentLogging - Storing prompts and responses.
	ContentLogging AiGatewayConfigGetOutputSettingsContentLogging `json:"content_logging"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels AiGatewayConfigGetOutputSettingsMetorialModels `json:"metorial_models"`
	// Fallbacks - Provider fallbacks
	Fallbacks AiGatewayConfigGetOutputSettingsFallbacks `json:"fallbacks"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude AiGatewayConfigGetOutputSettingsClaude `json:"claude"`
}

// AiGatewayConfigGetOutputPlanLimits represents the ai gateway config get output plan limits type.
type AiGatewayConfigGetOutputPlanLimits struct {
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

// AiGatewayConfigGetOutputDisabled - Set when the AI gateway is disabled for the project, e.g. because it is not on your plan. Every request is rejected.
type AiGatewayConfigGetOutputDisabled struct {
	// Reason - Why the restriction applies
	Reason *string `json:"reason,omitempty"`
	// Since - When the restriction started
	Since time.Time `json:"since"`
}

// AiGatewayConfigGetOutputBillingRestriction - Set when the Metorial provider is unavailable because of billing, e.g. when you are out of credits. Requests over your own provider connections still work.
type AiGatewayConfigGetOutputBillingRestriction struct {
	// Reason - Why the restriction applies
	Reason *string `json:"reason,omitempty"`
	// Since - When the restriction started
	Since time.Time `json:"since"`
}

// AiGatewayConfigGetOutput represents the ai gateway config get output type.
type AiGatewayConfigGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// LogRetentionDays - How many days inference logs (metadata, usage and cost, without content) are kept. Usage timelines are built from these logs, so they reach back no further.
	LogRetentionDays float64 `json:"log_retention_days"`
	// Settings - Settings for every request made through the AI gateway
	Settings AiGatewayConfigGetOutputSettings `json:"settings"`
	// PlanLimits - Limits from your Metorial plan. They apply to all of the project's instances combined.
	PlanLimits []AiGatewayConfigGetOutputPlanLimits `json:"plan_limits"`
	// Disabled - Set when the AI gateway is disabled for the project, e.g. because it is not on your plan. Every request is rejected.
	Disabled *AiGatewayConfigGetOutputDisabled `json:"disabled,omitempty"`
	// BillingRestriction - Set when the Metorial provider is unavailable because of billing, e.g. when you are out of credits. Requests over your own provider connections still work.
	BillingRestriction *AiGatewayConfigGetOutputBillingRestriction `json:"billing_restriction,omitempty"`
	// InferenceUrl - The base URL to send inference requests to with an AI gateway token, e.g. for OpenAI and Anthropic SDKs. Null when this installation does not expose the gateway publicly.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// MapAiGatewayConfigGetOutputFromJSON deserializes JSON data into a AiGatewayConfigGetOutput.
func MapAiGatewayConfigGetOutputFromJSON(data []byte) (*AiGatewayConfigGetOutput, error) {
	var v AiGatewayConfigGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayConfigGetOutputToJSON serializes a AiGatewayConfigGetOutput to JSON.
func MapAiGatewayConfigGetOutputToJSON(v *AiGatewayConfigGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
