package tokens

import (
	"encoding/json"
	"time"
)

// AiGatewayTokensCreateOutputConsumer - The consumer the token was created for. Inference logs and usage can be filtered by it. Null if the token has no consumer or the consumer no longer exists.
type AiGatewayTokensCreateOutputConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayTokensCreateOutput represents the ai gateway tokens create output type.
type AiGatewayTokensCreateOutput struct {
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
	Consumer *AiGatewayTokensCreateOutputConsumer `json:"consumer,omitempty"`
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

// MapAiGatewayTokensCreateOutputFromJSON deserializes JSON data into a AiGatewayTokensCreateOutput.
func MapAiGatewayTokensCreateOutputFromJSON(data []byte) (*AiGatewayTokensCreateOutput, error) {
	var v AiGatewayTokensCreateOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensCreateOutputToJSON serializes a AiGatewayTokensCreateOutput to JSON.
func MapAiGatewayTokensCreateOutputToJSON(v *AiGatewayTokensCreateOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayTokensCreateBody represents the ai gateway tokens create body type.
type AiGatewayTokensCreateBody struct {
	// Name - A name for the token
	Name string `json:"name"`
	// ConsumerId - The token permanently inherits this consumer’s rules and group memberships. Requires gateway management permission if any server lookup is restricted by a ruleset.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetIds - Shared rulesets to assign to the token, closest to the token first. Granting access to a server lookup requires gateway management permission.
	RulesetIds *[]string `json:"ruleset_ids,omitempty"`
	// Metadata - Replaces metadata. Rules cannot read `case_code`. Without inference log access, updates preserve the code and you cannot set one on creation if the gateway requires token codes.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ExpiresAt - When the token stops working. Omit for no expiry.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// MapAiGatewayTokensCreateBodyFromJSON deserializes JSON data into a AiGatewayTokensCreateBody.
func MapAiGatewayTokensCreateBodyFromJSON(data []byte) (*AiGatewayTokensCreateBody, error) {
	var v AiGatewayTokensCreateBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensCreateBodyToJSON serializes a AiGatewayTokensCreateBody to JSON.
func MapAiGatewayTokensCreateBodyToJSON(v *AiGatewayTokensCreateBody) ([]byte, error) {
	return json.Marshal(v)
}
