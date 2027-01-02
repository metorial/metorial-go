package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/signin"
)

// AiGatewaySignInEndpoint provides access to lets employees sign in to approved apps through a portal’s OIDC connection. The gateway checks portal access and applies each employee’s rules and limits.
type AiGatewaySignInEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewaySignInEndpoint creates a new AiGatewaySignInEndpoint.
func NewAiGatewaySignInEndpoint(client *endpoint.Client) *AiGatewaySignInEndpoint {
	return &AiGatewaySignInEndpoint{client: client}
}

// AiGatewaySignInEndpointUpdateBody contains the request body for Update.
type AiGatewaySignInEndpointUpdateBody struct {
	// ExpectedUpdatedAt - Last update time returned by the sign-in settings. Use null to enable employee access for the first time.
	ExpectedUpdatedAt *string `json:"expected_updated_at,omitempty"`
	// EmployeeAccess - Portal membership requirements and approved apps for employee sign-in.
	EmployeeAccess map[string]any `json:"employee_access"`
}

// AiGatewaySignInEndpointResetLinkBody contains the request body for ResetLink.
type AiGatewaySignInEndpointResetLinkBody struct {
	// ConsumerId - ID of the consumer currently linked to the company account.
	ConsumerId string `json:"consumer_id"`
}

// AiGatewaySignInEndpointDeleteParams contains optional query parameters for Delete.
type AiGatewaySignInEndpointDeleteParams struct {
	// ExpectedUpdatedAt - Last update time returned by the sign-in settings.
	ExpectedUpdatedAt string `json:"expected_updated_at"`
}

// Get retrieves the portal, access groups and apps configured for employee sign-in. Callers with portal access can also see available OIDC connections.
func (e *AiGatewaySignInEndpoint) Get(instanceId string) (*signin.AiGatewaySignInGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "sign-in"},
	}
	var result signin.AiGatewaySignInGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update replaces the employee access settings. The selected portal connection supplies the issuer. The registered apps determine which tokens the gateway accepts.
func (e *AiGatewaySignInEndpoint) Update(instanceId string, body *AiGatewaySignInEndpointUpdateBody) (*signin.AiGatewaySignInUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "sign-in"},
		Body: body,
	}
	var result signin.AiGatewaySignInUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ResetLink forgets one consumer’s company account link in this instance. The next sign-in must match the directory and pass portal access checks again. Requires gateway management and sign-in write access.
func (e *AiGatewaySignInEndpoint) ResetLink(instanceId string, body *AiGatewaySignInEndpointResetLinkBody) (*signin.AiGatewaySignInResetLinkOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "sign-in", "reset-link"},
		Body: body,
	}
	var result signin.AiGatewaySignInResetLinkOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete turns off employee access if the settings have not changed. Apps that use a company account lose access. Gateway tokens keep working.
func (e *AiGatewaySignInEndpoint) Delete(instanceId string, params *AiGatewaySignInEndpointDeleteParams) (*signin.AiGatewaySignInDeleteOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "sign-in"},
		Query: query,
	}
	var result signin.AiGatewaySignInDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
