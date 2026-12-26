package personalconnectiongrants

import (
	"encoding/json"
	"time"
)

// ConnectorsPersonalConnectionGrantsGetOutputConsumerGroup - Consumer group whose members can connect their own accounts.
type ConnectorsPersonalConnectionGrantsGetOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsPersonalConnectionGrantsGetOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type ConnectorsPersonalConnectionGrantsGetOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// ConnectorsPersonalConnectionGrantsGetOutput represents the connectors personal connection grants get output type.
type ConnectorsPersonalConnectionGrantsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector the grant applies to.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroup - Consumer group whose members can connect their own accounts.
	ConsumerGroup ConnectorsPersonalConnectionGrantsGetOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *ConnectorsPersonalConnectionGrantsGetOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapConnectorsPersonalConnectionGrantsGetOutputFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsGetOutput.
func MapConnectorsPersonalConnectionGrantsGetOutputFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsGetOutput, error) {
	var v ConnectorsPersonalConnectionGrantsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsGetOutputToJSON serializes a ConnectorsPersonalConnectionGrantsGetOutput to JSON.
func MapConnectorsPersonalConnectionGrantsGetOutputToJSON(v *ConnectorsPersonalConnectionGrantsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
