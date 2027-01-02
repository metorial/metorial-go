package deviceenrollmenttokens

import (
	"encoding/json"
	"time"
)

// ConsumersDeviceEnrollmentTokensListOutputItems represents the consumers device enrollment tokens list output items type.
type ConsumersDeviceEnrollmentTokensListOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique ID.
	Id string `json:"id"`
	// Status - Whether the token can enroll devices now. `expired` after `expires_at`, `used_up` once `use_count` reached `max_uses`, `revoked` once revoked. Only `active` tokens enroll devices.
	Status string `json:"status"`
	// Name - Display name.
	Name string `json:"name"`
	// Secret - The token itself, to put into your device management tool. Returned only when the token is created. `null` on every other response.
	Secret *string `json:"secret,omitempty"`
	// SecretRedacted - The first and last characters of the token, to recognize it.
	SecretRedacted string `json:"secret_redacted"`
	// MaxUses - How many devices the token can enroll. `null` for no limit.
	MaxUses *float64 `json:"max_uses,omitempty"`
	// UseCount - How many devices the token enrolled so far.
	UseCount float64 `json:"use_count"`
	// PendingDeviceCount - Devices enrolled with the token that no person has signed in on yet. Revoking the token leaves them working.
	PendingDeviceCount float64 `json:"pending_device_count"`
	// ExpiresAt - When the token stops enrolling devices. `null` if it never expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// LastUsedAt - When the token last enrolled a device. `null` if it never did.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// RevokedAt - When the token was revoked. `null` while it is not revoked.
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - Last update time.
	UpdatedAt time.Time `json:"updated_at"`
}

// ConsumersDeviceEnrollmentTokensListOutputPagination represents the consumers device enrollment tokens list output pagination type.
type ConsumersDeviceEnrollmentTokensListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// ConsumersDeviceEnrollmentTokensListOutput represents the consumers device enrollment tokens list output type.
type ConsumersDeviceEnrollmentTokensListOutput struct {
	// Object - String representing the object’s type.
	Object     string                                              `json:"object"`
	Items      []ConsumersDeviceEnrollmentTokensListOutputItems    `json:"items"`
	Pagination ConsumersDeviceEnrollmentTokensListOutputPagination `json:"pagination"`
}

// MapConsumersDeviceEnrollmentTokensListOutputFromJSON deserializes JSON data into a ConsumersDeviceEnrollmentTokensListOutput.
func MapConsumersDeviceEnrollmentTokensListOutputFromJSON(data []byte) (*ConsumersDeviceEnrollmentTokensListOutput, error) {
	var v ConsumersDeviceEnrollmentTokensListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDeviceEnrollmentTokensListOutputToJSON serializes a ConsumersDeviceEnrollmentTokensListOutput to JSON.
func MapConsumersDeviceEnrollmentTokensListOutputToJSON(v *ConsumersDeviceEnrollmentTokensListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConsumersDeviceEnrollmentTokensListQuery represents the consumers device enrollment tokens list query type.
type ConsumersDeviceEnrollmentTokensListQuery struct {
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
	// Status - Only return tokens with these statuses. Returns every token when omitted.
	Status *any `json:"status,omitempty"`
}

// MapConsumersDeviceEnrollmentTokensListQueryFromJSON deserializes JSON data into a ConsumersDeviceEnrollmentTokensListQuery.
func MapConsumersDeviceEnrollmentTokensListQueryFromJSON(data []byte) (*ConsumersDeviceEnrollmentTokensListQuery, error) {
	var v ConsumersDeviceEnrollmentTokensListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDeviceEnrollmentTokensListQueryToJSON serializes a ConsumersDeviceEnrollmentTokensListQuery to JSON.
func MapConsumersDeviceEnrollmentTokensListQueryToJSON(v *ConsumersDeviceEnrollmentTokensListQuery) ([]byte, error) {
	return json.Marshal(v)
}
