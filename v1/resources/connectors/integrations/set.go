package integrations

import (
	"encoding/json"
	"time"
)

// ConnectorsIntegrationsSetOutputIntegrations represents the connectors integrations set output integrations type.
type ConnectorsIntegrationsSetOutputIntegrations struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration the connector includes.
	IntegrationId string `json:"integration_id"`
	// Position - Position in the connector, starting at `0` for the first integration.
	Position float64 `json:"position"`
	// Name - Display name of the integration.
	Name *string `json:"name,omitempty"`
}

// ConnectorsIntegrationsSetOutputFlow - Flow that shapes the tools consumers get from the connector.
type ConnectorsIntegrationsSetOutputFlow struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID. `null` until the connector has a flow record.
	Id *string `json:"id,omitempty"`
	// Mode - `basic` gives consumers every tool of every integration. `custom` uses the published flow.
	Mode string `json:"mode"`
	// CurrentVersionId - Published version consumers get. `null` while `mode` is `basic`.
	CurrentVersionId *string `json:"current_version_id,omitempty"`
	// HasUnpublishedChanges - `true` when publishing the saved draft would change what consumers get. Layout-only edits don’t count.
	HasUnpublishedChanges bool `json:"has_unpublished_changes"`
}

// ConnectorsIntegrationsSetOutput represents the connectors integrations set output type.
type ConnectorsIntegrationsSetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - `archived` once you archive the connector.
	Status string `json:"status"`
	// Name - Display name. Falls back to the name of the first integration when the connector has none.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Metadata - Custom data you attach to identify or organize this record.
	Metadata map[string]any `json:"metadata"`
	// IntegrationId - First of `integrations`. Used where a single integration is expected, such as the catalog’s `provider`. `null` only while the connector has no integration.
	IntegrationId *string `json:"integration_id,omitempty"`
	// Integrations - Integrations the connector includes, in order. Consumers connect an account per integration, and every connector that includes the integration uses it.
	Integrations []ConnectorsIntegrationsSetOutputIntegrations `json:"integrations"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they can only use service accounts. `true` for both `everyone` and `granted` personal connection availability.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` leaves only service accounts.
	PersonalConnectionAvailability string `json:"personal_connection_availability"`
	// Flow - Flow that shapes the tools consumers get from the connector.
	Flow ConnectorsIntegrationsSetOutputFlow `json:"flow"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapConnectorsIntegrationsSetOutputFromJSON deserializes JSON data into a ConnectorsIntegrationsSetOutput.
func MapConnectorsIntegrationsSetOutputFromJSON(data []byte) (*ConnectorsIntegrationsSetOutput, error) {
	var v ConnectorsIntegrationsSetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsIntegrationsSetOutputToJSON serializes a ConnectorsIntegrationsSetOutput to JSON.
func MapConnectorsIntegrationsSetOutputToJSON(v *ConnectorsIntegrationsSetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsIntegrationsSetBody represents the connectors integrations set body type.
type ConnectorsIntegrationsSetBody struct {
	// IntegrationIds - Integrations the connector includes, in order, from 1 to 20. The first is the connector’s `integration_id`. More than one fails with a 403 unless connectors with several integrations are enabled for the instance.
	IntegrationIds []string `json:"integration_ids"`
}

// MapConnectorsIntegrationsSetBodyFromJSON deserializes JSON data into a ConnectorsIntegrationsSetBody.
func MapConnectorsIntegrationsSetBodyFromJSON(data []byte) (*ConnectorsIntegrationsSetBody, error) {
	var v ConnectorsIntegrationsSetBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsIntegrationsSetBodyToJSON serializes a ConnectorsIntegrationsSetBody to JSON.
func MapConnectorsIntegrationsSetBodyToJSON(v *ConnectorsIntegrationsSetBody) ([]byte, error) {
	return json.Marshal(v)
}
