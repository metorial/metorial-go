package deviceenrollmenttokens

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// ConsumersDeviceEnrollmentTokensCreateOutput represents the consumers device enrollment tokens create output type.
type ConsumersDeviceEnrollmentTokensCreateOutput struct {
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

// MapConsumersDeviceEnrollmentTokensCreateOutputFromJSON deserializes JSON data into a ConsumersDeviceEnrollmentTokensCreateOutput.
func MapConsumersDeviceEnrollmentTokensCreateOutputFromJSON(data []byte) (*ConsumersDeviceEnrollmentTokensCreateOutput, error) {
	var v ConsumersDeviceEnrollmentTokensCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDeviceEnrollmentTokensCreateOutputToJSON serializes a ConsumersDeviceEnrollmentTokensCreateOutput to JSON.
func MapConsumersDeviceEnrollmentTokensCreateOutputToJSON(v *ConsumersDeviceEnrollmentTokensCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// ConsumersDeviceEnrollmentTokensCreateBody represents the consumers device enrollment tokens create body type.
type ConsumersDeviceEnrollmentTokensCreateBody struct {
	// Name - Display name.
	Name string `json:"name"`
	// ExpiresAt - When the token stops enrolling devices. Must be in the future. Never expires when omitted or `null`.
	ExpiresAt *nullable.Nullable[time.Time] `json:"expires_at,omitempty"`
	// MaxUses - How many devices the token can enroll, from 1 to 100,000. No limit when omitted or `null`.
	MaxUses *nullable.Nullable[float64] `json:"max_uses,omitempty"`
}

// MapConsumersDeviceEnrollmentTokensCreateBodyFromJSON deserializes JSON data into a ConsumersDeviceEnrollmentTokensCreateBody.
func MapConsumersDeviceEnrollmentTokensCreateBodyFromJSON(data []byte) (*ConsumersDeviceEnrollmentTokensCreateBody, error) {
	var v ConsumersDeviceEnrollmentTokensCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapConsumersDeviceEnrollmentTokensCreateBodyToJSON serializes a ConsumersDeviceEnrollmentTokensCreateBody to JSON.
func MapConsumersDeviceEnrollmentTokensCreateBodyToJSON(v *ConsumersDeviceEnrollmentTokensCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
