package serviceaccounts

import (
	"encoding/json"
	"time"
)

// IntegrationsServiceAccountsListOutputItems represents the integrations service accounts list output items type.
type IntegrationsServiceAccountsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the service account. Consumers can no longer use it.
	Status string `json:"status"`
	// AuthStatus - `needs_reauth` when the shared credentials stopped working. Reauthenticate the service account to fix it.
	AuthStatus string `json:"auth_status"`
	// Name - Display name. Consumers see it as the account’s label.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability string `json:"availability"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another.
	IsDefault bool `json:"is_default"`
	// IntegrationId - Integration the service account connects to.
	IntegrationId string `json:"integration_id"`
	// IntegrationInstanceId - Integration instance holding the shared credentials.
	IntegrationInstanceId string `json:"integration_instance_id"`
	// ProviderAuthConfigId - Auth config the service account signs in with. `null` when it signs in to several providers or to none.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// CreatedByActorId - Actor that created the service account. `null` when unknown.
	CreatedByActorId *string `json:"created_by_actor_id,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// IntegrationsServiceAccountsListOutputPagination represents the integrations service accounts list output pagination type.
type IntegrationsServiceAccountsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// IntegrationsServiceAccountsListOutput represents the integrations service accounts list output type.
type IntegrationsServiceAccountsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                          `json:"object"`
	Items      []IntegrationsServiceAccountsListOutputItems    `json:"items"`
	Pagination IntegrationsServiceAccountsListOutputPagination `json:"pagination"`
}

// MapIntegrationsServiceAccountsListOutputFromJSON deserializes JSON data into a IntegrationsServiceAccountsListOutput.
func MapIntegrationsServiceAccountsListOutputFromJSON(data []byte) (*IntegrationsServiceAccountsListOutput, error) {
	var v IntegrationsServiceAccountsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsListOutputToJSON serializes a IntegrationsServiceAccountsListOutput to JSON.
func MapIntegrationsServiceAccountsListOutputToJSON(v *IntegrationsServiceAccountsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// IntegrationsServiceAccountsListQuery represents the integrations service accounts list query type.
type IntegrationsServiceAccountsListQuery struct {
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
	// Status - Only return service accounts with one of these statuses. Defaults to `active`.
	Status *any `json:"status,omitempty"`
}

// MapIntegrationsServiceAccountsListQueryFromJSON deserializes JSON data into a IntegrationsServiceAccountsListQuery.
func MapIntegrationsServiceAccountsListQueryFromJSON(data []byte) (*IntegrationsServiceAccountsListQuery, error) {
	var v IntegrationsServiceAccountsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsServiceAccountsListQueryToJSON serializes a IntegrationsServiceAccountsListQuery to JSON.
func MapIntegrationsServiceAccountsListQueryToJSON(v *IntegrationsServiceAccountsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
