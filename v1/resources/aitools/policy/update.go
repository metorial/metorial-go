package policy

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiToolsPolicyUpdateOutputMaker - Company or project that makes the tool.
type AiToolsPolicyUpdateOutputMaker struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiToolsPolicyUpdateOutputPolicy - Whether the tool is approved in this instance.
type AiToolsPolicyUpdateOutputPolicy struct {
	// Status - `sanctioned` tools are approved for use, `not_sanctioned` tools are not. Tools nobody has decided on yet are `unreviewed`.
	Status string `json:"status"`
	// Note - Why the tool was approved or not, as the admin wrote it.
	Note *string `json:"note,omitempty"`
	// DecidedAt - When the status was last changed. `null` while nobody has decided.
	DecidedAt *time.Time `json:"decided_at,omitempty"`
}

// AiToolsPolicyUpdateOutput represents the ai tools policy update output type.
type AiToolsPolicyUpdateOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Key - Catalog key of the AI tool. Use it in place of an ID in paths and filters.
	Key string `json:"key"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description string `json:"description"`
	// Maker - Company or project that makes the tool.
	Maker AiToolsPolicyUpdateOutputMaker `json:"maker"`
	// Website - Product website.
	Website *string `json:"website,omitempty"`
	// Surfaces - Where the tool runs: `cli`, `ide`, `ide-extension`, `desktop`, `web` or `cloud`.
	Surfaces []string `json:"surfaces"`
	// Policy - Whether the tool is approved in this instance.
	Policy AiToolsPolicyUpdateOutputPolicy `json:"policy"`
	// DeviceCount - Signed-in devices whose latest detection report lists the tool.
	DeviceCount float64 `json:"device_count"`
	// PeopleCount - Consumers with at least one of those devices.
	PeopleCount float64 `json:"people_count"`
	// LastSeenAt - When a device last reported the tool. `null` when no device has.
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	// ActivelyUsed - `true` when a device reports the tool running or agent usage tracking saw it used in the last 30 days, `false` when neither happened. `null` when no device reports it running and its usage is unknown: agent usage tracking is off, AI tool detection is off, you can't read agent usage, or agent usage tracking cannot answer.
	ActivelyUsed *bool `json:"actively_used,omitempty"`
	// LastUsedAt - When agent usage tracking last saw the tool in use in the last 30 days. `null` when it saw no use or its usage is unknown.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// MapAiToolsPolicyUpdateOutputFromJSON deserializes JSON data into a AiToolsPolicyUpdateOutput.
func MapAiToolsPolicyUpdateOutputFromJSON(data []byte) (*AiToolsPolicyUpdateOutput, error) {
	var v AiToolsPolicyUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolsPolicyUpdateOutputToJSON serializes a AiToolsPolicyUpdateOutput to JSON.
func MapAiToolsPolicyUpdateOutputToJSON(v *AiToolsPolicyUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiToolsPolicyUpdateBody represents the ai tools policy update body type.
type AiToolsPolicyUpdateBody struct {
	// Status - `sanctioned` approves the tool, `not_sanctioned` marks it as shadow AI, `unreviewed` withdraws the decision.
	Status *string `json:"status,omitempty"`
	// Note - Why the tool was approved or not, up to 1000 characters. `null` clears it.
	Note *nullable.Nullable[string] `json:"note,omitempty"`
}

// MapAiToolsPolicyUpdateBodyFromJSON deserializes JSON data into a AiToolsPolicyUpdateBody.
func MapAiToolsPolicyUpdateBodyFromJSON(data []byte) (*AiToolsPolicyUpdateBody, error) {
	var v AiToolsPolicyUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolsPolicyUpdateBodyToJSON serializes a AiToolsPolicyUpdateBody to JSON.
func MapAiToolsPolicyUpdateBodyToJSON(v *AiToolsPolicyUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
