package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/tokens"
)

// AiGatewayTokensEndpoint provides access to aPI keys for the AI gateway. Rulesets decide which models a token can use, what is guardrailed and cached, and how much it can use. A token has rules of its own and inherits the rules of its consumer and groups.
type AiGatewayTokensEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayTokensEndpoint creates a new AiGatewayTokensEndpoint.
func NewAiGatewayTokensEndpoint(client *endpoint.Client) *AiGatewayTokensEndpoint {
	return &AiGatewayTokensEndpoint{client: client}
}

// AiGatewayTokensEndpointListParams contains optional query parameters for List.
type AiGatewayTokensEndpointListParams struct {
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

// AiGatewayTokensEndpointCreateBody contains the request body for Create.
type AiGatewayTokensEndpointCreateBody struct {
	// Name - A name for the token
	Name string `json:"name"`
	// ConsumerId - The token permanently inherits this consumer’s rules and group memberships. Requires gateway management permission if any server lookup is restricted by a ruleset.
	ConsumerId *string `json:"consumer_id,omitempty"`
	// RulesetIds - Shared rulesets to assign to the token, closest to the token first. Granting access to a server lookup requires gateway management permission.
	RulesetIds *[]string `json:"ruleset_ids,omitempty"`
	// Metadata - Replaces metadata. Rules cannot read `case_code`. Without inference log access, updates preserve the code and you cannot set one on creation if the gateway requires token codes.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ExpiresAt - When the token stops working. Omit for no expiry.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// AiGatewayTokensEndpointUpdateBody contains the request body for Update.
type AiGatewayTokensEndpointUpdateBody struct {
	// Name - A name for the token
	Name *string `json:"name,omitempty"`
	// Metadata - Replaces metadata. Rules cannot read `case_code`. Without inference log access, updates preserve the code and you cannot set one on creation if the gateway requires token codes.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ExpiresAt - When the token stops working. Pass null to never expire.
	ExpiresAt *nullable.Nullable[string] `json:"expires_at,omitempty"`
}

// List returns a paginated list of tokens. Suspended, expired and revoked tokens are included unless you filter by `status`.
func (e *AiGatewayTokensEndpoint) List(instanceId string, params *AiGatewayTokensEndpointListParams) (*tokens.AiGatewayTokensListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "tokens"},
		Query: query,
	}
	var result tokens.AiGatewayTokensListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a token by ID. The secret is never returned again.
func (e *AiGatewayTokensEndpoint) Get(instanceId string, tokenId string) (*tokens.AiGatewayTokensGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "tokens", tokenId},
	}
	var result tokens.AiGatewayTokensGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a token. The response contains the secret, which is shown only this once.
func (e *AiGatewayTokensEndpoint) Create(instanceId string, body *AiGatewayTokensEndpointCreateBody) (*tokens.AiGatewayTokensCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "tokens"},
		Body: body,
	}
	var result tokens.AiGatewayTokensCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates the name, metadata or expiry of a token. Rules are managed with the ruleset, limit and model access endpoints.
func (e *AiGatewayTokensEndpoint) Update(instanceId string, tokenId string, body *AiGatewayTokensEndpointUpdateBody) (*tokens.AiGatewayTokensUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "tokens", tokenId},
		Body: body,
	}
	var result tokens.AiGatewayTokensUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Restore makes a token work again that is suspended with the reason `restore_required`. Check first that its consumer is still the person it was made for.
func (e *AiGatewayTokensEndpoint) Restore(instanceId string, tokenId string) (*tokens.AiGatewayTokensRestoreOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "tokens", tokenId, "restore"},
	}
	var result tokens.AiGatewayTokensRestoreOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Revoke revokes a token. Requests made with it are rejected from then on.
func (e *AiGatewayTokensEndpoint) Revoke(instanceId string, tokenId string) (*tokens.AiGatewayTokensRevokeOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "tokens", tokenId, "revoke"},
	}
	var result tokens.AiGatewayTokensRevokeOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
