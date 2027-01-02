package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/integrations/serviceaccounts/grants"
)

// IntegrationsServiceAccountsGrantsEndpoint provides access to an integration service account is a shared set of credentials for an integration. Portal consumers it is available to can use it instead of connecting their own account.
type IntegrationsServiceAccountsGrantsEndpoint struct {
	client *endpoint.Client
}

// NewIntegrationsServiceAccountsGrantsEndpoint creates a new IntegrationsServiceAccountsGrantsEndpoint.
func NewIntegrationsServiceAccountsGrantsEndpoint(client *endpoint.Client) *IntegrationsServiceAccountsGrantsEndpoint {
	return &IntegrationsServiceAccountsGrantsEndpoint{client: client}
}

// IntegrationsServiceAccountsGrantsEndpointListParams contains optional query parameters for List.
type IntegrationsServiceAccountsGrantsEndpointListParams struct {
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

// IntegrationsServiceAccountsGrantsEndpointCreateBody contains the request body for Create.
type IntegrationsServiceAccountsGrantsEndpointCreateBody struct {
	// ConsumerGroupId - Consumer group to grant. Pass this or `consumer_profile_id`.
	ConsumerGroupId *string `json:"consumer_group_id,omitempty"`
	// ConsumerProfileId - Consumer to grant. Pass this or `consumer_group_id`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// IsDefault - When `true`, the service account is preselected for the group’s members. Defaults to `false` on create.
	IsDefault *bool `json:"is_default,omitempty"`
}

// IntegrationsServiceAccountsGrantsEndpointUpdateBody contains the request body for Update.
type IntegrationsServiceAccountsGrantsEndpointUpdateBody struct {
	// IsDefault - When `true`, the service account is preselected for the group’s members. Defaults to `false` on create.
	IsDefault *bool `json:"is_default,omitempty"`
}

// List returns a paginated list of a service account’s grants.
func (e *IntegrationsServiceAccountsGrantsEndpoint) List(instanceId string, integrationId string, serviceAccountId string, params *IntegrationsServiceAccountsGrantsEndpointListParams) (*grants.IntegrationsServiceAccountsGrantsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "grants"},
		Query: query,
	}
	var result grants.IntegrationsServiceAccountsGrantsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a service account grant.
func (e *IntegrationsServiceAccountsGrantsEndpoint) Get(instanceId string, integrationId string, serviceAccountId string, grantId string) (*grants.IntegrationsServiceAccountsGrantsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "grants", grantId},
	}
	var result grants.IntegrationsServiceAccountsGrantsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create grants a consumer group, or a single consumer, use of a service account. Granting the same target again returns the existing grant.
func (e *IntegrationsServiceAccountsGrantsEndpoint) Create(instanceId string, integrationId string, serviceAccountId string, body *IntegrationsServiceAccountsGrantsEndpointCreateBody) (*grants.IntegrationsServiceAccountsGrantsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "grants"},
		Body: body,
	}
	var result grants.IntegrationsServiceAccountsGrantsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a service account grant. Omitted fields keep their current value.
func (e *IntegrationsServiceAccountsGrantsEndpoint) Update(instanceId string, integrationId string, serviceAccountId string, grantId string, body *IntegrationsServiceAccountsGrantsEndpointUpdateBody) (*grants.IntegrationsServiceAccountsGrantsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "grants", grantId},
		Body: body,
	}
	var result grants.IntegrationsServiceAccountsGrantsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a grant. Consumers that only had the service account through it lose access to it.
func (e *IntegrationsServiceAccountsGrantsEndpoint) Delete(instanceId string, integrationId string, serviceAccountId string, grantId string) (*grants.IntegrationsServiceAccountsGrantsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "grants", grantId},
	}
	var result grants.IntegrationsServiceAccountsGrantsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
