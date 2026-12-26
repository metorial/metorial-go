package serviceaccountcoverage

import (
	"encoding/json"
)

// ConnectorsServiceAccountCoverageListOutputItemsMissingIntegrationProviders represents the connectors service account coverage list output items missing integration providers type.
type ConnectorsServiceAccountCoverageListOutputItemsMissingIntegrationProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// IntegrationId - Integration the provider belongs to.
	IntegrationId *string `json:"integration_id,omitempty"`
}

// ConnectorsServiceAccountCoverageListOutputItems represents the connectors service account coverage list output items type.
type ConnectorsServiceAccountCoverageListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector the coverage is computed for.
	ConnectorId string `json:"connector_id"`
	// IntegrationId - Integration the service account belongs to.
	IntegrationId *string `json:"integration_id,omitempty"`
	// ServiceAccountId - Service account the coverage is computed for.
	ServiceAccountId string `json:"service_account_id"`
	// ServiceAccountName - Copied from the service account, so you can show it without fetching it.
	ServiceAccountName string `json:"service_account_name"`
	// Status - `missing` when consumers who can use the service account are entitled to providers its integration instance has no credentials for.
	Status string `json:"status"`
	// IntegrationProviderIds - Integration providers the published flow gives the consumer groups that can use the service account.
	IntegrationProviderIds []string `json:"integration_provider_ids"`
	// MissingIntegrationProviders - Integration providers from `integration_provider_ids` the service account has no credentials for. Add one with the service account’s add provider endpoint.
	MissingIntegrationProviders []ConnectorsServiceAccountCoverageListOutputItemsMissingIntegrationProviders `json:"missing_integration_providers"`
}

// ConnectorsServiceAccountCoverageListOutputPagination represents the connectors service account coverage list output pagination type.
type ConnectorsServiceAccountCoverageListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConnectorsServiceAccountCoverageListOutput represents the connectors service account coverage list output type.
type ConnectorsServiceAccountCoverageListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                               `json:"object"`
	Items      []ConnectorsServiceAccountCoverageListOutputItems    `json:"items"`
	Pagination ConnectorsServiceAccountCoverageListOutputPagination `json:"pagination"`
}

// MapConnectorsServiceAccountCoverageListOutputFromJSON deserializes JSON data into a ConnectorsServiceAccountCoverageListOutput.
func MapConnectorsServiceAccountCoverageListOutputFromJSON(data []byte) (*ConnectorsServiceAccountCoverageListOutput, error) {
	var v ConnectorsServiceAccountCoverageListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsServiceAccountCoverageListOutputToJSON serializes a ConnectorsServiceAccountCoverageListOutput to JSON.
func MapConnectorsServiceAccountCoverageListOutputToJSON(v *ConnectorsServiceAccountCoverageListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsServiceAccountCoverageListQuery represents the connectors service account coverage list query type.
type ConnectorsServiceAccountCoverageListQuery struct {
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

// MapConnectorsServiceAccountCoverageListQueryFromJSON deserializes JSON data into a ConnectorsServiceAccountCoverageListQuery.
func MapConnectorsServiceAccountCoverageListQueryFromJSON(data []byte) (*ConnectorsServiceAccountCoverageListQuery, error) {
	var v ConnectorsServiceAccountCoverageListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsServiceAccountCoverageListQueryToJSON serializes a ConnectorsServiceAccountCoverageListQuery to JSON.
func MapConnectorsServiceAccountCoverageListQueryToJSON(v *ConnectorsServiceAccountCoverageListQuery) ([]byte, error) {
	return json.Marshal(v)
}
