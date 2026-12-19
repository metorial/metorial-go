package connectionsummary

import (
	"encoding/json"
)

// IntegrationsConnectorConnectionSummaryGetOutput represents the integrations connector connection summary get output type.
type IntegrationsConnectorConnectionSummaryGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration the counts belong to.
	IntegrationId string `json:"integration_id"`
	// ConnectionsCount - Active consumer connections to the integration.
	ConnectionsCount float64 `json:"connections_count"`
	// AccountsCount - Accounts of those connections that are not archived.
	AccountsCount float64 `json:"accounts_count"`
	// AccountsNeedingReauthCount - Accounts whose credentials stopped working until the consumer reconnects them.
	AccountsNeedingReauthCount float64 `json:"accounts_needing_reauth_count"`
	// ServiceAccountsCount - Active service accounts of the integration.
	ServiceAccountsCount float64 `json:"service_accounts_count"`
}

// MapIntegrationsConnectorConnectionSummaryGetOutputFromJSON deserializes JSON data into a IntegrationsConnectorConnectionSummaryGetOutput.
func MapIntegrationsConnectorConnectionSummaryGetOutputFromJSON(data []byte) (*IntegrationsConnectorConnectionSummaryGetOutput, error) {
	var v IntegrationsConnectorConnectionSummaryGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapIntegrationsConnectorConnectionSummaryGetOutputToJSON serializes a IntegrationsConnectorConnectionSummaryGetOutput to JSON.
func MapIntegrationsConnectorConnectionSummaryGetOutputToJSON(v *IntegrationsConnectorConnectionSummaryGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
