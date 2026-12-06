package cache

import (
	"encoding/json"
)

// AiGatewayCachePurgeOutput represents the ai gateway cache purge output type.
type AiGatewayCachePurgeOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// TokenId - The gateway token whose stored responses were removed. Null if every stored response in the instance was removed.
	TokenId *string `json:"token_id,omitempty"`
	// PurgedCount - How many stored responses were removed
	PurgedCount float64 `json:"purged_count"`
}

// MapAiGatewayCachePurgeOutputFromJSON deserializes JSON data into a AiGatewayCachePurgeOutput.
func MapAiGatewayCachePurgeOutputFromJSON(data []byte) (*AiGatewayCachePurgeOutput, error) {
	var v AiGatewayCachePurgeOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCachePurgeOutputToJSON serializes a AiGatewayCachePurgeOutput to JSON.
func MapAiGatewayCachePurgeOutputToJSON(v *AiGatewayCachePurgeOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayCachePurgeBody represents the ai gateway cache purge body type.
type AiGatewayCachePurgeBody struct {
	// TokenId - Only remove responses stored for requests made with this gateway token. With the `instance` cache scope, responses are shared across tokens and attributed to the token that first stored them.
	TokenId *string `json:"token_id,omitempty"`
}

// MapAiGatewayCachePurgeBodyFromJSON deserializes JSON data into a AiGatewayCachePurgeBody.
func MapAiGatewayCachePurgeBodyFromJSON(data []byte) (*AiGatewayCachePurgeBody, error) {
	var v AiGatewayCachePurgeBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayCachePurgeBodyToJSON serializes a AiGatewayCachePurgeBody to JSON.
func MapAiGatewayCachePurgeBodyToJSON(v *AiGatewayCachePurgeBody) ([]byte, error) {
	return json.Marshal(v)
}
