package aitools

import (
	"encoding/json"
	"time"
)

// AiToolsListOutputItemsMaker - Company or project that makes the tool.
type AiToolsListOutputItemsMaker struct {
	// Id - Unique ID.
	Id string `json:"id"`
	// Name - Display name.
	Name string `json:"name"`
}

// AiToolsListOutputItemsPolicy - Whether the tool is approved in this instance.
type AiToolsListOutputItemsPolicy struct {
	// Status - `sanctioned` tools are approved for use, `not_sanctioned` tools are not. Tools nobody has decided on yet are `unreviewed`.
	Status string `json:"status"`
	// Note - Why the tool was approved or not, as the admin wrote it.
	Note *string `json:"note,omitempty"`
	// DecidedAt - When the status was last changed. `null` while nobody has decided.
	DecidedAt *time.Time `json:"decided_at,omitempty"`
}

// AiToolsListOutputItems represents the ai tools list output items type.
type AiToolsListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Key - Catalog key of the AI tool. Use it in place of an ID in paths and filters.
	Key string `json:"key"`
	// Name - Display name.
	Name string `json:"name"`
	// Description - Free-text description.
	Description string `json:"description"`
	// Maker - Company or project that makes the tool.
	Maker AiToolsListOutputItemsMaker `json:"maker"`
	// Website - Product website.
	Website *string `json:"website,omitempty"`
	// Surfaces - Where the tool runs: `cli`, `ide`, `ide-extension`, `desktop`, `web` or `cloud`.
	Surfaces []string `json:"surfaces"`
	// Policy - Whether the tool is approved in this instance.
	Policy AiToolsListOutputItemsPolicy `json:"policy"`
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

// AiToolsListOutputPagination represents the ai tools list output pagination type.
type AiToolsListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiToolsListOutput represents the ai tools list output type.
type AiToolsListOutput struct {
	// Object - String representing the object’s type.
	Object     string                      `json:"object"`
	Items      []AiToolsListOutputItems    `json:"items"`
	Pagination AiToolsListOutputPagination `json:"pagination"`
}

// MapAiToolsListOutputFromJSON deserializes JSON data into a AiToolsListOutput.
func MapAiToolsListOutputFromJSON(data []byte) (*AiToolsListOutput, error) {
	var v AiToolsListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolsListOutputToJSON serializes a AiToolsListOutput to JSON.
func MapAiToolsListOutputToJSON(v *AiToolsListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiToolsListQuery represents the ai tools list query type.
type AiToolsListQuery struct {
	// PolicyStatus - Only return tools with these approval statuses. Pass `not_sanctioned` and `unreviewed` to list shadow AI.
	PolicyStatus *any `json:"policy_status,omitempty"`
	// Detected - When `true`, only return tools found on at least one signed-in device. When `false`, only tools found on none.
	Detected *bool `json:"detected,omitempty"`
}

// MapAiToolsListQueryFromJSON deserializes JSON data into a AiToolsListQuery.
func MapAiToolsListQueryFromJSON(data []byte) (*AiToolsListQuery, error) {
	var v AiToolsListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiToolsListQueryToJSON serializes a AiToolsListQuery to JSON.
func MapAiToolsListQueryToJSON(v *AiToolsListQuery) ([]byte, error) {
	return json.Marshal(v)
}
