package tokens

import (
	"encoding/json"
	"time"
)

// AiGatewayTokensRestoreOutputConsumer - The consumer the token was created for. Inference logs and usage can be filtered by it. Null if the token has no consumer or the consumer no longer exists.
type AiGatewayTokensRestoreOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayTokensRestoreOutput represents the ai gateway tokens restore output type.
type AiGatewayTokensRestoreOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The token's unique identifier
	Id string `json:"id"`
	// Name - The token's name
	Name string `json:"name"`
	// Prefix - The first characters of the secret, to recognize the token by
	Prefix string `json:"prefix"`
	// SecretRedacted - A shortened form of the secret showing its first and last characters, to recognize the token by.
	SecretRedacted string `json:"secret_redacted"`
	// Secret - The secret to send as the API key of AI gateway requests. Only returned when the token is created.
	Secret *string `json:"secret,omitempty"`
	// Consumer - The consumer the token was created for. Inference logs and usage can be filtered by it. Null if the token has no consumer or the consumer no longer exists.
	Consumer *AiGatewayTokensRestoreOutputConsumer `json:"consumer,omitempty"`
	// Metadata - User-defined metadata. Virtual model rules can read it as `token.metadata`, except `case_code`, which is also left out here if you can’t read inference logs.
	Metadata map[string]string `json:"metadata"`
	// LastUsedAt - When the token last made a request
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// LastUsedUserAgent - The user agent of the latest request made with the token, up to 200 characters. Updated at most once a minute, like last_used_at.
	LastUsedUserAgent *string `json:"last_used_user_agent,omitempty"`
	// ExpiresAt - When the token stops working. Null if it never expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// SuspendedAt - When the token stopped accepting requests because of its consumer. `null` while it isn’t suspended.
	SuspendedAt *time.Time `json:"suspended_at,omitempty"`
	// SuspensionReason - `consumer_lost_access` when the consumer has no portal access in the instance and isn’t a member of the organization. `restore_required` when they lost access and got it back, and the token is from before that. It stays suspended until you restore or revoke it.
	SuspensionReason *string `json:"suspension_reason,omitempty"`
	// RevokedAt - When the token was revoked
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// MapAiGatewayTokensRestoreOutputFromJSON deserializes JSON data into a AiGatewayTokensRestoreOutput.
func MapAiGatewayTokensRestoreOutputFromJSON(data []byte) (*AiGatewayTokensRestoreOutput, error) {
	var v AiGatewayTokensRestoreOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensRestoreOutputToJSON serializes a AiGatewayTokensRestoreOutput to JSON.
func MapAiGatewayTokensRestoreOutputToJSON(v *AiGatewayTokensRestoreOutput) ([]byte, error) {
	return json.Marshal(v)
}
