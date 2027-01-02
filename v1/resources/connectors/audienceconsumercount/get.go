package audienceconsumercount

import (
	"encoding/json"
)

// ConnectorsAudienceConsumerCountGetOutput represents the connectors audience consumer count get output type.
type ConnectorsAudienceConsumerCountGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector whose flow defines the audiences.
	ConnectorId string `json:"connector_id"`
	// AudienceIds - Audience IDs the counts cover.
	AudienceIds []string `json:"audience_ids"`
	// ConsumerCount - Active consumers in a group granted every one of the audiences, whether or not they can see the connector yet.
	ConsumerCount float64 `json:"consumer_count"`
	// ConsumerGroupCount - Active consumer groups granted at least one of the audiences.
	ConsumerGroupCount float64 `json:"consumer_group_count"`
}

// MapConnectorsAudienceConsumerCountGetOutputFromJSON deserializes JSON data into a ConnectorsAudienceConsumerCountGetOutput.
func MapConnectorsAudienceConsumerCountGetOutputFromJSON(data []byte) (*ConnectorsAudienceConsumerCountGetOutput, error) {
	var v ConnectorsAudienceConsumerCountGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceConsumerCountGetOutputToJSON serializes a ConnectorsAudienceConsumerCountGetOutput to JSON.
func MapConnectorsAudienceConsumerCountGetOutputToJSON(v *ConnectorsAudienceConsumerCountGetOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsAudienceConsumerCountGetQuery represents the connectors audience consumer count get query type.
type ConnectorsAudienceConsumerCountGetQuery struct {
	// AudienceId - Audiences to count, at most 100. With several, only consumers in all of them are counted.
	AudienceId any `json:"audience_id"`
}

// MapConnectorsAudienceConsumerCountGetQueryFromJSON deserializes JSON data into a ConnectorsAudienceConsumerCountGetQuery.
func MapConnectorsAudienceConsumerCountGetQueryFromJSON(data []byte) (*ConnectorsAudienceConsumerCountGetQuery, error) {
	var v ConnectorsAudienceConsumerCountGetQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsAudienceConsumerCountGetQueryToJSON serializes a ConnectorsAudienceConsumerCountGetQuery to JSON.
func MapConnectorsAudienceConsumerCountGetQueryToJSON(v *ConnectorsAudienceConsumerCountGetQuery) ([]byte, error) {
	return json.Marshal(v)
}
