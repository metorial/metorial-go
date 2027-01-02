package config

import (
	"encoding/json"
	"time"
)

// AiGatewayConfigGetOutputSettingsContentLogging - Request logging and content retention.
type AiGatewayConfigGetOutputSettingsContentLogging struct {
	// RequireLogPersistence - When enabled, the gateway waits for the request log before confirming success. Streaming can start before the log is stored.
	RequireLogPersistence bool `json:"require_log_persistence"`
	// RetentionDays - How many days stored request and response bodies are kept. Whether bodies are stored at all is set by rulesets.
	RetentionDays float64 `json:"retention_days"`
}

// AiGatewayConfigGetOutputSettingsDataRoutingPrivateDecisions represents the ai gateway config get output settings data routing private decisions type.
type AiGatewayConfigGetOutputSettingsDataRoutingPrivateDecisions struct {
	// ConnectionId - Self-hosted decision model connection in this instance.
	ConnectionId string `json:"connection_id"`
	// BaseUrl - Classifier endpoint reviewed when these settings were saved.
	BaseUrl string `json:"base_url"`
	// Model - Classifier model reviewed when these settings were saved.
	Model string `json:"model"`
	// Region - Region declared for the classifier. A `null` region excludes it from requests with region restrictions.
	Region *string `json:"region,omitempty"`
	// EstimatedCostUsd - Estimated USD per classifier call for cost reports and request limits. A `null` estimate excludes the classifier from requests with a cost cap.
	EstimatedCostUsd *float64 `json:"estimated_cost_usd,omitempty"`
}

// AiGatewayConfigGetOutputSettingsDataRouting - Destination restrictions and self-hosted classifier settings.
type AiGatewayConfigGetOutputSettingsDataRouting struct {
	// AllowedConnectionIds - Approved customer connections. An empty list blocks all destinations. `null` leaves the choice unrestricted by this setting.
	AllowedConnectionIds *[]string `json:"allowed_connection_ids,omitempty"`
	// AllowedRegions - AWS and Google Cloud regions allowed for inference, classification and remote lookups. An empty list blocks all regions. `null` means no region restriction.
	AllowedRegions *[]string `json:"allowed_regions,omitempty"`
	// PrivateDecisions - Settings for self-hosted classifier connections.
	PrivateDecisions []AiGatewayConfigGetOutputSettingsDataRoutingPrivateDecisions `json:"private_decisions"`
}

// AiGatewayConfigGetOutputSettingsToolRoutingRulesTarget - Read-only endpoint called by the gateway. `null` means the client runs the tool.
type AiGatewayConfigGetOutputSettingsToolRoutingRulesTarget struct {
	// Transport - Use JSON over HTTP for `api` or MCP Streamable HTTP for `mcp`.
	Transport string `json:"transport"`
	// Url - Endpoint that receives the lookup query.
	Url string `json:"url"`
	// Authenticated - The gateway sends a bearer token with each lookup when enabled.
	Authenticated bool `json:"authenticated"`
	// Region - Region declared for the endpoint. A `null` region excludes it from requests with region restrictions.
	Region *string `json:"region,omitempty"`
	// DelegateGateway - The lookup receives `x-metorial-gateway-token` and `x-metorial-gateway-model` headers to call the same model once on the caller’s behalf.
	DelegateGateway bool `json:"delegate_gateway"`
}

// AiGatewayConfigGetOutputSettingsToolRoutingRules represents the ai gateway config get output settings tool routing rules type.
type AiGatewayConfigGetOutputSettingsToolRoutingRules struct {
	// Prefix - Literal text at the beginning of a user message. Matching ignores case.
	Prefix string `json:"prefix"`
	// Intent - When the decision model should choose this lookup. `null` means the rule only matches by prefix.
	Intent *string `json:"intent,omitempty"`
	// Tool - Client or MCP tool to call, or the name of the API lookup.
	Tool string `json:"tool"`
	// Target - Read-only endpoint called by the gateway. `null` means the client runs the tool.
	Target *AiGatewayConfigGetOutputSettingsToolRoutingRulesTarget `json:"target,omitempty"`
	// RulesetId - Ruleset required for this lookup. `null` means the rule applies to everyone.
	RulesetId *string `json:"ruleset_id,omitempty"`
}

// AiGatewayConfigGetOutputSettingsToolRouting - Lookups that can answer a request before model inference.
type AiGatewayConfigGetOutputSettingsToolRouting struct {
	// Rules - The first matching prefix wins. When no prefix matches, a self-hosted decision model can choose among the intents in order.
	Rules []AiGatewayConfigGetOutputSettingsToolRoutingRules `json:"rules"`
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

// AiGatewayConfigGetOutputSettingsLimits - How limits are enforced.
type AiGatewayConfigGetOutputSettingsLimits struct {
	// WhenUnavailable - What happens to a request when its limits cannot be checked. `allow` lets it through. `block` rejects it with a 503 `limits_unavailable` error before a provider is called.
	WhenUnavailable string `json:"when_unavailable"`
}

// AiGatewayConfigGetOutputSettingsChatgptWork - ChatGPT Work desktop routing.
type AiGatewayConfigGetOutputSettingsChatgptWork struct {
	// TitleModel - Catalog or virtual model slug for ChatGPT Work desktop titles. Returns `null` when the app chooses the model.
	TitleModel *string `json:"title_model,omitempty"`
}

// AiGatewayConfigGetOutputSettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigGetOutputSettingsClaude struct {
	// BackgroundModel - Preferred catalog or virtual model slug for the Haiku tier. `null` when no preference is set.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Reviewer for translated Claude Auto Mode tool calls. Returns `auto` for automatic selection, a catalog chat model slug for a specific reviewer, or `null` when disabled.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigGetOutputSettingsCostReportingGroups represents the ai gateway config get output settings cost reporting groups type.
type AiGatewayConfigGetOutputSettingsCostReportingGroups struct {
	// ConsumerGroupId - Consumer group that costs are assigned to.
	ConsumerGroupId string `json:"consumer_group_id"`
	// Name - Display name.
	Name string `json:"name"`
	// AllowedCaseCodes - Codes approved for company sign-in when a code is required. `null` without inference log read access.
	AllowedCaseCodes *[]string `json:"allowed_case_codes,omitempty"`
	// CostCenter - Cost center saved with each request of this group. `null` when it has none.
	CostCenter *string `json:"cost_center,omitempty"`
}

// AiGatewayConfigGetOutputSettingsCostReporting - How the gateway assigns case codes and consumer groups to new requests.
type AiGatewayConfigGetOutputSettingsCostReporting struct {
	// GatewayFeeUsd - Fee in USD per successful user generation. Excludes cache hits and client lookups. Changes apply only to new requests.
	GatewayFeeUsd float64 `json:"gateway_fee_usd"`
	// RequireTokenCaseCode - Requires an assigned token code or an approved code from the first matching company sign-in group.
	RequireTokenCaseCode bool `json:"require_token_case_code"`
	// Groups - Consumer groups in order of precedence. The cost of a request goes to the first group its consumer is in. Deleted groups are left out.
	Groups []AiGatewayConfigGetOutputSettingsCostReportingGroups `json:"groups"`
}

// AiGatewayConfigGetOutputSettingsModelChanges - What a virtual model needs before its models change.
type AiGatewayConfigGetOutputSettingsModelChanges struct {
	// ComparisonRequired - Whether a model may answer a route's requests only after passing a comparison with the model that answers them now. A new rule in front, a new order or a short decision time limit can still move requests to a model that is already live for others, but never to one that was not compared.
	ComparisonRequired bool `json:"comparison_required"`
	// ApprovedSuiteKey - Required comparison suite. When set, administrators cannot skip comparisons. `null` allows administrators to approve new cases.
	ApprovedSuiteKey *string `json:"approved_suite_key,omitempty"`
	// MinQuality - Lowest average quality a model needs, from 0 to 100.
	MinQuality float64 `json:"min_quality"`
	// MaxQualityDrop - How many points a model may score below the model it is compared with.
	MaxQualityDrop float64 `json:"max_quality_drop"`
	// MaxP95Ms - Highest 95th percentile latency a model may have, in milliseconds. `null` when latency is not checked.
	MaxP95Ms *float64 `json:"max_p95_ms,omitempty"`
	// MinCases - Fewest cases a comparison needs to count.
	MinCases float64 `json:"min_cases"`
	// MaxAgeDays - How many days a comparison counts.
	MaxAgeDays float64 `json:"max_age_days"`
}

// AiGatewayConfigGetOutputSettings - Settings for every request made through the AI gateway
type AiGatewayConfigGetOutputSettings struct {
	// ContentLogging - Request logging and content retention.
	ContentLogging AiGatewayConfigGetOutputSettingsContentLogging `json:"content_logging"`
	// DataRouting - Destination restrictions and self-hosted classifier settings.
	DataRouting AiGatewayConfigGetOutputSettingsDataRouting `json:"data_routing"`
	// ToolRouting - Lookups that can answer a request before model inference.
	ToolRouting AiGatewayConfigGetOutputSettingsToolRouting `json:"tool_routing"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels AiGatewayConfigGetOutputSettingsMetorialModels `json:"metorial_models"`
	// Fallbacks - Provider fallbacks
	Fallbacks AiGatewayConfigGetOutputSettingsFallbacks `json:"fallbacks"`
	// Limits - How limits are enforced.
	Limits AiGatewayConfigGetOutputSettingsLimits `json:"limits"`
	// ChatgptWork - ChatGPT Work desktop routing.
	ChatgptWork AiGatewayConfigGetOutputSettingsChatgptWork `json:"chatgpt_work"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude AiGatewayConfigGetOutputSettingsClaude `json:"claude"`
	// CostReporting - How the gateway assigns case codes and consumer groups to new requests.
	CostReporting AiGatewayConfigGetOutputSettingsCostReporting `json:"cost_reporting"`
	// ModelChanges - What a virtual model needs before its models change.
	ModelChanges AiGatewayConfigGetOutputSettingsModelChanges `json:"model_changes"`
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
