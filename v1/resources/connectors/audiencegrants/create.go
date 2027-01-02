package audiencegrants

import (
	"encoding/json"
	"time"
)

// ConnectorsAudienceGrantsCreateOutputAudience - Audience the grant is for.
type ConnectorsAudienceGrantsCreateOutputAudience struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Node ID of the Audience block. Same as `audience_id`.
	Id string `json:"id"`
	// Name - Name of the Audience block: from the version that last published it, or from the draft while it is `draft`. `null` when neither has the block.
	Name *string `json:"name,omitempty"`
	// Status - Whether the grant is live. `published` when the current version has the audience, and only then do members get access through it. `draft` when no version has published it yet. `removed` when an earlier version had it and the current one doesn’t; the grant comes back into effect if a later version publishes it again.
	Status string `json:"status"`
}

// ConnectorsAudienceGrantsCreateOutputConsumerGroup - Consumer group whose members belong to the audience.
type ConnectorsAudienceGrantsCreateOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsAudienceGrantsCreateOutput represents the connectors audience grants create output type.
type ConnectorsAudienceGrantsCreateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector whose flow defines the audience.
	ConnectorId string `json:"connector_id"`
	// AudienceId - Node ID of the Audience block in the connector’s flow. The grant has no effect while the published flow has no Audience block with this ID.
	AudienceId string `json:"audience_id"`
	// Audience - Audience the grant is for.
	Audience ConnectorsAudienceGrantsCreateOutputAudience `json:"audience"`
	// ConsumerGroup - Consumer group whose members belong to the audience.
	ConsumerGroup ConnectorsAudienceGrantsCreateOutputConsumerGroup `json:"consumer_group"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapConnectorsAudienceGrantsCreateOutputFromJSON deserializes JSON data into a ConnectorsAudienceGrantsCreateOutput.
func MapConnectorsAudienceGrantsCreateOutputFromJSON(data []byte) (*ConnectorsAudienceGrantsCreateOutput, error) {
	var v ConnectorsAudienceGrantsCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceGrantsCreateOutputToJSON serializes a ConnectorsAudienceGrantsCreateOutput to JSON.
func MapConnectorsAudienceGrantsCreateOutputToJSON(v *ConnectorsAudienceGrantsCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsAudienceGrantsCreateBody represents the connectors audience grants create body type.
type ConnectorsAudienceGrantsCreateBody struct {
	// AudienceId - Node ID of the Audience block in the connector’s flow.
	AudienceId string `json:"audience_id"`
	// ConsumerGroupId - Consumer group to grant.
	ConsumerGroupId string `json:"consumer_group_id"`
}

// MapConnectorsAudienceGrantsCreateBodyFromJSON deserializes JSON data into a ConnectorsAudienceGrantsCreateBody.
func MapConnectorsAudienceGrantsCreateBodyFromJSON(data []byte) (*ConnectorsAudienceGrantsCreateBody, error) {
	var v ConnectorsAudienceGrantsCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceGrantsCreateBodyToJSON serializes a ConnectorsAudienceGrantsCreateBody to JSON.
func MapConnectorsAudienceGrantsCreateBodyToJSON(v *ConnectorsAudienceGrantsCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
