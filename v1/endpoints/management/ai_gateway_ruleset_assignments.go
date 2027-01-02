package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/rulesetassignments"
)

// AiGatewayRulesetAssignmentsEndpoint provides access to an assignment applies a shared ruleset to a consumer group, a consumer or a token. A subject can have several rulesets, and the order of their priority decides which one wins when they disagree.
type AiGatewayRulesetAssignmentsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayRulesetAssignmentsEndpoint creates a new AiGatewayRulesetAssignmentsEndpoint.
func NewAiGatewayRulesetAssignmentsEndpoint(client *endpoint.Client) *AiGatewayRulesetAssignmentsEndpoint {
	return &AiGatewayRulesetAssignmentsEndpoint{client: client}
}

// AiGatewayRulesetAssignmentsEndpointListParams contains optional query parameters for List.
type AiGatewayRulesetAssignmentsEndpointListParams struct {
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
	// RulesetId - Only assignments of this ruleset.
	RulesetId *string `json:"ruleset_id,omitempty"`
	// SubjectKind - What the ruleset is assigned to: a consumer group, a single consumer, or a single token. Assigning to a person assigns to their consumer.
	SubjectKind *string `json:"subject_kind,omitempty"`
	// SubjectId - Only assignments to this group, consumer or token.
	SubjectId *string `json:"subject_id,omitempty"`
}

// AiGatewayRulesetAssignmentsEndpointAssignBody contains the request body for Assign.
type AiGatewayRulesetAssignmentsEndpointAssignBody struct {
	// Subjects - What to assign the ruleset to.
	Subjects []map[string]any `json:"subjects"`
}

// AiGatewayRulesetAssignmentsEndpointUnassignBody contains the request body for Unassign.
type AiGatewayRulesetAssignmentsEndpointUnassignBody struct {
	// Subjects - What to remove the ruleset from.
	Subjects []map[string]any `json:"subjects"`
}

// AiGatewayRulesetAssignmentsEndpointSetBody contains the request body for Set.
type AiGatewayRulesetAssignmentsEndpointSetBody struct {
	Subject map[string]any `json:"subject"`
	// RulesetIds - IDs of the shared rulesets the subject should have.
	RulesetIds []string `json:"ruleset_ids"`
}

// List returns the assignments of a ruleset, or of a consumer group, consumer or token. Pass `ruleset_id`, or `subject_kind` together with `subject_id`.
func (e *AiGatewayRulesetAssignmentsEndpoint) List(instanceId string, params *AiGatewayRulesetAssignmentsEndpointListParams) (*rulesetassignments.AiGatewayRulesetAssignmentsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "ruleset-assignments"},
		Query: query,
	}
	var result rulesetassignments.AiGatewayRulesetAssignmentsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Assign assigns a ruleset to up to 100 consumer groups, consumers or tokens. Existing assignments stay in place. Use global rules for the everyone group. Granting access to a server lookup requires gateway management permission.
func (e *AiGatewayRulesetAssignmentsEndpoint) Assign(instanceId string, rulesetId string, body *AiGatewayRulesetAssignmentsEndpointAssignBody) (*rulesetassignments.AiGatewayRulesetAssignmentsAssignOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId, "assignments"},
		Body: body,
	}
	var result rulesetassignments.AiGatewayRulesetAssignmentsAssignOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Unassign removes a ruleset from up to 100 consumer groups, consumers or tokens at once. Subjects that do not have it are ignored.
func (e *AiGatewayRulesetAssignmentsEndpoint) Unassign(instanceId string, rulesetId string, body *AiGatewayRulesetAssignmentsEndpointUnassignBody) (*rulesetassignments.AiGatewayRulesetAssignmentsUnassignOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "rulesets", rulesetId, "assignments", "delete"},
		Body: body,
	}
	var result rulesetassignments.AiGatewayRulesetAssignmentsUnassignOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Set replaces the rulesets assigned to one consumer group, consumer or token. Omitted rulesets are unassigned. Granting access to a server lookup requires gateway management permission.
func (e *AiGatewayRulesetAssignmentsEndpoint) Set(instanceId string, body *AiGatewayRulesetAssignmentsEndpointSetBody) (*rulesetassignments.AiGatewayRulesetAssignmentsSetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "ruleset-assignments"},
		Body: body,
	}
	var result rulesetassignments.AiGatewayRulesetAssignmentsSetOutput
	if err := e.client.Put(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
