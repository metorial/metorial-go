package connectors

import (
	"encoding/json"
	"time"
)

// ConnectorsGetOutputIntegrations represents the connectors get output integrations type.
type ConnectorsGetOutputIntegrations struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration the connector includes.
	IntegrationId string `json:"integration_id"`
	// Position - Position in the connector, starting at `0` for the first integration.
	Position float64 `json:"position"`
	// Name - Display name of the integration.
	Name *string `json:"name,omitempty"`
}

// ConnectorsGetOutputFlow - Flow that shapes the tools consumers get from the connector.
type ConnectorsGetOutputFlow struct {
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

// ConnectorsGetOutput represents the connectors get output type.
type ConnectorsGetOutput struct {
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
	Integrations []ConnectorsGetOutputIntegrations `json:"integrations"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they can only use service accounts. `true` for both `everyone` and `granted` personal connection availability.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` leaves only service accounts.
	PersonalConnectionAvailability string `json:"personal_connection_availability"`
	// Flow - Flow that shapes the tools consumers get from the connector.
	Flow ConnectorsGetOutputFlow `json:"flow"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapConnectorsGetOutputFromJSON deserializes JSON data into a ConnectorsGetOutput.
func MapConnectorsGetOutputFromJSON(data []byte) (*ConnectorsGetOutput, error) {
	var v ConnectorsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsGetOutputToJSON serializes a ConnectorsGetOutput to JSON.
func MapConnectorsGetOutputToJSON(v *ConnectorsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
