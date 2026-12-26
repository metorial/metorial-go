package audiencegrants

import (
	"encoding/json"
	"time"
)

// ConnectorsAudienceGrantsGetOutputAudience - Audience the grant is for.
type ConnectorsAudienceGrantsGetOutputAudience struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Node ID of the Audience block. Same as `audience_id`.
	Id string `json:"id"`
	// Name - Name of the Audience block: from the version that last published it, or from the draft while it is `draft`. `null` when neither has the block.
	Name *string `json:"name,omitempty"`
	// Status - Whether the grant is live. `published` when the current version has the audience, and only then do members get access through it. `draft` when no version has published it yet. `removed` when an earlier version had it and the current one doesn’t; the grant comes back into effect if a later version publishes it again.
	Status string `json:"status"`
}

// ConnectorsAudienceGrantsGetOutputConsumerGroup - Consumer group whose members belong to the audience.
type ConnectorsAudienceGrantsGetOutputConsumerGroup struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// ConnectorsAudienceGrantsGetOutput represents the connectors audience grants get output type.
type ConnectorsAudienceGrantsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ConnectorId - Connector whose flow defines the audience.
	ConnectorId string `json:"connector_id"`
	// AudienceId - Node ID of the Audience block in the connector’s flow. The grant has no effect while the published flow has no Audience block with this ID.
	AudienceId string `json:"audience_id"`
	// Audience - Audience the grant is for.
	Audience ConnectorsAudienceGrantsGetOutputAudience `json:"audience"`
	// ConsumerGroup - Consumer group whose members belong to the audience.
	ConsumerGroup ConnectorsAudienceGrantsGetOutputConsumerGroup `json:"consumer_group"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapConnectorsAudienceGrantsGetOutputFromJSON deserializes JSON data into a ConnectorsAudienceGrantsGetOutput.
func MapConnectorsAudienceGrantsGetOutputFromJSON(data []byte) (*ConnectorsAudienceGrantsGetOutput, error) {
	var v ConnectorsAudienceGrantsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceGrantsGetOutputToJSON serializes a ConnectorsAudienceGrantsGetOutput to JSON.
func MapConnectorsAudienceGrantsGetOutputToJSON(v *ConnectorsAudienceGrantsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
