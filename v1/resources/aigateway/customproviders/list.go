package customproviders

import (
	"encoding/json"
	"time"
)

// AiGatewayCustomProvidersListOutputItemsModelSync - The gateway fetches the provider's model list about every hour, using the credentials of a connection to it.
type AiGatewayCustomProvidersListOutputItemsModelSync struct {
	// Status - `failed` when the last fetch failed, see `error`. `unsupported` when the provider has no model list, so models are added by hand.
	Status string `json:"status"`
	// Error - Why the last fetch failed. Null after a successful fetch.
	Error *string `json:"error,omitempty"`
	// LastSyncedAt - When the model list was last fetched successfully
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty"`
	// NextSyncAt - When the model list is fetched next
	NextSyncAt *time.Time `json:"next_sync_at,omitempty"`
}

// AiGatewayCustomProvidersListOutputItems represents the ai gateway custom providers list output items type.
type AiGatewayCustomProvidersListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Slug - URL-safe name, unique within the instance. Requests name its models as `<slug>:<model id>`.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Dialect - The API the provider speaks: OpenAI Chat Completions, OpenAI Responses or Anthropic Messages.
	Dialect string `json:"dialect"`
	// BaseUrl - The URL the API paths are appended to, for example `https://llm.example.com/v1`. Must use https outside on-prem installations.
	BaseUrl string `json:"base_url"`
	// AllowUndeclaredModels - When `true`, requests may name models missing from the provider's model list. Those requests are not priced.
	AllowUndeclaredModels bool `json:"allow_undeclared_models"`
	// ModelCount - How many models the provider currently lists or you added by hand
	ModelCount float64 `json:"model_count"`
	// ModelSync - The gateway fetches the provider's model list about every hour, using the credentials of a connection to it.
	ModelSync AiGatewayCustomProvidersListOutputItemsModelSync `json:"model_sync"`
	// DeletedAt - When this was deleted. `null` while active.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// AiGatewayCustomProvidersListOutputPagination represents the ai gateway custom providers list output pagination type.
type AiGatewayCustomProvidersListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayCustomProvidersListOutput represents the ai gateway custom providers list output type.
type AiGatewayCustomProvidersListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                       `json:"object"`
	Items      []AiGatewayCustomProvidersListOutputItems    `json:"items"`
	Pagination AiGatewayCustomProvidersListOutputPagination `json:"pagination"`
}

// MapAiGatewayCustomProvidersListOutputFromJSON deserializes JSON data into a AiGatewayCustomProvidersListOutput.
func MapAiGatewayCustomProvidersListOutputFromJSON(data []byte) (*AiGatewayCustomProvidersListOutput, error) {
	var v AiGatewayCustomProvidersListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersListOutputToJSON serializes a AiGatewayCustomProvidersListOutput to JSON.
func MapAiGatewayCustomProvidersListOutputToJSON(v *AiGatewayCustomProvidersListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCustomProvidersListQuery represents the ai gateway custom providers list query type.
type AiGatewayCustomProvidersListQuery struct {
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
	// Id - Only custom providers with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// MapAiGatewayCustomProvidersListQueryFromJSON deserializes JSON data into a AiGatewayCustomProvidersListQuery.
func MapAiGatewayCustomProvidersListQueryFromJSON(data []byte) (*AiGatewayCustomProvidersListQuery, error) {
	var v AiGatewayCustomProvidersListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCustomProvidersListQueryToJSON serializes a AiGatewayCustomProvidersListQuery to JSON.
func MapAiGatewayCustomProvidersListQueryToJSON(v *AiGatewayCustomProvidersListQuery) ([]byte, error) {
	return json.Marshal(v)
}
