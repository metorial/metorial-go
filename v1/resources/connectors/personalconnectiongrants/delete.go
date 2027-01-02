package personalconnectiongrants

import (
	"encoding/json"
	"time"
)

// ConnectorsPersonalConnectionGrantsDeleteOutputConsumerGroup - Consumer group whose members can connect their own accounts.
type ConnectorsPersonalConnectionGrantsDeleteOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsPersonalConnectionGrantsDeleteOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type ConnectorsPersonalConnectionGrantsDeleteOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// ConnectorsPersonalConnectionGrantsDeleteOutput represents the connectors personal connection grants delete output type.
type ConnectorsPersonalConnectionGrantsDeleteOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector the grant applies to.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroup - Consumer group whose members can connect their own accounts.
	ConsumerGroup ConnectorsPersonalConnectionGrantsDeleteOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *ConnectorsPersonalConnectionGrantsDeleteOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapConnectorsPersonalConnectionGrantsDeleteOutputFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsDeleteOutput.
func MapConnectorsPersonalConnectionGrantsDeleteOutputFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsDeleteOutput, error) {
	var v ConnectorsPersonalConnectionGrantsDeleteOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsDeleteOutputToJSON serializes a ConnectorsPersonalConnectionGrantsDeleteOutput to JSON.
func MapConnectorsPersonalConnectionGrantsDeleteOutputToJSON(v *ConnectorsPersonalConnectionGrantsDeleteOutput) ([]byte, error) {
	return json.Marshal(v)
}
