package connectors

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// ConnectorsUpdateOutputIntegrations represents the connectors update output integrations type.
type ConnectorsUpdateOutputIntegrations struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// IntegrationId - Integration the connector includes.
	IntegrationId string `json:"integration_id"`
	// Position - Position in the connector, starting at `0` for the first integration.
	Position float64 `json:"position"`
	// Name - Display name of the integration.
	Name *string `json:"name,omitempty"`
}

// ConnectorsUpdateOutputFlow - Flow that shapes the tools consumers get from the connector.
type ConnectorsUpdateOutputFlow struct {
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

// ConnectorsUpdateOutput represents the connectors update output type.
type ConnectorsUpdateOutput struct {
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
	Integrations []ConnectorsUpdateOutputIntegrations `json:"integrations"`
	// AllowPersonalConnections - When `true`, consumers can connect their own accounts. When `false`, they can only use service accounts. `true` for both `everyone` and `granted` personal connection availability.
	AllowPersonalConnections bool `json:"allow_personal_connections"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` leaves only service accounts.
	PersonalConnectionAvailability string `json:"personal_connection_availability"`
	// Flow - Flow that shapes the tools consumers get from the connector.
	Flow ConnectorsUpdateOutputFlow `json:"flow"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt - When this was archived. `null` while active.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// MapConnectorsUpdateOutputFromJSON deserializes JSON data into a ConnectorsUpdateOutput.
func MapConnectorsUpdateOutputFromJSON(data []byte) (*ConnectorsUpdateOutput, error) {
	var v ConnectorsUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsUpdateOutputToJSON serializes a ConnectorsUpdateOutput to JSON.
func MapConnectorsUpdateOutputToJSON(v *ConnectorsUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsUpdateBody represents the connectors update body type.
type ConnectorsUpdateBody struct {
	// Name - Display name, at most 255 characters. Can’t be blank.
	Name *string `json:"name,omitempty"`
	// Description - Free-text description. `null` clears it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Metadata - Custom data to identify or organize the connector. Replaces existing metadata.
	Metadata *map[string]any `json:"metadata,omitempty"`
	// AllowPersonalConnections - `false` is the same as `personal_connection_availability: disabled`. `true` keeps a `granted` availability and otherwise sets `everyone`.
	AllowPersonalConnections *bool `json:"allow_personal_connections,omitempty"`
	// PersonalConnectionAvailability - Who can connect their own accounts. `granted` limits it to the consumer groups with a personal connection grant. `disabled` requires an active default service account available to everyone for every integration.
	PersonalConnectionAvailability *string `json:"personal_connection_availability,omitempty"`
}

// MapConnectorsUpdateBodyFromJSON deserializes JSON data into a ConnectorsUpdateBody.
func MapConnectorsUpdateBodyFromJSON(data []byte) (*ConnectorsUpdateBody, error) {
	var v ConnectorsUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsUpdateBodyToJSON serializes a ConnectorsUpdateBody to JSON.
func MapConnectorsUpdateBodyToJSON(v *ConnectorsUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
