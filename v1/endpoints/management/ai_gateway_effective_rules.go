package management

import (
	"github.com/metorial/metorial-go/v1/internal/endpoint"
	"github.com/metorial/metorial-go/v1/resources/aigateway/effectiverules"
)

// AiGatewayEffectiveRulesEndpoint provides access to the effective rules show what a token, a consumer or the whole instance ends up with after every ruleset that applies has been combined, and which ruleset decided each rule.
type AiGatewayEffectiveRulesEndpoint struct {
	client *endpoint.Client
}

// NewAiGatewayEffectiveRulesEndpoint creates a new AiGatewayEffectiveRulesEndpoint.
func NewAiGatewayEffectiveRulesEndpoint(client *endpoint.Client) *AiGatewayEffectiveRulesEndpoint {
	return &AiGatewayEffectiveRulesEndpoint{client: client}
}

// AiGatewayEffectiveRulesEndpointGetParams contains optional query parameters for Get.
type AiGatewayEffectiveRulesEndpointGetParams struct {
	// SubjectKind - What to resolve the rules for.
	SubjectKind string `json:"subject_kind"`
	// SubjectId - ID of the token or consumer. Required unless `subject_kind` is `instance`.
	SubjectId *string `json:"subject_id,omitempty"`
}

// Get resolves the rulesets that apply to a token, a consumer or the instance, and returns the combined guardrails, caching, data handling and limits with the rulesets that decided them.
func (e *AiGatewayEffectiveRulesEndpoint) Get(instanceId string, params *AiGatewayEffectiveRulesEndpointGetParams) (*effectiverules.AiGatewayEffectiveRulesGetOutput, error) {
	var query map[string]any
	if params != nil {
		query = endpoint.StructToQuery(params)
	}
	req := &endpoint.Request{
		Path:  []string{"instances", instanceId, "ai-gateway", "effective-rules"},
		Query: query,
	}
	var result effectiverules.AiGatewayEffectiveRulesGetOutput
	if err := e.client.Get(req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
