package credentialcoverage

import (
	"encoding/json"
)

// ConnectorsCredentialCoverageListOutputItemsConsumerGroup - Consumer group the coverage is computed for, together with the default groups of its portal.
type ConnectorsCredentialCoverageListOutputItemsConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsCredentialCoverageListOutputItemsIntegrationProviders represents the connectors credential coverage list output items integration providers type.
type ConnectorsCredentialCoverageListOutputItemsIntegrationProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationProviderId - Integration provider the published flow asks members to connect.
	IntegrationProviderId string `json:"integration_provider_id"`
	// IntegrationId - Integration of the connector the provider belongs to. `null` when the provider no longer belongs to one of its integrations.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Status - `uncovered` when members have no way to connect the provider.
	Status string `json:"status"`
}

// ConnectorsCredentialCoverageListOutputItems represents the connectors credential coverage list output items type.
type ConnectorsCredentialCoverageListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector the coverage is computed for.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroup - Consumer group the coverage is computed for, together with the default groups of its portal.
	ConsumerGroup ConnectorsCredentialCoverageListOutputItemsConsumerGroup `json:"consumer_group"`
	// Status - `uncovered` when members would be asked to connect a provider with no service account and no personal connection available. `no_access` when members can’t see the connector.
	Status string `json:"status"`
	// IntegrationProviderIds - Integration providers the published flow asks members of the group to connect, given their audience grants.
	IntegrationProviderIds []string `json:"integration_provider_ids"`
	// UncoveredIntegrationProviderIds - Integration providers from `integration_provider_ids` that members have no way to connect.
	UncoveredIntegrationProviderIds []string `json:"uncovered_integration_provider_ids"`
	// IntegrationProviders - Every provider from `integration_provider_ids` with the integration it belongs to, so you can tell which of the connector’s integrations needs a service account.
	IntegrationProviders []ConnectorsCredentialCoverageListOutputItemsIntegrationProviders `json:"integration_providers"`
}

// ConnectorsCredentialCoverageListOutputPagination represents the connectors credential coverage list output pagination type.
type ConnectorsCredentialCoverageListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsCredentialCoverageListOutput represents the connectors credential coverage list output type.
type ConnectorsCredentialCoverageListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                           `json:"object"`
	Items      []ConnectorsCredentialCoverageListOutputItems    `json:"items"`
	Pagination ConnectorsCredentialCoverageListOutputPagination `json:"pagination"`
}

// MapConnectorsCredentialCoverageListOutputFromJSON deserializes JSON data into a ConnectorsCredentialCoverageListOutput.
func MapConnectorsCredentialCoverageListOutputFromJSON(data []byte) (*ConnectorsCredentialCoverageListOutput, error) {
	var v ConnectorsCredentialCoverageListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsCredentialCoverageListOutputToJSON serializes a ConnectorsCredentialCoverageListOutput to JSON.
func MapConnectorsCredentialCoverageListOutputToJSON(v *ConnectorsCredentialCoverageListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsCredentialCoverageListQuery represents the connectors credential coverage list query type.
type ConnectorsCredentialCoverageListQuery struct {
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
}

// MapConnectorsCredentialCoverageListQueryFromJSON deserializes JSON data into a ConnectorsCredentialCoverageListQuery.
func MapConnectorsCredentialCoverageListQueryFromJSON(data []byte) (*ConnectorsCredentialCoverageListQuery, error) {
	var v ConnectorsCredentialCoverageListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsCredentialCoverageListQueryToJSON serializes a ConnectorsCredentialCoverageListQuery to JSON.
func MapConnectorsCredentialCoverageListQueryToJSON(v *ConnectorsCredentialCoverageListQuery) ([]byte, error) {
	return json.Marshal(v)
}
