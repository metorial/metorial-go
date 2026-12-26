package connectionsummary

import (
	"encoding/json"
)

// ConnectorsConnectionSummaryGetOutputIntegrations represents the connectors connection summary get output integrations type.
type ConnectorsConnectionSummaryGetOutputIntegrations struct {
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

// ConnectorsConnectionSummaryGetOutput represents the connectors connection summary get output type.
type ConnectorsConnectionSummaryGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector the counts belong to.
	ConnectorId string `json:"connector_id"`
	// EntitledProfilesCount - Consumer profiles the connector currently gives at least one tool.
	EntitledProfilesCount float64 `json:"entitled_profiles_count"`
	// ConnectionsCount - Active consumer connections to the connector’s integrations.
	ConnectionsCount float64 `json:"connections_count"`
	// AccountsCount - Accounts of those connections that are not archived.
	AccountsCount float64 `json:"accounts_count"`
	// AccountsNeedingReauthCount - Accounts whose credentials stopped working until the consumer reconnects them.
	AccountsNeedingReauthCount float64 `json:"accounts_needing_reauth_count"`
	// ServiceAccountsCount - Active service accounts of the connector’s integrations.
	ServiceAccountsCount float64 `json:"service_accounts_count"`
	// Integrations - Counts per integration of the connector, in connector order. Connections and service accounts belong to integrations, so they include those used through other connectors.
	Integrations []ConnectorsConnectionSummaryGetOutputIntegrations `json:"integrations"`
}

// MapConnectorsConnectionSummaryGetOutputFromJSON deserializes JSON data into a ConnectorsConnectionSummaryGetOutput.
func MapConnectorsConnectionSummaryGetOutputFromJSON(data []byte) (*ConnectorsConnectionSummaryGetOutput, error) {
	var v ConnectorsConnectionSummaryGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsConnectionSummaryGetOutputToJSON serializes a ConnectorsConnectionSummaryGetOutput to JSON.
func MapConnectorsConnectionSummaryGetOutputToJSON(v *ConnectorsConnectionSummaryGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
