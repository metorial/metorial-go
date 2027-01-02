package config

import (
	"encoding/json"
	"time"
)

// AiGatewayConfigUpdateOutputSettingsContentLogging - Request logging and content retention.
type AiGatewayConfigUpdateOutputSettingsContentLogging struct {
	// RequireLogPersistence - When enabled, the gateway waits for the request log before confirming success. Streaming can start before the log is stored.
	RequireLogPersistence bool `json:"require_log_persistence"`
	// RetentionDays - How many days stored request and response bodies are kept. Whether bodies are stored at all is set by rulesets.
	RetentionDays float64 `json:"retention_days"`
}

// AiGatewayConfigUpdateOutputSettingsDataRoutingPrivateDecisions represents the ai gateway config update output settings data routing private decisions type.
type AiGatewayConfigUpdateOutputSettingsDataRoutingPrivateDecisions struct {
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

// AiGatewayConfigUpdateOutputSettingsDataRouting - Destination restrictions and self-hosted classifier settings.
type AiGatewayConfigUpdateOutputSettingsDataRouting struct {
	// AllowedConnectionIds - Approved customer connections. An empty list blocks all destinations. `null` leaves the choice unrestricted by this setting.
	AllowedConnectionIds *[]string `json:"allowed_connection_ids,omitempty"`
	// AllowedRegions - AWS and Google Cloud regions allowed for inference, classification and remote lookups. An empty list blocks all regions. `null` means no region restriction.
	AllowedRegions *[]string `json:"allowed_regions,omitempty"`
	// PrivateDecisions - Settings for self-hosted classifier connections.
	PrivateDecisions []AiGatewayConfigUpdateOutputSettingsDataRoutingPrivateDecisions `json:"private_decisions"`
}

// AiGatewayConfigUpdateOutputSettingsToolRoutingRulesTarget - Read-only endpoint called by the gateway. `null` means the client runs the tool.
type AiGatewayConfigUpdateOutputSettingsToolRoutingRulesTarget struct {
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

// AiGatewayConfigUpdateOutputSettingsToolRoutingRules represents the ai gateway config update output settings tool routing rules type.
type AiGatewayConfigUpdateOutputSettingsToolRoutingRules struct {
	// Prefix - Literal text at the beginning of a user message. Matching ignores case.
	Prefix string `json:"prefix"`
	// Intent - When the decision model should choose this lookup. `null` means the rule only matches by prefix.
	Intent *string `json:"intent,omitempty"`
	// Tool - Client or MCP tool to call, or the name of the API lookup.
	Tool string `json:"tool"`
	// Target - Read-only endpoint called by the gateway. `null` means the client runs the tool.
	Target *AiGatewayConfigUpdateOutputSettingsToolRoutingRulesTarget `json:"target,omitempty"`
	// RulesetId - Ruleset required for this lookup. `null` means the rule applies to everyone.
	RulesetId *string `json:"ruleset_id,omitempty"`
}

// AiGatewayConfigUpdateOutputSettingsToolRouting - Lookups that can answer a request before model inference.
type AiGatewayConfigUpdateOutputSettingsToolRouting struct {
	// Rules - The first matching prefix wins. When no prefix matches, a self-hosted decision model can choose among the intents in order.
	Rules []AiGatewayConfigUpdateOutputSettingsToolRoutingRules `json:"rules"`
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

// AiGatewayConfigUpdateOutputSettingsLimits - How limits are enforced.
type AiGatewayConfigUpdateOutputSettingsLimits struct {
	// WhenUnavailable - What happens to a request when its limits cannot be checked. `allow` lets it through. `block` rejects it with a 503 `limits_unavailable` error before a provider is called.
	WhenUnavailable string `json:"when_unavailable"`
}

// AiGatewayConfigUpdateOutputSettingsChatgptWork - ChatGPT Work desktop routing.
type AiGatewayConfigUpdateOutputSettingsChatgptWork struct {
	// TitleModel - Catalog or virtual model slug for ChatGPT Work desktop titles. Returns `null` when the app chooses the model.
	TitleModel *string `json:"title_model,omitempty"`
}

// AiGatewayConfigUpdateOutputSettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigUpdateOutputSettingsClaude struct {
	// BackgroundModel - Preferred catalog or virtual model slug for the Haiku tier. `null` when no preference is set.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Reviewer for translated Claude Auto Mode tool calls. Returns `auto` for automatic selection, a catalog chat model slug for a specific reviewer, or `null` when disabled.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigUpdateOutputSettingsCostReportingGroups represents the ai gateway config update output settings cost reporting groups type.
type AiGatewayConfigUpdateOutputSettingsCostReportingGroups struct {
	// ConsumerGroupId - Consumer group that costs are assigned to.
	ConsumerGroupId string `json:"consumer_group_id"`
	// Name - Display name.
	Name string `json:"name"`
	// AllowedCaseCodes - Codes approved for company sign-in when a code is required. `null` without inference log read access.
	AllowedCaseCodes *[]string `json:"allowed_case_codes,omitempty"`
	// CostCenter - Cost center saved with each request of this group. `null` when it has none.
	CostCenter *string `json:"cost_center,omitempty"`
}

// AiGatewayConfigUpdateOutputSettingsCostReporting - How the gateway assigns case codes and consumer groups to new requests.
type AiGatewayConfigUpdateOutputSettingsCostReporting struct {
	// GatewayFeeUsd - Fee in USD per successful user generation. Excludes cache hits and client lookups. Changes apply only to new requests.
	GatewayFeeUsd float64 `json:"gateway_fee_usd"`
	// RequireTokenCaseCode - Requires an assigned token code or an approved code from the first matching company sign-in group.
	RequireTokenCaseCode bool `json:"require_token_case_code"`
	// Groups - Consumer groups in order of precedence. The cost of a request goes to the first group its consumer is in. Deleted groups are left out.
	Groups []AiGatewayConfigUpdateOutputSettingsCostReportingGroups `json:"groups"`
}

// AiGatewayConfigUpdateOutputSettingsModelChanges - What a virtual model needs before its models change.
type AiGatewayConfigUpdateOutputSettingsModelChanges struct {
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

// AiGatewayConfigUpdateOutputSettings - Settings for every request made through the AI gateway
type AiGatewayConfigUpdateOutputSettings struct {
	// ContentLogging - Request logging and content retention.
	ContentLogging AiGatewayConfigUpdateOutputSettingsContentLogging `json:"content_logging"`
	// DataRouting - Destination restrictions and self-hosted classifier settings.
	DataRouting AiGatewayConfigUpdateOutputSettingsDataRouting `json:"data_routing"`
	// ToolRouting - Lookups that can answer a request before model inference.
	ToolRouting AiGatewayConfigUpdateOutputSettingsToolRouting `json:"tool_routing"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels AiGatewayConfigUpdateOutputSettingsMetorialModels `json:"metorial_models"`
	// Fallbacks - Provider fallbacks
	Fallbacks AiGatewayConfigUpdateOutputSettingsFallbacks `json:"fallbacks"`
	// Limits - How limits are enforced.
	Limits AiGatewayConfigUpdateOutputSettingsLimits `json:"limits"`
	// ChatgptWork - ChatGPT Work desktop routing.
	ChatgptWork AiGatewayConfigUpdateOutputSettingsChatgptWork `json:"chatgpt_work"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude AiGatewayConfigUpdateOutputSettingsClaude `json:"claude"`
	// CostReporting - How the gateway assigns case codes and consumer groups to new requests.
	CostReporting AiGatewayConfigUpdateOutputSettingsCostReporting `json:"cost_reporting"`
	// ModelChanges - What a virtual model needs before its models change.
	ModelChanges AiGatewayConfigUpdateOutputSettingsModelChanges `json:"model_changes"`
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

// AiGatewayConfigUpdateBodySettingsContentLogging - How requests are logged. Rulesets control whether to store prompts and responses.
type AiGatewayConfigUpdateBodySettingsContentLogging struct {
	// RequireLogPersistence - Wait for request metadata to be stored before confirming success. Streamed text can arrive earlier. Defaults to `false`. Requires gateway management permission.
	RequireLogPersistence *bool `json:"require_log_persistence,omitempty"`
	// RetentionDays - How many days stored bodies are kept, from 1 to 90. Defaults to 7.
	RetentionDays *float64 `json:"retention_days,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsDataRoutingPrivateDecisions represents the ai gateway config update body settings data routing private decisions type.
type AiGatewayConfigUpdateBodySettingsDataRoutingPrivateDecisions struct {
	// ConnectionId - Self-hosted decision model connection in this instance.
	ConnectionId string `json:"connection_id"`
	// BaseUrl - Classifier endpoint you reviewed. Must exactly match the connection’s current base URL.
	BaseUrl string `json:"base_url"`
	// Model - Classifier model you reviewed. Must exactly match the connection’s current model.
	Model string `json:"model"`
	// Region - Region where you host the classifier. Required to use it when `allowed_regions` is set.
	Region *string `json:"region,omitempty"`
	// EstimatedCostUsd - Estimated USD per classifier call for cost reports and request limits, from 0 to 1000. Use 0 for free calls. Requests with a cost cap require an estimate.
	EstimatedCostUsd *float64 `json:"estimated_cost_usd,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsDataRouting - Destination restrictions. Requires gateway management permission.
type AiGatewayConfigUpdateBodySettingsDataRouting struct {
	// AllowedConnectionIds - Approve up to 100 of your own provider connections for inference and classification. An empty list blocks all destinations. Set to `null` to remove the restriction.
	AllowedConnectionIds *[]string `json:"allowed_connection_ids,omitempty"`
	// AllowedRegions - Allow up to 100 AWS or Google Cloud regions. Unknown regions and cross-region profiles are blocked. An empty list blocks all regions. Set to `null` to clear the restriction.
	AllowedRegions *[]string `json:"allowed_regions,omitempty"`
	// PrivateDecisions - Replace settings for up to 100 distinct self-hosted classifier connections. Specify a region, cost per call or both for each. Send an empty list to clear them.
	PrivateDecisions *[]AiGatewayConfigUpdateBodySettingsDataRoutingPrivateDecisions `json:"private_decisions,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsToolRoutingRulesTarget - Read-only endpoint. The gateway sends only the query and returns the answer directly. Omit to request a tool call from the client.
type AiGatewayConfigUpdateBodySettingsToolRoutingRulesTarget struct {
	// Transport - Use `api` for a JSON POST with a `query` string and an `answer` string in the response. Use `mcp` for a Streamable HTTP tool that sets `readOnlyHint` to `true` and returns text.
	Transport string `json:"transport"`
	// Url - Public HTTPS endpoint, up to 2048 characters, without credentials, query parameters or fragments. On-premises installations also allow HTTP and private endpoints.
	Url string `json:"url"`
	// Authenticated - Send a bearer token with each lookup. Set to `false` to remove authentication.
	Authenticated bool `json:"authenticated"`
	// Region - Region where the endpoint processes queries. Required to use it when `allowed_regions` is set.
	Region *string `json:"region,omitempty"`
	// DelegateGateway - Allow one call to the same model on the caller’s behalf. Requires authenticated HTTPS. The token expires after 10 seconds or when the lookup ends. Defaults to `false`.
	DelegateGateway *bool `json:"delegate_gateway,omitempty"`
	// BearerToken - Write-only token for authenticated lookups, up to 4096 characters. Omit to reuse the saved token for the same tool, transport and URL.
	BearerToken *string `json:"bearer_token,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsToolRoutingRules represents the ai gateway config update body settings tool routing rules type.
type AiGatewayConfigUpdateBodySettingsToolRoutingRules struct {
	// Prefix - Literal prefix of a user message, up to 80 characters. Matching ignores case.
	Prefix string `json:"prefix"`
	// Intent - Describe when to use this lookup in one line of up to 300 characters. Omit to match only by prefix.
	Intent *string `json:"intent,omitempty"`
	// Tool - Name of the client or MCP tool that accepts a single string argument named `query`. For an API, choose a name to identify the lookup.
	Tool string `json:"tool"`
	// Target - Read-only endpoint. The gateway sends only the query and returns the answer directly. Omit to request a tool call from the client.
	Target *AiGatewayConfigUpdateBodySettingsToolRoutingRulesTarget `json:"target,omitempty"`
	// RulesetId - Require this ruleset on the request. Omit to allow any user of the instance.
	RulesetId *string `json:"ruleset_id,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsToolRouting - Route lookups before model inference. If no prefix matches, a self-hosted decision model can choose among the intents in order. Requires gateway management permission.
type AiGatewayConfigUpdateBodySettingsToolRouting struct {
	// Rules - Replace all rules with up to 32 lookups, including up to 31 with an intent. The first matching prefix wins. Send an empty list to turn off tool routing.
	Rules []AiGatewayConfigUpdateBodySettingsToolRoutingRules `json:"rules"`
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

// AiGatewayConfigUpdateBodySettingsLimits - How limits are enforced.
type AiGatewayConfigUpdateBodySettingsLimits struct {
	// WhenUnavailable - What to do with a request when its limits cannot be checked. `allow`, the default, lets it through. `block` rejects it with a 503 `limits_unavailable` error before a provider is called. Requests without enforced limits are never blocked.
	WhenUnavailable *string `json:"when_unavailable,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsChatgptWork - ChatGPT Work desktop routing. Requires gateway management permission.
type AiGatewayConfigUpdateBodySettingsChatgptWork struct {
	// TitleModel - Catalog or virtual model slug for ChatGPT Work desktop titles. The token must have access to the selected model. Set to `null` to use the model requested by the app.
	TitleModel *string `json:"title_model,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsClaude - Claude Desktop model discovery and Claude Auto Mode review.
type AiGatewayConfigUpdateBodySettingsClaude struct {
	// BackgroundModel - Catalog or virtual model slug to recommend for the Haiku tier when the token can access it. Set to `null` to clear the preference.
	BackgroundModel *string `json:"background_model,omitempty"`
	// SafeguardsReviewerModel - Use `auto` to choose an eligible reviewer, a catalog chat model slug to pin one, or `null` to disable gateway review. On translated Claude Auto Mode requests, reviews send tool arguments and selected context to the reviewer and incur additional usage.
	SafeguardsReviewerModel *string `json:"safeguards_reviewer_model,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsCostReportingGroups represents the ai gateway config update body settings cost reporting groups type.
type AiGatewayConfigUpdateBodySettingsCostReportingGroups struct {
	// ConsumerGroupId - Active consumer group of this instance. The default group and personal groups are not supported.
	ConsumerGroupId string `json:"consumer_group_id"`
	// AllowedCaseCodes - Up to 100 approved codes for company sign-in. A single code applies automatically. Omit to keep the current list or send an empty list to clear it.
	AllowedCaseCodes *[]string `json:"allowed_case_codes,omitempty"`
	// CostCenter - Cost center saved with each request of this group, up to 64 characters without commas. `none` and `other` are reserved.
	CostCenter *string `json:"cost_center,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsCostReporting - How the gateway assigns case codes and consumer groups to new requests. Requires permission to manage the AI gateway.
type AiGatewayConfigUpdateBodySettingsCostReporting struct {
	// GatewayFeeUsd - Reporting fee in USD per successful user generation, from 0 to 1000. Defaults to 0. Excludes cache hits and client lookups. Leaves provider billing unchanged.
	GatewayFeeUsd *float64 `json:"gateway_fee_usd,omitempty"`
	// RequireTokenCaseCode - Require the assigned token code or, for company sign-in, an approved code from the first matching group. Defaults to `false`.
	RequireTokenCaseCode *bool `json:"require_token_case_code,omitempty"`
	// Groups - Replaces the ordered list of up to 500 groups. The first group the user belongs to receives the cost. Requires inference log read access.
	Groups *[]AiGatewayConfigUpdateBodySettingsCostReportingGroups `json:"groups,omitempty"`
}

// AiGatewayConfigUpdateBodySettingsModelChanges - What a virtual model needs before its models change. Requires permission to manage the AI gateway. Current versions keep serving requests.
type AiGatewayConfigUpdateBodySettingsModelChanges struct {
	// ComparisonRequired - Require passing comparisons when a model starts answering a route's requests, including when rules move or disappear. Applies after the first real request. Defaults to `false`. An approved suite always requires comparisons.
	ComparisonRequired *bool `json:"comparison_required,omitempty"`
	// ApprovedSuiteKey - Suite key from an approved comparison in this instance. Requires the same cases for subsequent model changes and disables administrator bypasses. Set to `null` to remove this restriction.
	ApprovedSuiteKey *string `json:"approved_suite_key,omitempty"`
	// MinQuality - Lowest average quality a model needs, from 0 to 100. Defaults to 90.
	MinQuality *float64 `json:"min_quality,omitempty"`
	// MaxQualityDrop - How many points a model may score below the model it is compared with, from 0 to 100. Defaults to 0.
	MaxQualityDrop *float64 `json:"max_quality_drop,omitempty"`
	// MaxP95Ms - Highest 95th percentile latency a model may have, in milliseconds. `null`, the default, does not check latency.
	MaxP95Ms *float64 `json:"max_p95_ms,omitempty"`
	// MinCases - Fewest cases a comparison needs to count, from 1 to 500. Defaults to 20.
	MinCases *float64 `json:"min_cases,omitempty"`
	// MaxAgeDays - How many days a comparison counts, from 1 to 365. Defaults to 30.
	MaxAgeDays *float64 `json:"max_age_days,omitempty"`
}

// AiGatewayConfigUpdateBodySettings - The settings to change. Fields you omit keep their current value.
type AiGatewayConfigUpdateBodySettings struct {
	// ContentLogging - How requests are logged. Rulesets control whether to store prompts and responses.
	ContentLogging *AiGatewayConfigUpdateBodySettingsContentLogging `json:"content_logging,omitempty"`
	// DataRouting - Destination restrictions. Requires gateway management permission.
	DataRouting *AiGatewayConfigUpdateBodySettingsDataRouting `json:"data_routing,omitempty"`
	// ToolRouting - Route lookups before model inference. If no prefix matches, a self-hosted decision model can choose among the intents in order. Requires gateway management permission.
	ToolRouting *AiGatewayConfigUpdateBodySettingsToolRouting `json:"tool_routing,omitempty"`
	// MetorialModels - Models billed via Metorial.
	MetorialModels *AiGatewayConfigUpdateBodySettingsMetorialModels `json:"metorial_models,omitempty"`
	// Fallbacks - Provider fallbacks
	Fallbacks *AiGatewayConfigUpdateBodySettingsFallbacks `json:"fallbacks,omitempty"`
	// Limits - How limits are enforced.
	Limits *AiGatewayConfigUpdateBodySettingsLimits `json:"limits,omitempty"`
	// ChatgptWork - ChatGPT Work desktop routing. Requires gateway management permission.
	ChatgptWork *AiGatewayConfigUpdateBodySettingsChatgptWork `json:"chatgpt_work,omitempty"`
	// Claude - Claude Desktop model discovery and Claude Auto Mode review.
	Claude *AiGatewayConfigUpdateBodySettingsClaude `json:"claude,omitempty"`
	// CostReporting - How the gateway assigns case codes and consumer groups to new requests. Requires permission to manage the AI gateway.
	CostReporting *AiGatewayConfigUpdateBodySettingsCostReporting `json:"cost_reporting,omitempty"`
	// ModelChanges - What a virtual model needs before its models change. Requires permission to manage the AI gateway. Current versions keep serving requests.
	ModelChanges *AiGatewayConfigUpdateBodySettingsModelChanges `json:"model_changes,omitempty"`
}

// AiGatewayConfigUpdateBody represents the ai gateway config update body type.
type AiGatewayConfigUpdateBody struct {
	// ExpectedUpdatedAt - Pass the configuration’s `updated_at` to reject the update with a 409 conflict if it has changed. Omit to skip this check.
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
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
