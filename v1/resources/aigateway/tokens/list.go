package tokens

import (
	"encoding/json"
	"time"
)

// AiGatewayTokensListOutputItemsConsumer - The consumer the token was created for. Inference logs and usage can be filtered by it. Null if the token has no consumer or the consumer no longer exists.
type AiGatewayTokensListOutputItemsConsumer struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - The consumer's unique identifier
	Id string `json:"id"`
	// Name - The consumer's name
	Name string `json:"name"`
	// Email - The consumer's email address
	Email string `json:"email"`
}

// AiGatewayTokensListOutputItems represents the ai gateway tokens list output items type.
type AiGatewayTokensListOutputItems struct {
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
	Consumer *AiGatewayTokensListOutputItemsConsumer `json:"consumer,omitempty"`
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

// AiGatewayTokensListOutputPagination represents the ai gateway tokens list output pagination type.
type AiGatewayTokensListOutputPagination struct {
	// HasMoreBefore - Whether there are items before this page.
	HasMoreBefore bool `json:"has_more_before"`
	// HasMoreAfter - Whether there are items after this page.
	HasMoreAfter bool `json:"has_more_after"`
	// Before - Cursor for the previous page, returned by lists that page by cursor. Pass it as `before`.
	Before *string `json:"before,omitempty"`
	// After - Cursor for the next page, returned by lists that page by cursor. Pass it as `after`.
	After *string `json:"after,omitempty"`
}

// AiGatewayTokensListOutput represents the ai gateway tokens list output type.
type AiGatewayTokensListOutput struct {
	// Object - String representing the object’s type.
	Object     string                              `json:"object"`
	Items      []AiGatewayTokensListOutputItems    `json:"items"`
	Pagination AiGatewayTokensListOutputPagination `json:"pagination"`
}

// MapAiGatewayTokensListOutputFromJSON deserializes JSON data into a AiGatewayTokensListOutput.
func MapAiGatewayTokensListOutputFromJSON(data []byte) (*AiGatewayTokensListOutput, error) {
	var v AiGatewayTokensListOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensListOutputToJSON serializes a AiGatewayTokensListOutput to JSON.
func MapAiGatewayTokensListOutputToJSON(v *AiGatewayTokensListOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayTokensListQuery represents the ai gateway tokens list query type.
type AiGatewayTokensListQuery struct {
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
	// Id - Only tokens with one of these IDs.
	Id *any `json:"id,omitempty"`
	// ConsumerId - Only tokens created for one of these consumers.
	ConsumerId *any `json:"consumer_id,omitempty"`
	// HasConsumer - Pass `true` for only tokens created for a consumer, or `false` for only tokens without one.
	HasConsumer *bool `json:"has_consumer,omitempty"`
	// Status - Only tokens in one of these states. `active` tokens accept requests, `suspended` tokens belong to a consumer who lost access, `expired` tokens passed their `expires_at`, and `revoked` tokens were revoked, whether or not they had also expired.
	Status *any `json:"status,omitempty"`
	// Search - Only tokens whose name, prefix or consumer name contains this text, ignoring case, or whose ID or consumer's ID equals it.
	Search *string `json:"search,omitempty"`
}

// MapAiGatewayTokensListQueryFromJSON deserializes JSON data into a AiGatewayTokensListQuery.
func MapAiGatewayTokensListQueryFromJSON(data []byte) (*AiGatewayTokensListQuery, error) {
	var v AiGatewayTokensListQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayTokensListQueryToJSON serializes a AiGatewayTokensListQuery to JSON.
func MapAiGatewayTokensListQueryToJSON(v *AiGatewayTokensListQuery) ([]byte, error) {
	return json.Marshal(v)
}
