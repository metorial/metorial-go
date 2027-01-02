package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/nullable"
	"github.com/metorial/metorial-go/v1/resources/aigateway/virtualmodels/comparisons"
)

// AiGatewayVirtualModelsComparisonsEndpoint provides access to a comparison records how other models did against a baseline on the same cases, for one rule of a virtual model. An instance can require a passing one before requests move to a new model. Models, cost and latency are read from the inference logs; scores are recorded as submitted.
type AiGatewayVirtualModelsComparisonsEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayVirtualModelsComparisonsEndpoint creates a new AiGatewayVirtualModelsComparisonsEndpoint.
func NewAiGatewayVirtualModelsComparisonsEndpoint(client *endpoint.Client) *AiGatewayVirtualModelsComparisonsEndpoint {
	return &AiGatewayVirtualModelsComparisonsEndpoint{client: client}
}

// AiGatewayVirtualModelsComparisonsEndpointListParams contains optional query parameters for List.
type AiGatewayVirtualModelsComparisonsEndpointListParams struct {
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
	// Id - Only comparisons with one of these IDs.
	Id *any `json:"id,omitempty"`
}

// AiGatewayVirtualModelsComparisonsEndpointCreateBody contains the request body for Create.
type AiGatewayVirtualModelsComparisonsEndpointCreateBody struct {
	// Definition - How the virtual model picks a model for each request
	Definition map[string]any `json:"definition"`
	// RuleId - Rule that was compared. `null` for the default route.
	RuleId *string `json:"rule_id,omitempty"`
	// LeavesRule - Set to `true` to compare the requests that `rule_id` handles in the current version and `definition` no longer sends to it, for example because the rule is removed. Defaults to `false`.
	LeavesRule *bool `json:"leaves_rule,omitempty"`
	// NextRuleId - Destination rule for requests leaving a live rule. Use `null` for the default route. Required when more than one destination takes over.
	NextRuleId *nullable.Nullable[string] `json:"next_rule_id,omitempty"`
	// BaseVersionId - Live virtual model version used to run the comparison. A newer version requires a fresh comparison.
	BaseVersionId *string `json:"base_version_id,omitempty"`
	// BaselineModel - Slug of the model the others are compared with.
	BaselineModel string `json:"baseline_model"`
	// CandidateModels - Models that were compared with the baseline, at most 3.
	CandidateModels []string `json:"candidate_models"`
	// CaseCount - How many cases were compared, from 1 to 500.
	CaseCount float64 `json:"case_count"`
	// Results - One result per case and model. The baseline needs an answer for every case.
	Results []map[string]any `json:"results"`
	// SourceRequestIds - Where each case comes from, one entry per case in order. A comparison is refused when more than half of its cases are flagged requests. Like the scores, this is recorded as submitted.
	SourceRequestIds *[]*string `json:"source_request_ids,omitempty"`
}

// List returns a paginated list of the comparisons of a virtual model, without the results of each case.
func (e *AiGatewayVirtualModelsComparisonsEndpoint) List(instanceId string, virtualModelId string, params *AiGatewayVirtualModelsComparisonsEndpointListParams) (*comparisons.AiGatewayVirtualModelsComparisonsListOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "comparisons"},
		Query: query,
	}
	var result comparisons.AiGatewayVirtualModelsComparisonsListOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a comparison of a virtual model by ID, with the result of each case.
func (e *AiGatewayVirtualModelsComparisonsEndpoint) Get(instanceId string, virtualModelId string, comparisonId string) (*comparisons.AiGatewayVirtualModelsComparisonsGetOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "comparisons", comparisonId},
	}
	var result comparisons.AiGatewayVirtualModelsComparisonsGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create approves the cases and grades of a finished comparison. Requires gateway management, write and inference log access. Each result must be your own playground request from the last 7 days with `comparison_version` metadata set to the current version ID. Each request counts once.
func (e *AiGatewayVirtualModelsComparisonsEndpoint) Create(instanceId string, virtualModelId string, body *AiGatewayVirtualModelsComparisonsEndpointCreateBody) (*comparisons.AiGatewayVirtualModelsComparisonsCreateOutput, error) {
	req := &endpoint.Request{
		Path: []string{"instances", instanceId, "ai-gateway", "virtual-models", virtualModelId, "comparisons"},
		Body: body,
	}
	var result comparisons.AiGatewayVirtualModelsComparisonsCreateOutput
	if err := e.client.Post(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
