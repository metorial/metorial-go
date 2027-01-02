package personalconnectiongrants

import (
	"encoding/json"
	"time"
)

// ConnectorsPersonalConnectionGrantsCreateOutputConsumerGroup - Consumer group whose members can connect their own accounts.
type ConnectorsPersonalConnectionGrantsCreateOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsPersonalConnectionGrantsCreateOutputConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
type ConnectorsPersonalConnectionGrantsCreateOutputConsumerProfile struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
	// Email - Email address of the consumer.
	Email string `json:"email"`
}

// ConnectorsPersonalConnectionGrantsCreateOutput represents the connectors personal connection grants create output type.
type ConnectorsPersonalConnectionGrantsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector the grant applies to.
	ConnectorId string `json:"connector_id"`
	// ConsumerGroup - Consumer group whose members can connect their own accounts.
	ConsumerGroup ConnectorsPersonalConnectionGrantsCreateOutputConsumerGroup `json:"consumer_group"`
	// ConsumerProfile - Consumer the grant targets, when the group is that consumer’s personal group. `null` for shared groups.
	ConsumerProfile *ConnectorsPersonalConnectionGrantsCreateOutputConsumerProfile `json:"consumer_profile,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapConnectorsPersonalConnectionGrantsCreateOutputFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsCreateOutput.
func MapConnectorsPersonalConnectionGrantsCreateOutputFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsCreateOutput, error) {
	var v ConnectorsPersonalConnectionGrantsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsCreateOutputToJSON serializes a ConnectorsPersonalConnectionGrantsCreateOutput to JSON.
func MapConnectorsPersonalConnectionGrantsCreateOutputToJSON(v *ConnectorsPersonalConnectionGrantsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsPersonalConnectionGrantsCreateBody represents the connectors personal connection grants create body type.
type ConnectorsPersonalConnectionGrantsCreateBody struct {
	// ConsumerGroupId - Consumer group to grant. Pass this or `consumer_profile_id`.
	ConsumerGroupId *string `json:"consumer_group_id,omitempty"`
	// ConsumerProfileId - Consumer to grant. Pass this or `consumer_group_id`.
	ConsumerProfileId *string `json:"consumer_profile_id,omitempty"`
}

// MapConnectorsPersonalConnectionGrantsCreateBodyFromJSON deserializes JSON data into a ConnectorsPersonalConnectionGrantsCreateBody.
func MapConnectorsPersonalConnectionGrantsCreateBodyFromJSON(data []byte) (*ConnectorsPersonalConnectionGrantsCreateBody, error) {
	var v ConnectorsPersonalConnectionGrantsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsPersonalConnectionGrantsCreateBodyToJSON serializes a ConnectorsPersonalConnectionGrantsCreateBody to JSON.
func MapConnectorsPersonalConnectionGrantsCreateBodyToJSON(v *ConnectorsPersonalConnectionGrantsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
