package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/virtualmodels"
)

// AiGatewayVirtualModelsEndpoint provides access to virtual models are model names that pick a real model for every request, using rules, optional signals answered by a decision model, a default, and stickiness. Every change to the definition creates a new version.
type AiGatewayVirtualModelsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayVirtualModelsEndpoint creates a new AiGatewayVirtualModelsEndpoint.
func NewAiGatewayVirtualModelsEndpoint(client *endpoint.Client) *AiGatewayVirtualModelsEndpoint {
	return &AiGatewayVirtualModelsEndpoint{client: client}
}

// AiGatewayVirtualModelsEndpointListParams contains optional query parameters for List.
type AiGatewayVirtualModelsEndpointListParams struct {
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
	// Id - Only virtual models with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayVirtualModelsEndpointCreateBody contains the request body for Create.
type AiGatewayVirtualModelsEndpointCreateBody struct {
	// Slug - The model name to send in requests to use the virtual model. Defaults to one derived from the name, with a number added when it is taken.
	Slug *string `json:"slug,omitempty"`
	// Name - Display name, from 1 to 200 characters.
	Name string `json:"name"`
	// Description - Free-text description.
	Description *string `json:"description,omitempty"`
	// Definition - How the virtual model routes requests. Defaults to sending every request to one recommended model the instance can use.
	Definition *map[string]any `json:"definition,omitempty"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
}

// AiGatewayVirtualModelsEndpointCreateFromTemplateBody contains the request body for CreateFromTemplate.
type AiGatewayVirtualModelsEndpointCreateFromTemplateBody struct {
	// Template - The slug of the template to use
	Template string `json:"template"`
	// Slug - The model name to send in requests to use the virtual model. Defaults to one derived from the name, with a number added when it is taken.
	Slug *string `json:"slug,omitempty"`
	// Name - Display name, from 1 to 200 characters.
	Name string `json:"name"`
	// Description - What the virtual model is for. Defaults to the template's description.
	Description *string `json:"description,omitempty"`
	// Parameters - The model for each of the template's parameters, keyed by parameter key. Parameters left out use the template's suggested_model; the response warns when the instance cannot route to it yet.
	Parameters *map[string]string `json:"parameters,omitempty"`
	// DecisionConnectionId - The ID of your own provider connection to run the template's decision model on. Omit to use Metorial's, billed per call.
	DecisionConnectionId *string `json:"decision_connection_id,omitempty"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
}

// AiGatewayVirtualModelsEndpointApplyTemplateBody contains the request body for ApplyTemplate.
type AiGatewayVirtualModelsEndpointApplyTemplateBody struct {
	// Template - The slug of the template that supplies the new routing definition
	Template string `json:"template"`
	// StarterVersionId - The ID of the virtual model version created with the virtual model
	StarterVersionId string `json:"starter_version_id"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
}

// AiGatewayVirtualModelsEndpointTestDraftBody contains the request body for TestDraft.
type AiGatewayVirtualModelsEndpointTestDraftBody struct {
	// Definition - How the virtual model picks a model for each request
	Definition map[string]any `json:"definition"`
	// TokenId - The AI gateway token to test as, so rules see its consumer and metadata and its allowed models apply. Omit to test without a token's restrictions.
	TokenId *string `json:"token_id,omitempty"`
	// Dialect - The API format of the request: openai_chat (Chat Completions), anthropic_messages (Messages) or open_responses (Responses)
	Dialect string `json:"dialect"`
	// Request - The request body to route, in the format given by dialect
	Request map[string]any `json:"request"`
	// Metadata - Request metadata as sent in the x-metorial-metadata header. Rules read it as metadata, without case_code.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ForcedSignals - Signal values to use instead of asking the decision model, keyed by signal name, e.g. to see where `complexity` at its highest level routes. The decision model is not called when every signal is forced. Unknown signals, wrong types and unknown options or levels are rejected.
	ForcedSignals *map[string]any `json:"forced_signals,omitempty"`
}

// AiGatewayVirtualModelsEndpointValidateBody contains the request body for Validate.
type AiGatewayVirtualModelsEndpointValidateBody struct {
	// Definition - The definition to check, in the shape `definition` has when you create or update a virtual model.
	Definition map[string]any `json:"definition"`
	// Slug - The slug the virtual model has or will have. Pass it to also check that the definition does not route to the virtual model itself, whether the slug shadows a catalog model, and which comparisons are missing.
	Slug *string `json:"slug,omitempty"`
}

// AiGatewayVirtualModelsEndpointUpdateBody contains the request body for Update.
type AiGatewayVirtualModelsEndpointUpdateBody struct {
	// Name - Display name, from 1 to 200 characters.
	Name *string `json:"name,omitempty"`
	// Description - What the virtual model is for. Pass null to clear it.
	Description *nullable.Nullable[string] `json:"description,omitempty"`
	// Definition - How the virtual model picks a model for each request
	Definition *map[string]any `json:"definition,omitempty"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
	// ExpectedVersionId - The ID of the version you made your change from. Fails with a 409 error when another version is current by now.
	ExpectedVersionId *string `json:"expected_version_id,omitempty"`
	// ExpectedMetadata - Pass the name and description you read, including `null` for an unset description. The update fails with HTTP 409 if either value changed.
	ExpectedMetadata *map[string]any `json:"expected_metadata,omitempty"`
}

// AiGatewayVirtualModelsEndpointRollbackBody contains the request body for Rollback.
type AiGatewayVirtualModelsEndpointRollbackBody struct {
	// VersionId - The ID of the version to roll back to
	VersionId string `json:"version_id"`
	// BypassReason - Why to go live without a comparison the instance requires, up to 500 characters, not blank. Requires permission to manage the AI gateway. Saved with the version only when a comparison was missing.
	BypassReason *string `json:"bypass_reason,omitempty"`
}

// AiGatewayVirtualModelsEndpointTestBody contains the request body for Test.
type AiGatewayVirtualModelsEndpointTestBody struct {
	// Definition - A definition to test instead of the current one, without saving it
	Definition *map[string]any `json:"definition,omitempty"`
	// TokenId - The AI gateway token to test as, so rules see its consumer and metadata and its allowed models apply. Omit to test without a token's restrictions.
	TokenId *string `json:"token_id,omitempty"`
	// Dialect - The API format of the request: openai_chat (Chat Completions), anthropic_messages (Messages) or open_responses (Responses)
	Dialect string `json:"dialect"`
	// Request - The request body to route, in the format given by dialect
	Request map[string]any `json:"request"`
	// Metadata - Request metadata as sent in the x-metorial-metadata header. Rules read it as metadata, without case_code.
	Metadata *map[string]string `json:"metadata,omitempty"`
	// ForcedSignals - Signal values to use instead of asking the decision model, keyed by signal name, e.g. to see where `complexity` at its highest level routes. The decision model is not called when every signal is forced. Unknown signals, wrong types and unknown options or levels are rejected.
	ForcedSignals *map[string]any `json:"forced_signals,omitempty"`
}

// AiGatewayVirtualModelsEndpointReplayBody contains the request body for Replay.
type AiGatewayVirtualModelsEndpointReplayBody struct {
	// Definition - A definition to replay instead of the current one, without saving it
	Definition *map[string]any `json:"definition,omitempty"`
	// Limit - How many of the most recent requests to replay. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
}

// List returns a paginated list of virtual models.
func (e *AiGatewayVirtualModelsEndpoint) List(instanceId string, params *AiGatewayVirtualModelsEndpointListParams) (*virtualmodels.AiGatewayVirtualModelsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "virtual-models"},
		Query: query,
	}
	var result virtualmodels.AiGatewayVirtualModelsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a virtual model by ID or slug, with its current definition.
func (e *AiGatewayVirtualModelsEndpoint) Get(instanceId string, virtualModelId string) (*virtualmodels.AiGatewayVirtualModelsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId},
	}
	var result virtualmodels.AiGatewayVirtualModelsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create creates a virtual model with its first version. Requests that use its slug as the model are routed by the definition.
func (e *AiGatewayVirtualModelsEndpoint) Create(instanceId string, body *AiGatewayVirtualModelsEndpointCreateBody) (*virtualmodels.AiGatewayVirtualModelsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateFromTemplate creates a virtual model from a template, filling in the models it asks for. The definition can be changed afterwards like any other.
func (e *AiGatewayVirtualModelsEndpoint) CreateFromTemplate(instanceId string, body *AiGatewayVirtualModelsEndpointCreateFromTemplateBody) (*virtualmodels.AiGatewayVirtualModelsCreateFromTemplateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", "from-template"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsCreateFromTemplateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ApplyTemplate creates and activates a new version from a template using the instance’s suggested models. Requires the starter version to still be the only version.
func (e *AiGatewayVirtualModelsEndpoint) ApplyTemplate(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsEndpointApplyTemplateBody) (*virtualmodels.AiGatewayVirtualModelsApplyTemplateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "apply-template"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsApplyTemplateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// TestDraft shows which rule and models an unsaved definition selects without generating a response. Rules that need signals can trigger a paid decision call. Self-hosted calls use your configured cost estimate.
func (e *AiGatewayVirtualModelsEndpoint) TestDraft(instanceId string, body *AiGatewayVirtualModelsEndpointTestDraftBody) (*virtualmodels.AiGatewayVirtualModelsTestDraftOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", "test"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsTestDraftOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Validate checks a definition the same way saving it does and returns every problem instead of the first one. Nothing is saved and no model is called.
func (e *AiGatewayVirtualModelsEndpoint) Validate(instanceId string, body *AiGatewayVirtualModelsEndpointValidateBody) (*virtualmodels.AiGatewayVirtualModelsValidateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", "validate"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsValidateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates the name, description or definition of a virtual model. A new definition becomes a new version and takes effect right away. Fails with `model_comparison_required` when the instance requires comparisons and requests would move to a model that has not passed one.
func (e *AiGatewayVirtualModelsEndpoint) Update(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsEndpointUpdateBody) (*virtualmodels.AiGatewayVirtualModelsUpdateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsUpdateOutput
	if err := e.client.Patch(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a virtual model. Requests that use its slug are no longer routed by it, and the slug can be used again.
func (e *AiGatewayVirtualModelsEndpoint) Delete(instanceId string, virtualModelId string) (*virtualmodels.AiGatewayVirtualModelsDeleteOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId},
	}
	var result virtualmodels.AiGatewayVirtualModelsDeleteOutput
	if err := e.client.Delete(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Rollback makes an earlier version current again without creating a new version. Later versions stay in the history. A version with `comparison_missing` needs passing comparisons, or a new `bypass_reason`.
func (e *AiGatewayVirtualModelsEndpoint) Rollback(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsEndpointRollbackBody) (*virtualmodels.AiGatewayVirtualModelsRollbackOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "rollback"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsRollbackOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Test shows which rule and models the virtual model selects without generating a response. Rules that need signals can trigger a paid decision call. Self-hosted calls use your configured cost estimate.
func (e *AiGatewayVirtualModelsEndpoint) Test(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsEndpointTestBody) (*virtualmodels.AiGatewayVirtualModelsTestOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "test"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsTestOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Replay previews live or draft rules on recent API generation requests with logged content. Uses instance permissions and a fixed draw, without simulating provider failover. Decision calls can incur charges. Self-hosted models run again whenever signals are needed. Requires inference log access.
func (e *AiGatewayVirtualModelsEndpoint) Replay(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsEndpointReplayBody) (*virtualmodels.AiGatewayVirtualModelsReplayOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "replay"},
		Body: body,
	}
	var result virtualmodels.AiGatewayVirtualModelsReplayOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
