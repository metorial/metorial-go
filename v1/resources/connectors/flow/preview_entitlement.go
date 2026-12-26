package flow

import (
	"encoding/json"
)

// ConnectorsFlowPreviewEntitlementOutputConsumerProfile - Consumer the preview is for. `null` when previewing a set of groups.
type ConnectorsFlowPreviewEntitlementOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// ConnectorsFlowPreviewEntitlementOutputConsumerGroups represents the connectors flow preview entitlement output consumer groups type.
type ConnectorsFlowPreviewEntitlementOutputConsumerGroups struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Via - Why the group applies. `personal` is the consumer’s own group, `default` covers the whole portal, `picked` was named in the request.
	Via string `json:"via"`
}

// ConnectorsFlowPreviewEntitlementOutputAudiences represents the connectors flow preview entitlement output audiences type.
type ConnectorsFlowPreviewEntitlementOutputAudiences struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Node ID of the Audience block.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsFlowPreviewEntitlementOutputProvidersServiceAccounts represents the connectors flow preview entitlement output providers service accounts type.
type ConnectorsFlowPreviewEntitlementOutputProvidersServiceAccounts struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// IsDefault - `true` when this is the consumer’s only default service account for the provider, so it’s preselected.
	IsDefault bool `json:"is_default"`
}

// ConnectorsFlowPreviewEntitlementOutputProviders represents the connectors flow preview entitlement output providers type.
type ConnectorsFlowPreviewEntitlementOutputProviders struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationProviderId - Integration provider the consumer would be asked to connect.
	IntegrationProviderId string `json:"integration_provider_id"`
	// IntegrationId - Integration of the connector the provider belongs to. `null` when the provider no longer belongs to one of its integrations.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Status - `uncovered` when no service account and no personal connection is available, so the consumer couldn’t connect it.
	Status string `json:"status"`
	// PersonalConnectionAllowed - `true` when the consumer may connect their own account.
	PersonalConnectionAllowed bool `json:"personal_connection_allowed"`
	// ServiceAccounts - Service accounts the consumer may use for the provider.
	ServiceAccounts []ConnectorsFlowPreviewEntitlementOutputProvidersServiceAccounts `json:"service_accounts"`
}

// ConnectorsFlowPreviewEntitlementOutput represents the connectors flow preview entitlement output type.
type ConnectorsFlowPreviewEntitlementOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector whose draft flow was previewed.
	ConnectorId string `json:"connector_id"`
	// DraftRevision - Draft revision the preview ran against. Save the draft first to preview unsaved changes.
	DraftRevision float64 `json:"draft_revision"`
	// DraftHasErrors - `true` when the draft has errors that would block publishing. The preview still covers what compiles.
	DraftHasErrors bool `json:"draft_has_errors"`
	// ConsumerProfile - Consumer the preview is for. `null` when previewing a set of groups.
	ConsumerProfile *ConnectorsFlowPreviewEntitlementOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// ConsumerGroups - Consumer groups the preview treats the consumer as a member of.
	ConsumerGroups []ConnectorsFlowPreviewEntitlementOutputConsumerGroups `json:"consumer_groups"`
	// Status - `no_access` when none of the groups can see the connector, so nothing would be offered.
	Status string `json:"status"`
	// Audiences - Audiences in the draft the consumer belongs to through audience grants.
	Audiences []ConnectorsFlowPreviewEntitlementOutputAudiences `json:"audiences"`
	// EntrypointIds - Draft entrypoints whose audiences the consumer satisfies.
	EntrypointIds []string `json:"entrypoint_ids"`
	// Providers - Providers the consumer would be asked to connect, with their options.
	Providers []ConnectorsFlowPreviewEntitlementOutputProviders `json:"providers"`
}

// MapConnectorsFlowPreviewEntitlementOutputFromJSON deserializes JSON data into a ConnectorsFlowPreviewEntitlementOutput.
func MapConnectorsFlowPreviewEntitlementOutputFromJSON(data []byte) (*ConnectorsFlowPreviewEntitlementOutput, error) {
	var v ConnectorsFlowPreviewEntitlementOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowPreviewEntitlementOutputToJSON serializes a ConnectorsFlowPreviewEntitlementOutput to JSON.
func MapConnectorsFlowPreviewEntitlementOutputToJSON(v *ConnectorsFlowPreviewEntitlementOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowPreviewEntitlementBody represents the connectors flow preview entitlement body type.
type ConnectorsFlowPreviewEntitlementBody struct {
	// ConsumerProfileId - Consumer to preview, with their current group memberships. Omit when you pass `consumer_group_ids`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
	// ConsumerGroupIds - Consumer groups of one portal to preview a member of. The portal’s default groups are added. Omit when you pass `consumer_profile_id`.
	ConsumerGroupIds *[]string `json:"consumer_group_ids,omitempty"`
}

// MapConnectorsFlowPreviewEntitlementBodyFromJSON deserializes JSON data into a ConnectorsFlowPreviewEntitlementBody.
func MapConnectorsFlowPreviewEntitlementBodyFromJSON(data []byte) (*ConnectorsFlowPreviewEntitlementBody, error) {
	var v ConnectorsFlowPreviewEntitlementBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowPreviewEntitlementBodyToJSON serializes a ConnectorsFlowPreviewEntitlementBody to JSON.
func MapConnectorsFlowPreviewEntitlementBodyToJSON(v *ConnectorsFlowPreviewEntitlementBody) ([]byte, error) {
	return json.Marshal(v)
}
