package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/integrations/serviceaccounts"
)

// IntegrationsServiceAccountsEndpoint provides access to an integration service account is a shared set of credentials for an integration. Portal consumers it is available to can use it instead of connecting their own account.
type IntegrationsServiceAccountsEndpoint struct {
	client *endpoint.Client
}

// NewIntegrationsServiceAccountsEndpoint creates a new IntegrationsServiceAccountsEndpoint.
func NewIntegrationsServiceAccountsEndpoint(client *endpoint.Client) *IntegrationsServiceAccountsEndpoint {
	return &IntegrationsServiceAccountsEndpoint{client: client}
}

// IntegrationsServiceAccountsEndpointCreateBody contains the request body for Create.
type IntegrationsServiceAccountsEndpointCreateBody struct {
	// IntegrationInstanceId - Active integration instance that holds the shared credentials. It can’t belong to a consumer connection, a magic MCP server or another service account.
	IntegrationInstanceId *string `json:"integration_instance_id,omitempty"`
	// ProviderAuthConfigId - Auth config that holds the shared credentials, for one of the integration’s providers. An integration instance is created for it and archived with the service account. The auth config itself is kept.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
	// Name - Display name. Consumers see it as the account’s label.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability string `json:"availability"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another. Requires `availability` `everyone`. The previous default service account stops being the default.
	IsDefault *bool `json:"is_default,omitempty"`
}

// IntegrationsServiceAccountsEndpointListParams contains optional query parameters for List.
type IntegrationsServiceAccountsEndpointListParams struct {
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

// IntegrationsServiceAccountsEndpointUpdateBody contains the request body for Update.
type IntegrationsServiceAccountsEndpointUpdateBody struct {
	// Name - Display name. Consumers see it as the account’s label.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Availability - `everyone` lets every consumer with access to the integration use it. `granted` limits it to the consumers and groups it is granted to.
	Availability *string `json:"availability,omitempty"`
	// IsDefault - When `true`, consumers use this account unless they connect their own or pick another. Requires `availability` `everyone`. The previous default service account stops being the default.
	IsDefault *bool `json:"is_default,omitempty"`
}

// IntegrationsServiceAccountsEndpointAddProviderBody contains the request body for AddProvider.
type IntegrationsServiceAccountsEndpointAddProviderBody struct {
	// IntegrationProviderId - Integration provider to add to the service account.
	IntegrationProviderId string `json:"integration_provider_id"`
	// RedirectUrl - Where to send the user once setup completes.
	RedirectUrl *string `json:"redirect_url,omitempty"`
}

// IntegrationsServiceAccountsEndpointReauthenticateBody contains the request body for Reauthenticate.
type IntegrationsServiceAccountsEndpointReauthenticateBody struct {
	// IntegrationInstanceProviderId - Provider of the service account’s integration instance to reconnect. Required when the instance has more than one provider.
	IntegrationInstanceProviderId *string `json:"integration_instance_provider_id,omitempty"`
	// RedirectUrl - Where to send the user once setup completes.
	RedirectUrl *string `json:"redirect_url,omitempty"`
}

// Create creates a service account that shares the credentials of an auth config or of an active integration instance. Pass exactly one of `provider_auth_config_id` and `integration_instance_id`.
func (e *IntegrationsServiceAccountsEndpoint) Create(instanceId string, integrationId string, body *IntegrationsServiceAccountsEndpointCreateBody) (*serviceaccounts.IntegrationsServiceAccountsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts"},
		Body: body,
	}
	var result serviceaccounts.IntegrationsServiceAccountsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List returns a paginated list of the integration’s service accounts.
func (e *IntegrationsServiceAccountsEndpoint) List(instanceId string, integrationId string, params *IntegrationsServiceAccountsEndpointListParams) (*serviceaccounts.IntegrationsServiceAccountsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "integrations", integrationId, "service-accounts"},
		Query: query,
	}
	var result serviceaccounts.IntegrationsServiceAccountsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a service account.
func (e *IntegrationsServiceAccountsEndpoint) Get(instanceId string, integrationId string, serviceAccountId string) (*serviceaccounts.IntegrationsServiceAccountsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId},
	}
	var result serviceaccounts.IntegrationsServiceAccountsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a service account. Omitted fields keep their current value.
func (e *IntegrationsServiceAccountsEndpoint) Update(instanceId string, integrationId string, serviceAccountId string, body *IntegrationsServiceAccountsEndpointUpdateBody) (*serviceaccounts.IntegrationsServiceAccountsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId},
		Body: body,
	}
	var result serviceaccounts.IntegrationsServiceAccountsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete archives a service account. Consumers using it lose access to its credentials.
func (e *IntegrationsServiceAccountsEndpoint) Delete(instanceId string, integrationId string, serviceAccountId string) (*serviceaccounts.IntegrationsServiceAccountsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId},
	}
	var result serviceaccounts.IntegrationsServiceAccountsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddProvider creates an integration setup session that adds one integration provider to the service account’s integration instance. Use it when the published flow gives consumers a provider the service account has no credentials for.
func (e *IntegrationsServiceAccountsEndpoint) AddProvider(instanceId string, integrationId string, serviceAccountId string, body *IntegrationsServiceAccountsEndpointAddProviderBody) (*serviceaccounts.IntegrationsServiceAccountsAddProviderOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "add-provider"},
		Body: body,
	}
	var result serviceaccounts.IntegrationsServiceAccountsAddProviderOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Reauthenticate creates an integration setup session that replaces the service account’s credentials. Consumers keep using the service account and get the new credentials once the setup succeeds.
func (e *IntegrationsServiceAccountsEndpoint) Reauthenticate(instanceId string, integrationId string, serviceAccountId string, body *IntegrationsServiceAccountsEndpointReauthenticateBody) (*serviceaccounts.IntegrationsServiceAccountsReauthenticateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "integrations", integrationId, "service-accounts", serviceAccountId, "reauthenticate"},
		Body: body,
	}
	var result serviceaccounts.IntegrationsServiceAccountsReauthenticateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
