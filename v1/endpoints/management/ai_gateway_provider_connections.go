package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/providerconnections"
)

// AiGatewayProviderConnectionsEndpoint provides access to your own credentials for an upstream provider such as OpenAI or Anthropic. The gateway routes requests through them, so the provider bills you directly.
type AiGatewayProviderConnectionsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayProviderConnectionsEndpoint creates a new AiGatewayProviderConnectionsEndpoint.
func NewAiGatewayProviderConnectionsEndpoint(client *endpoint.Client) *AiGatewayProviderConnectionsEndpoint {
	return &AiGatewayProviderConnectionsEndpoint{client: client}
}

// AiGatewayProviderConnectionsEndpointListParams contains optional query parameters for List.
type AiGatewayProviderConnectionsEndpointListParams struct {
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
	// Id - Only connections with one of these IDs.
	Id *any `json:"id,omitempty"`
	// Provider - Only connections to one of the providers with these slugs, for example `openai`.
	Provider *any `json:"provider,omitempty"`
	// Status - Only connections with one of these statuses
	Status *any `json:"status,omitempty"`
}

// AiGatewayProviderConnectionsEndpointCreateBody contains the request body for Create.
type AiGatewayProviderConnectionsEndpointCreateBody struct {
	// Provider - The slug of the provider to connect, e.g. openai or anthropic, or the slug or ID of a custom provider
	Provider string `json:"provider"`
	// ConnectionId - The `connection_id` from the federation setup endpoint, for a connection that signs in through identity federation.
	ConnectionId *string `json:"connection_id,omitempty"`
	// Name - A name for the connection. Defaults to the provider's name, with a number added when another connection already uses it.
	Name *string `json:"name,omitempty"`
	// Description - A description of the connection
	Description *string `json:"description,omitempty"`
	// Priority - Connections with a higher priority are tried first when several connections can serve a request. Between -1000 and 1000, defaults to 0.
	Priority *float64 `json:"priority,omitempty"`
	// Credentials - Credentials for the provider. `mode` picks the sign-in method of a provider with several. A custom provider takes `headers` and `queryParams` maps sent with every request. Checked with the provider before they are saved, stored encrypted and never returned.
	Credentials map[string]any `json:"credentials"`
	// Config - Provider-specific settings that are not secret, e.g. { "resourceName": "my-resource" } for Azure
	Config *map[string]any `json:"config,omitempty"`
	// Features - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
	Features *map[string]any `json:"features,omitempty"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
	PricingOverride *nullable.Nullable[map[string]any] `json:"pricing_override,omitempty"`
}

// AiGatewayProviderConnectionsEndpointPrepareFederationBody contains the request body for PrepareFederation.
type AiGatewayProviderConnectionsEndpointPrepareFederationBody struct {
	// WorkloadIdentityProvider - Full name of a Google Cloud workload identity pool provider, to get its audience.
	WorkloadIdentityProvider *string `json:"workload_identity_provider,omitempty"`
}

// AiGatewayProviderConnectionsEndpointGetFederationSetupParams contains optional query parameters for GetFederationSetup.
type AiGatewayProviderConnectionsEndpointGetFederationSetupParams struct {
	// WorkloadIdentityProvider - Full name of a Google Cloud workload identity pool provider, to get its audience.
	WorkloadIdentityProvider *string `json:"workload_identity_provider,omitempty"`
}

// AiGatewayProviderConnectionsEndpointUpdateBody contains the request body for Update.
type AiGatewayProviderConnectionsEndpointUpdateBody struct {
	// Name - A name for the connection
	Name *string `json:"name,omitempty"`
	// Description - A description of the connection
	Description *string `json:"description,omitempty"`
	// Priority - Connections with a higher priority are tried first when several connections can serve a request. Between -1000 and 1000, defaults to 0.
	Priority *float64 `json:"priority,omitempty"`
	// Credentials - New credentials that replace the stored ones. Checked with the provider before they are saved, and never returned.
	Credentials *map[string]any `json:"credentials,omitempty"`
	// Config - Provider-specific settings that are not secret, e.g. { "resourceName": "my-resource" } for Azure
	Config *map[string]any `json:"config,omitempty"`
	// Features - Capabilities of the provider account behind the connection. Replaces the existing features when updated.
	Features *map[string]any `json:"features,omitempty"`
	// PricingOverride - Prices you pay this provider when they differ from the catalog, e.g. because of a negotiated discount. Used to calculate the cost of requests routed through the connection. Replaces the existing override when updated; pass null to use catalog prices.
	PricingOverride *nullable.Nullable[map[string]any] `json:"pricing_override,omitempty"`
}

// List returns a paginated list of provider connections. Deleted connections are not included.
func (e *AiGatewayProviderConnectionsEndpoint) List(instanceId string, params *AiGatewayProviderConnectionsEndpointListParams) (*providerconnections.AiGatewayProviderConnectionsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "provider-connections"},
		Query: query,
	}
	var result providerconnections.AiGatewayProviderConnectionsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a provider connection by ID. The credentials are never returned.
func (e *AiGatewayProviderConnectionsEndpoint) Get(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId},
	}
	var result providerconnections.AiGatewayProviderConnectionsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create connects a provider with your own credentials. The credentials are checked with the provider first, and the request fails if the provider rejects them.
func (e *AiGatewayProviderConnectionsEndpoint) Create(instanceId string, body *AiGatewayProviderConnectionsEndpointCreateBody) (*providerconnections.AiGatewayProviderConnectionsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections"},
		Body: body,
	}
	var result providerconnections.AiGatewayProviderConnectionsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// PrepareFederation reserves the ID of a new provider connection that signs in through cloud identity federation, and returns the issuer, subject and audiences to trust in your cloud. Create the trust, then create the connection with the returned `connection_id`.
func (e *AiGatewayProviderConnectionsEndpoint) PrepareFederation(instanceId string, body *AiGatewayProviderConnectionsEndpointPrepareFederationBody) (*providerconnections.AiGatewayProviderConnectionsPrepareFederationOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", "federation-setup"},
		Body: body,
	}
	var result providerconnections.AiGatewayProviderConnectionsPrepareFederationOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFederationSetup returns the issuer, subject and audiences to trust in your cloud, so the connection can sign in through cloud identity federation.
func (e *AiGatewayProviderConnectionsEndpoint) GetFederationSetup(instanceId string, connectionId string, params *AiGatewayProviderConnectionsEndpointGetFederationSetupParams) (*providerconnections.AiGatewayProviderConnectionsGetFederationSetupOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "federation-setup"},
		Query: query,
	}
	var result providerconnections.AiGatewayProviderConnectionsGetFederationSetupOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates a provider connection. New credentials or config are checked with the provider first, and the request fails if the provider rejects them.
func (e *AiGatewayProviderConnectionsEndpoint) Update(instanceId string, connectionId string, body *AiGatewayProviderConnectionsEndpointUpdateBody) (*providerconnections.AiGatewayProviderConnectionsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId},
		Body: body,
	}
	var result providerconnections.AiGatewayProviderConnectionsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a provider connection. Requests are no longer routed through it and its credentials are discarded.
func (e *AiGatewayProviderConnectionsEndpoint) Delete(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId},
	}
	var result providerconnections.AiGatewayProviderConnectionsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Check checks the credentials with the provider now and updates the status. Disabled connections cannot be checked.
func (e *AiGatewayProviderConnectionsEndpoint) Check(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsCheckOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "check"},
	}
	var result providerconnections.AiGatewayProviderConnectionsCheckOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Enable turns a disabled connection back on and checks its credentials with the provider.
func (e *AiGatewayProviderConnectionsEndpoint) Enable(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsEnableOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "enable"},
	}
	var result providerconnections.AiGatewayProviderConnectionsEnableOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetDecisionDefault makes a decision model connection the instance's default for its provider. Virtual models that don't name a connection run their decision model through it, instead of Metorial's key. Replaces the provider's previous default.
func (e *AiGatewayProviderConnectionsEndpoint) SetDecisionDefault(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsSetDecisionDefaultOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "set-decision-default"},
	}
	var result providerconnections.AiGatewayProviderConnectionsSetDecisionDefaultOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UnsetDecisionDefault stops using a connection as the instance's default for its decision model provider. Virtual models that don't name a connection fall back to Metorial's key where it is available.
func (e *AiGatewayProviderConnectionsEndpoint) UnsetDecisionDefault(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsUnsetDecisionDefaultOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "unset-decision-default"},
	}
	var result providerconnections.AiGatewayProviderConnectionsUnsetDecisionDefaultOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Disable turns a connection off without deleting it. Requests are not routed through it and its credentials are not checked until it is enabled again.
func (e *AiGatewayProviderConnectionsEndpoint) Disable(instanceId string, connectionId string) (*providerconnections.AiGatewayProviderConnectionsDisableOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "provider-connections", connectionId, "disable"},
	}
	var result providerconnections.AiGatewayProviderConnectionsDisableOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
