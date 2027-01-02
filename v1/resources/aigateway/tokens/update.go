package tokens

import (
	"encoding/json"
	"github.com/metorial/metorial-go/v1/nullable"
	"time"
)

// AiGatewayTokensUpdateOutputConsumer - The consumer the token was created for. Inference logs and usage can be filtered by it. Null if the token has no consumer or the consumer no longer exists.
type AiGatewayTokensUpdateOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayTokensUpdateOutput represents the ai gateway tokens update output type.
type AiGatewayTokensUpdateOutput struct {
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
	Consumer *AiGatewayTokensUpdateOutputConsumer `json:"consumer,omitempty"`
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

// MapAiGatewayTokensUpdateOutputFromJSON deserializes JSON data into a AiGatewayTokensUpdateOutput.
func MapAiGatewayTokensUpdateOutputFromJSON(data []byte) (*AiGatewayTokensUpdateOutput, error) {
	var v AiGatewayTokensUpdateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensUpdateOutputToJSON serializes a AiGatewayTokensUpdateOutput to JSON.
func MapAiGatewayTokensUpdateOutputToJSON(v *AiGatewayTokensUpdateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayTokensUpdateBody represents the ai gateway tokens update body type.
type AiGatewayTokensUpdateBody struct {
	// Name - A name for the token
	Name *string `json:"name,omitempty"`
	// Metadata - Replaces metadata. Rules cannot read `case_code`. Without inference log access, updates preserve the code and you cannot set one on creation if the gateway requires token codes.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ExpiresAt - When the token stops working. Pass null to never expire.
	ExpiresAt *nullable.Nullable[time.Time] `json:"expires_at,omitempty"`
}

// MapAiGatewayTokensUpdateBodyFromJSON deserializes JSON data into a AiGatewayTokensUpdateBody.
func MapAiGatewayTokensUpdateBodyFromJSON(data []byte) (*AiGatewayTokensUpdateBody, error) {
	var v AiGatewayTokensUpdateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensUpdateBodyToJSON serializes a AiGatewayTokensUpdateBody to JSON.
func MapAiGatewayTokensUpdateBodyToJSON(v *AiGatewayTokensUpdateBody) ([]byte, error) {
	return json.Marshal(v)
}
