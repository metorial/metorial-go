package signin

import (
	"encoding/json"
	"time"
)

// AiGatewaySignInResetLinkOutputEmployeeAccessApps represents the ai gateway sign in reset link output employee access apps type.
type AiGatewaySignInResetLinkOutputEmployeeAccessApps struct {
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

// AiGatewaySignInResetLinkOutputEmployeeAccess - Portal and app requirements for employee access.
type AiGatewaySignInResetLinkOutputEmployeeAccess struct {
	// PortalId - ID of the portal that provides employee access.
	PortalId string `json:"portal_id"`
	// ConnectionId - ID of the portal’s OIDC connection.
	ConnectionId string `json:"connection_id"`
	// GroupIds - IDs of the portal access groups that grant access. An empty list allows all eligible portal members.
	GroupIds []string `json:"group_ids"`
	// Apps - Apps approved for employee sign-in.
	Apps []AiGatewaySignInResetLinkOutputEmployeeAccessApps `json:"apps"`
}

// AiGatewaySignInResetLinkOutputConnections represents the ai gateway sign in reset link output connections type.
type AiGatewaySignInResetLinkOutputConnections struct {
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

// AiGatewaySignInResetLinkOutput represents the ai gateway sign in reset link output type.
type AiGatewaySignInResetLinkOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Enabled - Whether people can use the AI gateway with their company account.
	Enabled bool `json:"enabled"`
	// Issuer - Issuer URL of the identity provider whose tokens are accepted.
	Issuer *string `json:"issuer,omitempty"`
	// Audiences - Audiences a token must be issued for, usually the client IDs of your apps at the identity provider.
	Audiences []string `json:"audiences"`
	// EmployeeAccess - Portal and app requirements for employee access.
	EmployeeAccess *AiGatewaySignInResetLinkOutputEmployeeAccess `json:"employee_access,omitempty"`
	// Connections - Active OIDC connections visible to the caller when retrieving or updating employee access.
	Connections []AiGatewaySignInResetLinkOutputConnections `json:"connections"`
	// InferenceUrl - Base URL for apps that sign in with a company account. Unlike the general inference URL, it names the instance.
	InferenceUrl *string `json:"inference_url,omitempty"`
	// UpdatedAt - Last update time.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// MapAiGatewaySignInResetLinkOutputFromJSON deserializes JSON data into a AiGatewaySignInResetLinkOutput.
func MapAiGatewaySignInResetLinkOutputFromJSON(data []byte) (*AiGatewaySignInResetLinkOutput, error) {
	var v AiGatewaySignInResetLinkOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInResetLinkOutputToJSON serializes a AiGatewaySignInResetLinkOutput to JSON.
func MapAiGatewaySignInResetLinkOutputToJSON(v *AiGatewaySignInResetLinkOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewaySignInResetLinkBody represents the ai gateway sign in reset link body type.
type AiGatewaySignInResetLinkBody struct {
	// ConsumerId - ID of the consumer currently linked to the company account.
	ConsumerId string `json:"consumer_id"`
}

// MapAiGatewaySignInResetLinkBodyFromJSON deserializes JSON data into a AiGatewaySignInResetLinkBody.
func MapAiGatewaySignInResetLinkBodyFromJSON(data []byte) (*AiGatewaySignInResetLinkBody, error) {
	var v AiGatewaySignInResetLinkBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewaySignInResetLinkBodyToJSON serializes a AiGatewaySignInResetLinkBody to JSON.
func MapAiGatewaySignInResetLinkBodyToJSON(v *AiGatewaySignInResetLinkBody) ([]byte, error) {
	return json.Marshal(v)
}
