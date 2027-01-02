package code

import (
	"encoding/json"
)

// ConnectorsFlowCodeDescribeOutputError - Why the code failed to load. `null` unless `status` is `failed`.
type ConnectorsFlowCodeDescribeOutputError struct {
	// Code - Machine-readable reason, such as `syntax_error` or `timeout`.
	Code string `json:"code"`
	// Message - Human-readable explanation of the failure.
	Message string `json:"message"`
	// Line - Line in the source, starting at 1. `null` when unknown.
	Line *float64 `json:"line,omitempty"`
	// Column - Column in the source, starting at 1. `null` when unknown.
	Column *float64 `json:"column,omitempty"`
}

// ConnectorsFlowCodeDescribeOutput represents the connectors flow code describe output type.
type ConnectorsFlowCodeDescribeOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// ConnectorId - Connector whose flow the code was checked for.
	ConnectorId string `json:"connector_id"`
	// Status - `ready` when the code loaded and its registrations were read. `failed` when it could not be loaded; `error` says why.
	Status string `json:"status"`
	// Manifest - What the code registers: its tools with their input and output schemas, and its access check, filter or transform. `null` unless `status` is `ready`.
	Manifest *map[string]any `json:"manifest,omitempty"`
	// Error - Why the code failed to load. `null` unless `status` is `failed`.
	Error *ConnectorsFlowCodeDescribeOutputError `json:"error,omitempty"`
}

// MapConnectorsFlowCodeDescribeOutputFromJSON deserializes JSON data into a ConnectorsFlowCodeDescribeOutput.
func MapConnectorsFlowCodeDescribeOutputFromJSON(data []byte) (*ConnectorsFlowCodeDescribeOutput, error) {
	var v ConnectorsFlowCodeDescribeOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCodeDescribeOutputToJSON serializes a ConnectorsFlowCodeDescribeOutput to JSON.
func MapConnectorsFlowCodeDescribeOutputToJSON(v *ConnectorsFlowCodeDescribeOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConnectorsFlowCodeDescribeBody represents the connectors flow code describe body type.
type ConnectorsFlowCodeDescribeBody struct {
	// Source - Source of a Virtual Tools, Access Check, Transform or Filter Tools block.
	Source string `json:"source"`
}

// MapConnectorsFlowCodeDescribeBodyFromJSON deserializes JSON data into a ConnectorsFlowCodeDescribeBody.
func MapConnectorsFlowCodeDescribeBodyFromJSON(data []byte) (*ConnectorsFlowCodeDescribeBody, error) {
	var v ConnectorsFlowCodeDescribeBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConnectorsFlowCodeDescribeBodyToJSON serializes a ConnectorsFlowCodeDescribeBody to JSON.
func MapConnectorsFlowCodeDescribeBodyToJSON(v *ConnectorsFlowCodeDescribeBody) ([]byte, error) {
	return json.Marshal(v)
}
