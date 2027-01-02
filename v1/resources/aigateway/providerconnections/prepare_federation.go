package providerconnections

import (
	"encoding/json"
)

// AiGatewayProviderConnectionsPrepareFederationOutputAudiences - Audience each cloud expects in the token.
type AiGatewayProviderConnectionsPrepareFederationOutputAudiences struct {
	// Aws - Audience to allow in an AWS IAM identity provider.
	Aws string `json:"aws"`
	// Azure - Audience to set on a Microsoft Entra federated credential.
	Azure string `json:"azure"`
	// Gcp - Audience for a Google Cloud workload identity pool provider. `null` unless `workload_identity_provider` was sent.
	Gcp *string `json:"gcp,omitempty"`
}

// AiGatewayProviderConnectionsPrepareFederationOutput represents the ai gateway provider connections prepare federation output type.
type AiGatewayProviderConnectionsPrepareFederationOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// ConnectionId - ID reserved for the connection. Send it as `connection_id` when you create the connection, so its tokens carry `subject`. `null` for setup that is not tied to one connection.
	ConnectionId *string `json:"connection_id,omitempty"`
	// Issuer - OpenID Connect issuer URL of the gateway. Register it as an identity provider in your cloud.
	Issuer string `json:"issuer"`
	// Subject - The `sub` claim of the tokens the connection signs in with. Restrict the trust to it.
	Subject string `json:"subject"`
	// Audiences - Audience each cloud expects in the token.
	Audiences AiGatewayProviderConnectionsPrepareFederationOutputAudiences `json:"audiences"`
}

// MapAiGatewayProviderConnectionsPrepareFederationOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsPrepareFederationOutput.
func MapAiGatewayProviderConnectionsPrepareFederationOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsPrepareFederationOutput, error) {
	var v AiGatewayProviderConnectionsPrepareFederationOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsPrepareFederationOutputToJSON serializes a AiGatewayProviderConnectionsPrepareFederationOutput to JSON.
func MapAiGatewayProviderConnectionsPrepareFederationOutputToJSON(v *AiGatewayProviderConnectionsPrepareFederationOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayProviderConnectionsPrepareFederationBody represents the ai gateway provider connections prepare federation body type.
type AiGatewayProviderConnectionsPrepareFederationBody struct {
	// WorkloadIdentityProvider - Full name of a Google Cloud workload identity pool provider, to get its audience.
	WorkloadIdentityProvider *string `json:"workload_identity_provider,omitempty"`
}

// MapAiGatewayProviderConnectionsPrepareFederationBodyFromJSON deserializes JSON data into a AiGatewayProviderConnectionsPrepareFederationBody.
func MapAiGatewayProviderConnectionsPrepareFederationBodyFromJSON(data []byte) (*AiGatewayProviderConnectionsPrepareFederationBody, error) {
	var v AiGatewayProviderConnectionsPrepareFederationBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsPrepareFederationBodyToJSON serializes a AiGatewayProviderConnectionsPrepareFederationBody to JSON.
func MapAiGatewayProviderConnectionsPrepareFederationBodyToJSON(v *AiGatewayProviderConnectionsPrepareFederationBody) ([]byte, error) {
	return json.Marshal(v)
}
