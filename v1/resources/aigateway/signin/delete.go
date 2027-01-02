package signin

import (
	"encoding/json"
	"time"
)

// AiGatewaySignInDeleteOutputEmployeeAccessApps represents the ai gateway sign in delete output employee access apps type.
type AiGatewaySignInDeleteOutputEmployeeAccessApps struct {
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

// AiGatewaySignInDeleteOutputEmployeeAccess - Portal and app requirements for employee access.
type AiGatewaySignInDeleteOutputEmployeeAccess struct {
	// PortalId - ID of the portal that provides employee access.
	PortalId string `json:"portal_id"`
	// ConnectionId - ID of the portal’s OIDC connection.
	ConnectionId string `json:"connection_id"`
	// GroupIds - IDs of the portal access groups that grant access. An empty list allows all eligible portal members.
	GroupIds []string `json:"group_ids"`
	// Apps - Apps approved for employee sign-in.
	Apps []AiGatewaySignInDeleteOutputEmployeeAccessApps `json:"apps"`
}

// AiGatewaySignInDeleteOutputConnections represents the ai gateway sign in delete output connections type.
type AiGatewaySignInDeleteOutputConnections struct {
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

// AiGatewaySignInDeleteOutput represents the ai gateway sign in delete output type.
type AiGatewaySignInDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Enabled - Whether people can use the AI gateway with their company account.
	Enabled bool `json:"enabled"`
	// Issuer - Issuer URL of the identity provider whose tokens are accepted.
	Issuer *string `json:"issuer,omitempty"`
	// Audiences - Audiences a token must be issued for, usually the client IDs of your apps at the identity provider.
	Audiences []string `json:"audiences"`
	// EmployeeAccess - Portal and app requirements for employee access.
	EmployeeAccess *AiGatewaySignInDeleteOutputEmployeeAccess `json:"employee_access,omitempty"`
	// Connections - Active OIDC connections visible to the caller when retrieving or updating employee access.
	Connections []AiGatewaySignInDeleteOutputConnections `json:"connections"`
	// InferenceUrl - Base URL for apps that sign in with a company account. Unlike the general inference URL, it names the instance.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewaySignInDeleteOutputFromJSON deserializes JSON data into a AiGatewaySignInDeleteOutput.
func MapAiGatewaySignInDeleteOutputFromJSON(data []byte) (*AiGatewaySignInDeleteOutput, error) {
	var v AiGatewaySignInDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInDeleteOutputToJSON serializes a AiGatewaySignInDeleteOutput to JSON.
func MapAiGatewaySignInDeleteOutputToJSON(v *AiGatewaySignInDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewaySignInDeleteQuery represents the ai gateway sign in delete query type.
type AiGatewaySignInDeleteQuery struct {
	// ExpectedUpdatedAt - Last update time returned by the sign-in settings.
	ExpectedUpdatedAt time.Time `json:"expected_updated_at"`
}

// MapAiGatewaySignInDeleteQueryFromJSON deserializes JSON data into a AiGatewaySignInDeleteQuery.
func MapAiGatewaySignInDeleteQueryFromJSON(data []byte) (*AiGatewaySignInDeleteQuery, error) {
	var v AiGatewaySignInDeleteQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInDeleteQueryToJSON serializes a AiGatewaySignInDeleteQuery to JSON.
func MapAiGatewaySignInDeleteQueryToJSON(v *AiGatewaySignInDeleteQuery) ([]byte, error) {
	return json.Marshal(v)
}
