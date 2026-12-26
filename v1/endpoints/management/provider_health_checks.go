package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/providerhealthchecks"
)

// ProviderHealthChecksEndpoint provides access to a provider health check is the result of testing whether a provider deployment works. It records whether Metorial could reach the provider and whether the provider accepted the connected credentials.
type ProviderHealthChecksEndpoint struct {
	client *endpoint.Client
}

// NewProviderHealthChecksEndpoint creates a new ProviderHealthChecksEndpoint.
func NewProviderHealthChecksEndpoint(client *endpoint.Client) *ProviderHealthChecksEndpoint {
	return &ProviderHealthChecksEndpoint{client: client}
}

// ProviderHealthChecksEndpointListParams contains optional query parameters for List.
type ProviderHealthChecksEndpointListParams struct {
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
	// ProviderDeploymentId - Only return health checks of these provider deployments.
	ProviderDeploymentId *any `json:"provider_deployment_id,omitempty"`
	// Type - Only return health checks of these types.
	Type *any `json:"type,omitempty"`
	// Status - Only return health checks with one of these statuses.
	Status *any `json:"status,omitempty"`
}

// ProviderHealthChecksEndpointCreateBody contains the request body for Create.
type ProviderHealthChecksEndpointCreateBody struct {
	// ProviderDeploymentId - Provider deployment to check.
	ProviderDeploymentId string `json:"provider_deployment_id"`
	// ProviderConfigId - Config to check with. Defaults to the provider deployment's default config.
	ProviderConfigId *string `json:"provider_config_id,omitempty"`
	// ProviderAuthConfigId - Auth config whose credentials to check. Defaults to the provider deployment's default auth config.
	ProviderAuthConfigId *string `json:"provider_auth_config_id,omitempty"`
}

// List returns a paginated list of provider health checks. Health checks are kept for 30 days.
func (e *ProviderHealthChecksEndpoint) List(instanceId string, params *ProviderHealthChecksEndpointListParams) (*providerhealthchecks.ProviderHealthChecksListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "provider-health-checks"},
		Query: query,
	}
	var result providerhealthchecks.ProviderHealthChecksListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a provider health check.
func (e *ProviderHealthChecksEndpoint) Get(instanceId string, providerHealthCheckId string) (*providerhealthchecks.ProviderHealthChecksGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "provider-health-checks", providerHealthCheckId},
	}
	var result providerhealthchecks.ProviderHealthChecksGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create connects to the provider with the provider deployment and its connected account, and returns the result. Fails with `health_checks_disabled` when health checks are disabled for the provider deployment.
func (e *ProviderHealthChecksEndpoint) Create(instanceId string, body *ProviderHealthChecksEndpointCreateBody) (*providerhealthchecks.ProviderHealthChecksCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "provider-health-checks"},
		Body: body,
	}
	var result providerhealthchecks.ProviderHealthChecksCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
