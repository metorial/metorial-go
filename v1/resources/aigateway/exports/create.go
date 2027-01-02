package exports

import (
	"encoding/json"
	"time"
)

// AiGatewayExportsCreateOutputFilter - The filters the export applies. An empty list does not filter.
type AiGatewayExportsCreateOutputFilter struct {
	// TokenId - Only requests made with these AI gateway tokens
	TokenId []string `json:"token_id"`
	// ConsumerId - Only requests made with tokens of these consumers
	ConsumerId []string `json:"consumer_id"`
	// CaseCode - Only requests with these case codes. `null` when the export uses case codes and you cannot read inference logs.
	CaseCode *[]string `json:"case_code,omitempty"`
	// ConsumerGroupId - Only requests whose cost was assigned to these consumer groups.
	ConsumerGroupId []string `json:"consumer_group_id"`
	// CostCenter - Only requests whose consumer group had one of these cost centers.
	CostCenter []string `json:"cost_center"`
	// SessionId - Only requests from one of these sessions.
	SessionId []string `json:"session_id"`
	// ConversationId - Only requests from one of these conversations.
	ConversationId []string `json:"conversation_id"`
	// RequestClass - Only requests with one of these recorded purposes.
	RequestClass []string `json:"request_class"`
	// UnattributedBackground - `true` includes only `auxiliary`, `connection_check` and `title_generation` requests with neither a session ID nor a conversation ID. `false` excludes them. `null` applies no restriction.
	UnattributedBackground *bool `json:"unattributed_background,omitempty"`
	// Flagged - `true` includes only requests whose answer was flagged. `false` excludes them. `null` applies no restriction.
	Flagged *bool `json:"flagged,omitempty"`
	// Model - Only requests served by these models, by slug
	Model []string `json:"model"`
	// VirtualModelId - Only requests routed by these virtual models
	VirtualModelId []string `json:"virtual_model_id"`
	// RuleId - Only requests routed by these virtual model rules
	RuleId []string `json:"rule_id"`
	// Provider - Only requests served by these providers, by slug
	Provider []string `json:"provider"`
	// ProviderConnectionId - Only requests served through these provider connections. `metorial` stands for connections billed by Metorial.
	ProviderConnectionId []string `json:"provider_connection_id"`
	// Status - Only requests that ended this way
	Status []string `json:"status"`
	// Source - Only requests from these sources
	Source []string `json:"source"`
}

// AiGatewayExportsCreateOutputFileCreatedByOrganizationActorMember represents the ai gateway exports create output file created by organization actor member type.
type AiGatewayExportsCreateOutputFileCreatedByOrganizationActorMember struct {
	// Object - String representing the organization's member preview type
	Object string `json:"object"`
	// Id - The organization member's unique identifier
	Id string `json:"id"`
	// Status - The organization member's status
	Status string `json:"status"`
	// Role - The organization member's role
	Role string `json:"role"`
}

// AiGatewayExportsCreateOutputFileCreatedByOrganizationActorTeams - The teams the actor belongs to
type AiGatewayExportsCreateOutputFileCreatedByOrganizationActorTeams struct {
	// Id - The team ID
	Id string `json:"id"`
	// Name - The team name
	Name string `json:"name"`
	// Slug - The team slug
	Slug string `json:"slug"`
	// AssignmentId - The team assignment ID
	AssignmentId string `json:"assignment_id"`
	// CreatedAt - The team assignment creation date
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - The team assignment last update date
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsCreateOutputFileCreatedByOrganizationActor - Organization actor details. `null` unless `type` is `organization_actor`.
type AiGatewayExportsCreateOutputFileCreatedByOrganizationActor struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The organization member's unique identifier
	Id string `json:"id"`
	// Type - The organization member's type
	Type string `json:"type"`
	// OrganizationId - The organization member's organization ID
	OrganizationId string `json:"organization_id"`
	// Name - The organization member's name
	Name string `json:"name"`
	// Email - The organization member's email
	Email *string `json:"email,omitempty"`
	// ImageUrl - The organization member's image URL
	ImageUrl string                                                            `json:"image_url"`
	Member   *AiGatewayExportsCreateOutputFileCreatedByOrganizationActorMember `json:"member,omitempty"`
	Teams    []AiGatewayExportsCreateOutputFileCreatedByOrganizationActorTeams `json:"teams"`
	// CreatedAt - The organization member's creation date
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - The organization member's last update date
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsCreateOutputFileCreatedByConsumer - Consumer details. `null` unless `type` is `consumer`.
type AiGatewayExportsCreateOutputFileCreatedByConsumer struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address.
	Email string `json:"email"`
	// ImageUrl - Avatar image URL.
	ImageUrl string `json:"image_url"`
	// UserId - User this consumer is linked to. `null` when unlinked.
	UserId *string `json:"user_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsCreateOutputFileCreatedBy - Actor that uploaded the file.
type AiGatewayExportsCreateOutputFileCreatedBy struct {
	// Type - What kind of actor this is.
	Type string `json:"type"`
	// Name - Display name.
	Name string `json:"name"`
	// ImageUrl - Profile image URL.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address.
	Email *string `json:"email,omitempty"`
	// OrganizationActor - Organization actor details. `null` unless `type` is `organization_actor`.
	OrganizationActor *AiGatewayExportsCreateOutputFileCreatedByOrganizationActor `json:"organization_actor,omitempty"`
	// Consumer - Consumer details. `null` unless `type` is `consumer`.
	Consumer *AiGatewayExportsCreateOutputFileCreatedByConsumer `json:"consumer,omitempty"`
	// ConsumerProfile - Consumer profile details. `null` unless `type` is `consumer`.
	ConsumerProfile *map[string]any `json:"consumer_profile,omitempty"`
}

// AiGatewayExportsCreateOutputFile - File the export is written to. Once the export is `completed`, create an export download link to download it. The file expires with the export. `null` if the file was deleted.
type AiGatewayExportsCreateOutputFile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `deleted` after the file is deleted.
	Status string `json:"status"`
	// FileName - Name of the uploaded file.
	FileName string `json:"file_name"`
	// FileSize - Size of the file in bytes.
	FileSize float64 `json:"file_size"`
	// FileType - MIME type of the file.
	FileType string `json:"file_type"`
	// Title - Label shown for the file.
	Title string `json:"title"`
	// Purpose - Why the file was uploaded. Controls what it can be used for.
	Purpose string `json:"purpose"`
	// CreatedBy - Actor that uploaded the file.
	CreatedBy *AiGatewayExportsCreateOutputFileCreatedBy `json:"created_by,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsCreateOutputCreatedBy - Who created the export
type AiGatewayExportsCreateOutputCreatedBy struct {
	// Type - The kind of actor, for example a member or an API key
	Type string `json:"type"`
	// Id - The actor's ID
	Id string `json:"id"`
}

// AiGatewayExportsCreateOutput represents the ai gateway exports create output type.
type AiGatewayExportsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `queued` and `running` while the file is written. The file can be downloaded once the export is `completed`. `failed` and `cancelled` exports have no content.
	Status string `json:"status"`
	// Kind - What the export contains: one row per inference log, or usage totals per group or time bucket
	Kind string `json:"kind"`
	// Format - The file format. JSONL has one JSON object per line.
	Format string `json:"format"`
	// From - Start of the exported range, inclusive.
	From time.Time `json:"from"`
	// To - End of the exported range, exclusive.
	To time.Time `json:"to"`
	// Filter - The filters the export applies. An empty list does not filter.
	Filter AiGatewayExportsCreateOutputFilter `json:"filter"`
	// GroupBy - What usage is grouped by. `cost_allocation` has one row per case code, consumer group and cost center. Null for log exports and ungrouped usage.
	GroupBy *string `json:"group_by,omitempty"`
	// Interval - The width of each time bucket of a usage export. Null for log exports and for usage totals over the whole range.
	Interval *string `json:"interval,omitempty"`
	// IncludeContent - Whether each log row carries its stored request and response bodies. Rows whose content has expired export without it.
	IncludeContent bool `json:"include_content"`
	// Rows - Rows written so far, not counting the CSV header or the truncation marker.
	Rows float64 `json:"rows"`
	// Bytes - Bytes written to the file so far.
	Bytes float64 `json:"bytes"`
	// Truncated - `true` when the export stopped at 10 million rows or 5 GB, and the last line of the file says so. Also `true` when a grouped usage export has more groups than fit and sums the rest as `other`: 10,000 for case codes, consumer groups and cost centers, and 100 otherwise.
	Truncated bool `json:"truncated"`
	// Error - Why the export failed. `null` unless `failed`.
	Error *string `json:"error,omitempty"`
	// File - File the export is written to. Once the export is `completed`, create an export download link to download it. The file expires with the export. `null` if the file was deleted.
	File *AiGatewayExportsCreateOutputFile `json:"file,omitempty"`
	// CreatedBy - Who created the export
	CreatedBy AiGatewayExportsCreateOutputCreatedBy `json:"created_by"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt - When the file was finished. `null` until `completed`.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// ExpiresAt - When the export and its file are deleted.
	ExpiresAt time.Time `json:"expires_at"`
}

// MapAiGatewayExportsCreateOutputFromJSON deserializes JSON data into a AiGatewayExportsCreateOutput.
func MapAiGatewayExportsCreateOutputFromJSON(data []byte) (*AiGatewayExportsCreateOutput, error) {
	var v AiGatewayExportsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayExportsCreateOutputToJSON serializes a AiGatewayExportsCreateOutput to JSON.
func MapAiGatewayExportsCreateOutputToJSON(v *AiGatewayExportsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayExportsCreateBody represents the ai gateway exports create body type.
type AiGatewayExportsCreateBody struct {
	// Kind - logs exports one row per request. usage exports totals per group, or per time bucket when interval is set.
	Kind string `json:"kind"`
	// Format - csv or jsonl, which has one JSON object per line
	Format string `json:"format"`
	// From - Start of the range, inclusive. Defaults to 7 days before to, and is moved forward to the start of log retention.
	From *time.Time `json:"from,omitempty"`
	// To - End of the range, exclusive. Defaults to now and cannot be later.
	To *time.Time `json:"to,omitempty"`
	// TokenId - Only requests made with these AI gateway tokens. Repeat the parameter to match any of several values.
	TokenId *any `json:"token_id,omitempty"`
	// ConsumerId - Only requests made with tokens of these consumers. Repeat the parameter to match any of several values.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// CaseCode - Only requests with these case codes. `none` matches requests without a code and `invalid` matches requests with a malformed one. Requires the `instance.ai_gateway.inference_log:read` scope. Repeat the parameter to match any of several values.
	CaseCode *any `json:"case_code,omitempty"`
	// ConsumerGroupId - Only requests whose cost was assigned to these consumer groups when they were made. `none` matches requests without a group. Repeat the parameter to match any of several values.
	ConsumerGroupId *any `json:"consumer_group_id,omitempty"`
	// CostCenter - Only requests whose consumer group had one of these cost centers when they were made. `none` matches requests without a cost center. Repeat the parameter to match any of several values.
	CostCenter *any `json:"cost_center,omitempty"`
	// SessionId - Only requests from one of these sessions. Use up to 50 `session_id` values from inference logs.
	SessionId *any `json:"session_id,omitempty"`
	// ConversationId - Only requests from one of these conversations. Use up to 50 `conversation_id` values from inference logs.
	ConversationId *any `json:"conversation_id,omitempty"`
	// RequestClass - Only requests with one of these recorded purposes. Excludes unclassified requests. Repeat the parameter to match any of several values.
	RequestClass *any `json:"request_class,omitempty"`
	// UnattributedBackground - Use `true` for `auxiliary`, `connection_check` and `title_generation` requests with neither a session ID nor a conversation ID. Use `false` to exclude them.
	UnattributedBackground *bool `json:"unattributed_background,omitempty"`
	// Model - Only requests served by these models, by slug. Repeat the parameter to match any of several values.
	Model *any `json:"model,omitempty"`
	// VirtualModelId - Only requests routed by these virtual models. Repeat the parameter to match any of several values.
	VirtualModelId *any `json:"virtual_model_id,omitempty"`
	// RuleId - Only requests routed by these virtual model rules, as `<virtual_model_id>:<rule_id>` since rule ids are only unique within a virtual model. Repeat the parameter to match any of several values.
	RuleId *any `json:"rule_id,omitempty"`
	// Provider - Only requests served by these providers, by slug. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	Provider *any `json:"provider,omitempty"`
	// ProviderConnectionId - Only requests served through these provider connections. `metorial` matches requests served by the Metorial provider.. Repeat the parameter to match any of several values.
	ProviderConnectionId *any `json:"provider_connection_id,omitempty"`
	// Status - Only requests that ended this way. Repeat the parameter to match any of several values.
	Status *any `json:"status,omitempty"`
	// Source - Only requests from these sources: `api` for AI gateway tokens, `playground` for the dashboard playground. Repeat the parameter to match any of several values.
	Source *any `json:"source,omitempty"`
	// CacheHit - true for only requests served from the response cache, false for only requests that were not
	CacheHit *bool `json:"cache_hit,omitempty"`
	// Flagged - `true` for only requests whose answer was flagged, `false` for only requests without a flag. Requires the `instance.ai_gateway.inference_log:read` scope
	Flagged *bool `json:"flagged,omitempty"`
	// GuardrailCheck - Only requests where this guardrail check matched, e.g. `pii`
	GuardrailCheck *string `json:"guardrail_check,omitempty"`
	// GuardrailAction - Only requests where a guardrail matched and took this action
	GuardrailAction *string `json:"guardrail_action,omitempty"`
	// GroupBy - Usage exports only. One row per value of this dimension; status and error_code cannot be combined with interval. case_code and cost_allocation require the `instance.ai_gateway.inference_log:read` scope. cost_allocation has one row per case code, consumer group and cost center. Reports on case codes, consumer groups or cost centers return up to 10,000 rows, others up to 100. The rest is summed in one last row.
	GroupBy *string `json:"group_by,omitempty"`
	// Interval - Usage exports only. One row per time bucket of this width, aligned to UTC. Omit for totals over the whole range.
	Interval *string `json:"interval,omitempty"`
	// IncludeContent - JSONL log exports only. Adds the stored request and response bodies to each row, where content logging kept them.
	IncludeContent *bool `json:"include_content,omitempty"`
}

// MapAiGatewayExportsCreateBodyFromJSON deserializes JSON data into a AiGatewayExportsCreateBody.
func MapAiGatewayExportsCreateBodyFromJSON(data []byte) (*AiGatewayExportsCreateBody, error) {
	var v AiGatewayExportsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayExportsCreateBodyToJSON serializes a AiGatewayExportsCreateBody to JSON.
func MapAiGatewayExportsCreateBodyToJSON(v *AiGatewayExportsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
