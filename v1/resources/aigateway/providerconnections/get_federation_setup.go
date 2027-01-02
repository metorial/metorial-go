package providerconnections

import (
	"encoding/json"
)

// AiGatewayProviderConnectionsGetFederationSetupOutputAudiences - Audience each cloud expects in the token.
type AiGatewayProviderConnectionsGetFederationSetupOutputAudiences struct {
	// Aws - Audience to allow in an AWS IAM identity provider.
	Aws string `json:"aws"`
	// Azure - Audience to set on a Microsoft Entra federated credential.
	Azure string `json:"azure"`
	// Gcp - Audience for a Google Cloud workload identity pool provider. `null` unless `workload_identity_provider` was sent.
	Gcp *string `json:"gcp,omitempty"`
}

// AiGatewayProviderConnectionsGetFederationSetupOutput represents the ai gateway provider connections get federation setup output type.
type AiGatewayProviderConnectionsGetFederationSetupOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// ConnectionId - ID reserved for the connection. Send it as `connection_id` when you create the connection, so its tokens carry `subject`. `null` for setup that is not tied to one connection.
	ConnectionId *string `json:"connection_id,omitempty"`
	// Issuer - OpenID Connect issuer URL of the gateway. Register it as an identity provider in your cloud.
	Issuer string `json:"issuer"`
	// Subject - The `sub` claim of the tokens the connection signs in with. Restrict the trust to it.
	Subject string `json:"subject"`
	// Audiences - Audience each cloud expects in the token.
	Audiences AiGatewayProviderConnectionsGetFederationSetupOutputAudiences `json:"audiences"`
}

// MapAiGatewayProviderConnectionsGetFederationSetupOutputFromJSON deserializes JSON data into a AiGatewayProviderConnectionsGetFederationSetupOutput.
func MapAiGatewayProviderConnectionsGetFederationSetupOutputFromJSON(data []byte) (*AiGatewayProviderConnectionsGetFederationSetupOutput, error) {
	var v AiGatewayProviderConnectionsGetFederationSetupOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsGetFederationSetupOutputToJSON serializes a AiGatewayProviderConnectionsGetFederationSetupOutput to JSON.
func MapAiGatewayProviderConnectionsGetFederationSetupOutputToJSON(v *AiGatewayProviderConnectionsGetFederationSetupOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayProviderConnectionsGetFederationSetupQuery represents the ai gateway provider connections get federation setup query type.
type AiGatewayProviderConnectionsGetFederationSetupQuery struct {
	// WorkloadIdentityProvider - Full name of a Google Cloud workload identity pool provider, to get its audience.
	WorkloadIdentityProvider *string `json:"workload_identity_provider,omitempty"`
}

// MapAiGatewayProviderConnectionsGetFederationSetupQueryFromJSON deserializes JSON data into a AiGatewayProviderConnectionsGetFederationSetupQuery.
func MapAiGatewayProviderConnectionsGetFederationSetupQueryFromJSON(data []byte) (*AiGatewayProviderConnectionsGetFederationSetupQuery, error) {
	var v AiGatewayProviderConnectionsGetFederationSetupQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayProviderConnectionsGetFederationSetupQueryToJSON serializes a AiGatewayProviderConnectionsGetFederationSetupQuery to JSON.
func MapAiGatewayProviderConnectionsGetFederationSetupQueryToJSON(v *AiGatewayProviderConnectionsGetFederationSetupQuery) ([]byte, error) {
	return json.Marshal(v)
}
