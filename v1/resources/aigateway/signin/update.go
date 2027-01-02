package signin

import (
	"encoding/json"
	"time"
)

// AiGatewaySignInUpdateOutputEmployeeAccessApps represents the ai gateway sign in update output employee access apps type.
type AiGatewaySignInUpdateOutputEmployeeAccessApps struct {
	// Kind - App employees use to connect to the gateway.
	Kind string `json:"kind"`
	// ClientId - Public client ID registered with the identity provider.
	ClientId string `json:"client_id"`
	// Audience - API audience for Codex access tokens.
	Audience *string `json:"audience,omitempty"`
	// Scope - OAuth scopes for the gateway API in Codex.
	Scope *string `json:"scope,omitempty"`
	// Model - Default gateway model ID in the managed Codex configuration.
	Model *string `json:"model,omitempty"`
}

// AiGatewaySignInUpdateOutputEmployeeAccess - Portal and app requirements for employee access.
type AiGatewaySignInUpdateOutputEmployeeAccess struct {
	// PortalId - ID of the portal that provides employee access.
	PortalId string `json:"portal_id"`
	// ConnectionId - ID of the portal’s OIDC connection.
	ConnectionId string `json:"connection_id"`
	// GroupIds - IDs of the portal access groups that grant access. An empty list allows all eligible portal members.
	GroupIds []string `json:"group_ids"`
	// Apps - Apps approved for employee sign-in.
	Apps []AiGatewaySignInUpdateOutputEmployeeAccessApps `json:"apps"`
}

// AiGatewaySignInUpdateOutputConnections represents the ai gateway sign in update output connections type.
type AiGatewaySignInUpdateOutputConnections struct {
	// PortalId - ID of the portal that owns this connection.
	PortalId string `json:"portal_id"`
	// PortalName - Name of the portal that offers this connection.
	PortalName string `json:"portal_name"`
	// ConnectionId - ID of the OIDC connection.
	ConnectionId string `json:"connection_id"`
	// Name - Name of the OIDC connection.
	Name string `json:"name"`
	// Issuer - Issuer URL of the identity provider.
	Issuer string `json:"issuer"`
	// AuthorizationEndpoint - Authorization URL for the registered apps.
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	// TokenEndpoint - URL where apps exchange an authorization code for tokens.
	TokenEndpoint string `json:"token_endpoint"`
}

// AiGatewaySignInUpdateOutput represents the ai gateway sign in update output type.
type AiGatewaySignInUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Enabled - Whether people can use the AI gateway with their company account.
	Enabled bool `json:"enabled"`
	// Issuer - Issuer URL of the identity provider whose tokens are accepted.
	Issuer *string `json:"issuer,omitempty"`
	// Audiences - Audiences a token must be issued for, usually the client IDs of your apps at the identity provider.
	Audiences []string `json:"audiences"`
	// EmployeeAccess - Portal and app requirements for employee access.
	EmployeeAccess *AiGatewaySignInUpdateOutputEmployeeAccess `json:"employee_access,omitempty"`
	// Connections - Active OIDC connections visible to the caller when retrieving or updating employee access.
	Connections []AiGatewaySignInUpdateOutputConnections `json:"connections"`
	// InferenceUrl - Base URL for apps that sign in with a company account. Unlike the general inference URL, it names the instance.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewaySignInUpdateOutputFromJSON deserializes JSON data into a AiGatewaySignInUpdateOutput.
func MapAiGatewaySignInUpdateOutputFromJSON(data []byte) (*AiGatewaySignInUpdateOutput, error) {
	var v AiGatewaySignInUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInUpdateOutputToJSON serializes a AiGatewaySignInUpdateOutput to JSON.
func MapAiGatewaySignInUpdateOutputToJSON(v *AiGatewaySignInUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewaySignInUpdateBodyEmployeeAccessApps represents the ai gateway sign in update body employee access apps type.
type AiGatewaySignInUpdateBodyEmployeeAccessApps struct {
	// Kind - App employees use to connect to the gateway.
	Kind string `json:"kind"`
	// ClientId - Public client ID of the app registration at the identity provider.
	ClientId string `json:"client_id"`
	// Audience - API audience for Codex access tokens. Required for Codex.
	Audience *string `json:"audience,omitempty"`
	// Scope - Space-separated OAuth scopes for the gateway API. Required for Codex.
	Scope *string `json:"scope,omitempty"`
	// Model - Default gateway model ID in the managed configuration. Required for Codex.
	Model *string `json:"model,omitempty"`
}

// AiGatewaySignInUpdateBodyEmployeeAccess - Portal membership requirements and approved apps for employee sign-in.
type AiGatewaySignInUpdateBodyEmployeeAccess struct {
	// PortalId - ID of the portal whose members can sign in.
	PortalId string `json:"portal_id"`
	// ConnectionId - ID of an active OIDC connection on the selected portal.
	ConnectionId string `json:"connection_id"`
	// GroupIds - IDs of up to 100 access groups on this portal. Employees must belong to at least one. An empty list allows all eligible portal members.
	GroupIds []string `json:"group_ids"`
	// Apps - App registrations to accept. Include each app at most once.
	Apps []AiGatewaySignInUpdateBodyEmployeeAccessApps `json:"apps"`
}

// AiGatewaySignInUpdateBody represents the ai gateway sign in update body type.
type AiGatewaySignInUpdateBody struct {
	// ExpectedUpdatedAt - Last update time returned by the sign-in settings. Use null to enable employee access for the first time.
	ExpectedUpdatedAt *time.Time `json:"expected_updated_at,omitempty"`
	// EmployeeAccess - Portal membership requirements and approved apps for employee sign-in.
	EmployeeAccess AiGatewaySignInUpdateBodyEmployeeAccess `json:"employee_access"`
}

// MapAiGatewaySignInUpdateBodyFromJSON deserializes JSON data into a AiGatewaySignInUpdateBody.
func MapAiGatewaySignInUpdateBodyFromJSON(data []byte) (*AiGatewaySignInUpdateBody, error) {
	var v AiGatewaySignInUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInUpdateBodyToJSON serializes a AiGatewaySignInUpdateBody to JSON.
func MapAiGatewaySignInUpdateBodyToJSON(v *AiGatewaySignInUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
