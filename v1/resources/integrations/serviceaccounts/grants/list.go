package grants

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsGrantsListOutputItemsConsumerGroup - Consumer group whose members can use the service account.
type IntegrationsServiceAccountsGrantsListOutputItemsConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// IntegrationsServiceAccountsGrantsListOutputItemsConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type IntegrationsServiceAccountsGrantsListOutputItemsConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// IntegrationsServiceAccountsGrantsListOutputItems represents the integrations service accounts grants list output items type.
type IntegrationsServiceAccountsGrantsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ServiceAccountId - Service account the grant gives access to.
	ServiceAccountId string `json:"service_account_id"`
	// ConsumerGroup - Consumer group whose members can use the service account.
	ConsumerGroup IntegrationsServiceAccountsGrantsListOutputItemsConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *IntegrationsServiceAccountsGrantsListOutputItemsConsumerProfile `json:"consumer_profile,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. A consumer with several default service accounts for the same provider gets none preselected.
	IsDefault bool `json:"is_default"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// IntegrationsServiceAccountsGrantsListOutputPagination represents the integrations service accounts grants list output pagination type.
type IntegrationsServiceAccountsGrantsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// IntegrationsServiceAccountsGrantsListOutput represents the integrations service accounts grants list output type.
type IntegrationsServiceAccountsGrantsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                                `json:"object"`
	Items      []IntegrationsServiceAccountsGrantsListOutputItems    `json:"items"`
	Pagination IntegrationsServiceAccountsGrantsListOutputPagination `json:"pagination"`
}

// MapIntegrationsServiceAccountsGrantsListOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsListOutput.
func MapIntegrationsServiceAccountsGrantsListOutputFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsListOutput, error) {
	var v IntegrationsServiceAccountsGrantsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsListOutputToJSON serializes a IntegrationsServiceAccountsGrantsListOutput to JSON.
func MapIntegrationsServiceAccountsGrantsListOutputToJSON(v *IntegrationsServiceAccountsGrantsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsGrantsListQuery represents the integrations service accounts grants list query type.
type IntegrationsServiceAccountsGrantsListQuery struct {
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
}

// MapIntegrationsServiceAccountsGrantsListQueryFromJSON deserializes JSON data into a IntegrationsServiceAccountsGrantsListQuery.
func MapIntegrationsServiceAccountsGrantsListQueryFromJSON(data []byte) (*IntegrationsServiceAccountsGrantsListQuery, error) {
	var v IntegrationsServiceAccountsGrantsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsGrantsListQueryToJSON serializes a IntegrationsServiceAccountsGrantsListQuery to JSON.
func MapIntegrationsServiceAccountsGrantsListQueryToJSON(v *IntegrationsServiceAccountsGrantsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
