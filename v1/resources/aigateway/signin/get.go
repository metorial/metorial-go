package signin

import (
	"encoding/json"
	"time"
)

// AiGatewaySignInGetOutputEmployeeAccessApps represents the ai gateway sign in get output employee access apps type.
type AiGatewaySignInGetOutputEmployeeAccessApps struct {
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

// AiGatewaySignInGetOutputEmployeeAccess - Portal and app requirements for employee access.
type AiGatewaySignInGetOutputEmployeeAccess struct {
	// PortalId - ID of the portal that provides employee access.
	PortalId string `json:"portal_id"`
	// ConnectionId - ID of the portal’s OIDC connection.
	ConnectionId string `json:"connection_id"`
	// GroupIds - IDs of the portal access groups that grant access. An empty list allows all eligible portal members.
	GroupIds []string `json:"group_ids"`
	// Apps - Apps approved for employee sign-in.
	Apps []AiGatewaySignInGetOutputEmployeeAccessApps `json:"apps"`
}

// AiGatewaySignInGetOutputConnections represents the ai gateway sign in get output connections type.
type AiGatewaySignInGetOutputConnections struct {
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

// AiGatewaySignInGetOutput represents the ai gateway sign in get output type.
type AiGatewaySignInGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Enabled - Whether people can use the AI gateway with their company account.
	Enabled bool `json:"enabled"`
	// Issuer - Issuer URL of the identity provider whose tokens are accepted.
	Issuer *string `json:"issuer,omitempty"`
	// Audiences - Audiences a token must be issued for, usually the client IDs of your apps at the identity provider.
	Audiences []string `json:"audiences"`
	// EmployeeAccess - Portal and app requirements for employee access.
	EmployeeAccess *AiGatewaySignInGetOutputEmployeeAccess `json:"employee_access,omitempty"`
	// Connections - Active OIDC connections visible to the caller when retrieving or updating employee access.
	Connections []AiGatewaySignInGetOutputConnections `json:"connections"`
	// InferenceUrl - Base URL for apps that sign in with a company account. Unlike the general inference URL, it names the instance.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewaySignInGetOutputFromJSON deserializes JSON data into a AiGatewaySignInGetOutput.
func MapAiGatewaySignInGetOutputFromJSON(data []byte) (*AiGatewaySignInGetOutput, error) {
	var v AiGatewaySignInGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInGetOutputToJSON serializes a AiGatewaySignInGetOutput to JSON.
func MapAiGatewaySignInGetOutputToJSON(v *AiGatewaySignInGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
