package exports

import (
	"encoding/json"
	"time"
)

// AiGatewayExportsListOutputItemsFilter - The filters the export applies. An empty list does not filter.
type AiGatewayExportsListOutputItemsFilter struct {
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

// AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorMember represents the ai gateway exports list output items file created by organization actor member type.
type AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorMember struct {
	// Object - String representing the organization's member preview type
	Object string `json:"object"`
	// Id - The organization member's unique identifier
	Id string `json:"id"`
	// Status - The organization member's status
	Status string `json:"status"`
	// Role - The organization member's role
	Role string `json:"role"`
}

// AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorTeams - The teams the actor belongs to
type AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorTeams struct {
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

// AiGatewayExportsListOutputItemsFileCreatedByOrganizationActor - Organization actor details. `null` unless `type` is `organization_actor`.
type AiGatewayExportsListOutputItemsFileCreatedByOrganizationActor struct {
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
	ImageUrl string                                                               `json:"image_url"`
	Member   *AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorMember `json:"member,omitempty"`
	Teams    []AiGatewayExportsListOutputItemsFileCreatedByOrganizationActorTeams `json:"teams"`
	// CreatedAt - The organization member's creation date
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - The organization member's last update date
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsListOutputItemsFileCreatedByConsumer - Consumer details. `null` unless `type` is `consumer`.
type AiGatewayExportsListOutputItemsFileCreatedByConsumer struct {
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

// AiGatewayExportsListOutputItemsFileCreatedBy - Actor that uploaded the file.
type AiGatewayExportsListOutputItemsFileCreatedBy struct {
	// Type - What kind of actor this is.
	Type string `json:"type"`
	// Name - Display name.
	Name string `json:"name"`
	// ImageUrl - Profile image URL.
	ImageUrl *string `json:"image_url,omitempty"`
	// Email - Email address.
	Email *string `json:"email,omitempty"`
	// OrganizationActor - Organization actor details. `null` unless `type` is `organization_actor`.
	OrganizationActor *AiGatewayExportsListOutputItemsFileCreatedByOrganizationActor `json:"organization_actor,omitempty"`
	// Consumer - Consumer details. `null` unless `type` is `consumer`.
	Consumer *AiGatewayExportsListOutputItemsFileCreatedByConsumer `json:"consumer,omitempty"`
	// ConsumerProfile - Consumer profile details. `null` unless `type` is `consumer`.
	ConsumerProfile *map[string]any `json:"consumer_profile,omitempty"`
}

// AiGatewayExportsListOutputItemsFile - File the export is written to. Once the export is `completed`, create an export download link to download it. The file expires with the export. `null` if the file was deleted.
type AiGatewayExportsListOutputItemsFile struct {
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
	CreatedBy *AiGatewayExportsListOutputItemsFileCreatedBy `json:"created_by,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayExportsListOutputItemsCreatedBy - Who created the export
type AiGatewayExportsListOutputItemsCreatedBy struct {
	// Type - The kind of actor, for example a member or an API key
	Type string `json:"type"`
	// Id - The actor's ID
	Id string `json:"id"`
}

// AiGatewayExportsListOutputItems represents the ai gateway exports list output items type.
type AiGatewayExportsListOutputItems struct {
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
	Filter AiGatewayExportsListOutputItemsFilter `json:"filter"`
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
	File *AiGatewayExportsListOutputItemsFile `json:"file,omitempty"`
	// CreatedBy - Who created the export
	CreatedBy AiGatewayExportsListOutputItemsCreatedBy `json:"created_by"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt - When the file was finished. `null` until `completed`.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// ExpiresAt - When the export and its file are deleted.
	ExpiresAt time.Time `json:"expires_at"`
}

// AiGatewayExportsListOutputPagination represents the ai gateway exports list output pagination type.
type AiGatewayExportsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayExportsListOutput represents the ai gateway exports list output type.
type AiGatewayExportsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                               `json:"object"`
	Items      []AiGatewayExportsListOutputItems    `json:"items"`
	Pagination AiGatewayExportsListOutputPagination `json:"pagination"`
}

// MapAiGatewayExportsListOutputFromJSON deserializes JSON data into a AiGatewayExportsListOutput.
func MapAiGatewayExportsListOutputFromJSON(data []byte) (*AiGatewayExportsListOutput, error) {
	var v AiGatewayExportsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayExportsListOutputToJSON serializes a AiGatewayExportsListOutput to JSON.
func MapAiGatewayExportsListOutputToJSON(v *AiGatewayExportsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayExportsListQuery represents the ai gateway exports list query type.
type AiGatewayExportsListQuery struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
	// Id - Only exports with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// MapAiGatewayExportsListQueryFromJSON deserializes JSON data into a AiGatewayExportsListQuery.
func MapAiGatewayExportsListQueryFromJSON(data []byte) (*AiGatewayExportsListQuery, error) {
	var v AiGatewayExportsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayExportsListQueryToJSON serializes a AiGatewayExportsListQuery to JSON.
func MapAiGatewayExportsListQueryToJSON(v *AiGatewayExportsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
