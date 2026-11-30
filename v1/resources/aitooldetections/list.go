package aitooldetections

import (
	"encoding/json"
	"time"
)

// AiToolDetectionsListOutputItems represents the ai tool detections list output items type.
type AiToolDetectionsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// ToolKey - Catalog key of the AI tool.
	ToolKey string `json:"tool_key"`
	// ToolName - Name of the AI tool in the detection catalog.
	ToolName string `json:"tool_name"`
	// State - `running` when a process of the tool was found running, otherwise `installed`.
	State string `json:"state"`
	// Confidence - How sure the device is that the tool is present: `high` when two or more kinds of signal matched, `low` when only a process or only an executable on the `PATH` matched, otherwise `medium`.
	Confidence string `json:"confidence"`
	// SignalKinds - Kinds of signal that matched: `config_dir`, `app`, `path` (an executable on the `PATH`), `ide_extension` or `process`.
	SignalKinds []string `json:"signal_kinds"`
	// Version - Version of the tool as installed. `null` when the device could not read it.
	Version *string `json:"version,omitempty"`
	// Stale - `true` when the device has sent no detection report for 30 days. Stale detections are not counted on AI tools.
	Stale bool `json:"stale"`
	// FirstSeenAt - When a report from this device first listed the tool.
	FirstSeenAt time.Time `json:"first_seen_at"`
	// LastSeenAt - When the latest report that listed the tool was generated on the device.
	LastSeenAt time.Time `json:"last_seen_at"`
	// PolicyStatus - Approval status of the tool in this instance. `sanctioned` tools are approved for use, `not_sanctioned` tools are not. Tools nobody has decided on yet are `unreviewed`.
	PolicyStatus string `json:"policy_status"`
	// ConsumerDeviceId - Device the tool was found on.
	ConsumerDeviceId string `json:"consumer_device_id"`
	// ConsumerDeviceName - Name of the device, as its operating system reports it.
	ConsumerDeviceName string `json:"consumer_device_name"`
	// ConsumerDeviceOs - Operating system of the device.
	ConsumerDeviceOs string `json:"consumer_device_os"`
	// ConsumerProfileId - Consumer profile that enrolled the device.
	ConsumerProfileId string `json:"consumer_profile_id"`
	// ConsumerId - Consumer the device belongs to.
	ConsumerId string `json:"consumer_id"`
	// ConsumerName - Name of the consumer the device belongs to.
	ConsumerName string `json:"consumer_name"`
	// ConsumerEmail - Email address of the consumer the device belongs to.
	ConsumerEmail string `json:"consumer_email"`
	// GoneAt - When a report first left the tool out. `null` while the device still reports it.
	GoneAt *time.Time `json:"gone_at,omitempty"`
	// ActivelyUsed - `true` when the device reports the tool running or agent usage tracking saw this consumer use it in the last 30 days, `false` when neither happened. `null` when the device doesn't report it running and the consumer's usage is unknown: agent usage tracking is off, the organization hides individuals in agent usage, you can't read agent usage, or agent usage tracking cannot answer.
	ActivelyUsed *bool `json:"actively_used,omitempty"`
	// LastUsedAt - When agent usage tracking last saw this consumer use the tool, on any device, in the last 30 days. `null` when it saw no use or the usage is unknown.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// AiToolDetectionsListOutputPagination represents the ai tool detections list output pagination type.
type AiToolDetectionsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiToolDetectionsListOutput represents the ai tool detections list output type.
type AiToolDetectionsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                               `json:"object"`
	Items      []AiToolDetectionsListOutputItems    `json:"items"`
	Pagination AiToolDetectionsListOutputPagination `json:"pagination"`
}

// MapAiToolDetectionsListOutputFromJSON deserializes JSON data into a AiToolDetectionsListOutput.
func MapAiToolDetectionsListOutputFromJSON(data []byte) (*AiToolDetectionsListOutput, error) {
	var v AiToolDetectionsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolDetectionsListOutputToJSON serializes a AiToolDetectionsListOutput to JSON.
func MapAiToolDetectionsListOutputToJSON(v *AiToolDetectionsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiToolDetectionsListQuery represents the ai tool detections list query type.
type AiToolDetectionsListQuery struct {
	// Limit - Page size, from 1 to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
	// After - Return the page after this point. Pass `pagination.after` if the previous response has it, otherwise the `id` of its last item.
	After *string `json:"after,omitempty"`
	// Before - Return the page before this point. Pass `pagination.before` if the previous response has it, otherwise the `id` of its first item.
	Before *string `json:"before,omitempty"`
	// Cursor - A `cur_` cursor from `pagination.after` or `pagination.before`. Alternative to `after` and `before`.
	Cursor *string `json:"cursor,omitempty"`
	// Order - Sort direction.
	Order *string `json:"order,omitempty"`
	// ConsumerId - Only return detections on devices of these consumers. Up to 100 values.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// ConsumerProfileId - Only return detections on devices enrolled by these consumer profiles. Up to 100 values.
	ConsumerProfileId *any `json:"consumer_profile_id,omitempty"`
	// ConsumerDeviceId - Only return detections on these devices. Up to 100 values.
	ConsumerDeviceId *any `json:"consumer_device_id,omitempty"`
	// ToolKey - Only return detections of these AI tools. Up to 100 values.
	ToolKey *any `json:"tool_key,omitempty"`
	// PolicyStatus - Only return detections of tools with these approval statuses. Pass `not_sanctioned` and `unreviewed` to list shadow AI.
	PolicyStatus *any `json:"policy_status,omitempty"`
	// Status - Only return detections the devices still report (`present`) or no longer report (`gone`). Defaults to `present`.
	Status *any `json:"status,omitempty"`
}

// MapAiToolDetectionsListQueryFromJSON deserializes JSON data into a AiToolDetectionsListQuery.
func MapAiToolDetectionsListQueryFromJSON(data []byte) (*AiToolDetectionsListQuery, error) {
	var v AiToolDetectionsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolDetectionsListQueryToJSON serializes a AiToolDetectionsListQuery to JSON.
func MapAiToolDetectionsListQueryToJSON(v *AiToolDetectionsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
