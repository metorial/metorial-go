package modelaccess

import (
	"encoding/json"
)

// AiGatewayModelAccessSearchTargetsOutputItems represents the ai gateway model access search targets output items type.
type AiGatewayModelAccessSearchTargetsOutputItems struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Kind - What the rule matches. `lab`, `family`, `model` and `virtual_model` match the requested model; `provider` matches the upstream provider that serves it.
	Kind string `json:"kind"`
	// Slug - Catalog slug to use as the rule target.
	Slug string `json:"slug"`
	// Name - Display name.
	Name string `json:"name"`
	// LabSlug - Slug of the lab behind the target. `null` for providers.
	LabSlug *string `json:"lab_slug,omitempty"`
	// LogoUrl - Logo URL. `null` when there is none.
	LogoUrl *string `json:"logo_url,omitempty"`
	// ModelCount - Number of models the target covers, or offerings for a provider. `null` for a single model.
	ModelCount *float64 `json:"model_count,omitempty"`
}

// AiGatewayModelAccessSearchTargetsOutput represents the ai gateway model access search targets output type.
type AiGatewayModelAccessSearchTargetsOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Items - Matching targets, grouped by kind: labs, families, models, then providers.
	Items []AiGatewayModelAccessSearchTargetsOutputItems `json:"items"`
}

// MapAiGatewayModelAccessSearchTargetsOutputFromJSON deserializes JSON data into a AiGatewayModelAccessSearchTargetsOutput.
func MapAiGatewayModelAccessSearchTargetsOutputFromJSON(data []byte) (*AiGatewayModelAccessSearchTargetsOutput, error) {
	var v AiGatewayModelAccessSearchTargetsOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessSearchTargetsOutputToJSON serializes a AiGatewayModelAccessSearchTargetsOutput to JSON.
func MapAiGatewayModelAccessSearchTargetsOutputToJSON(v *AiGatewayModelAccessSearchTargetsOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayModelAccessSearchTargetsQuery represents the ai gateway model access search targets query type.
type AiGatewayModelAccessSearchTargetsQuery struct {
	// Query - Only targets whose slug or name contains this text.
	Query *string `json:"query,omitempty"`
	// Kind - Only targets of one of these kinds.
	Kind *any `json:"kind,omitempty"`
	// Limit - Most targets to return per kind, up to 100. Defaults to 20.
	Limit *float64 `json:"limit,omitempty"`
}

// MapAiGatewayModelAccessSearchTargetsQueryFromJSON deserializes JSON data into a AiGatewayModelAccessSearchTargetsQuery.
func MapAiGatewayModelAccessSearchTargetsQueryFromJSON(data []byte) (*AiGatewayModelAccessSearchTargetsQuery, error) {
	var v AiGatewayModelAccessSearchTargetsQuery
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayModelAccessSearchTargetsQueryToJSON serializes a AiGatewayModelAccessSearchTargetsQuery to JSON.
func MapAiGatewayModelAccessSearchTargetsQueryToJSON(v *AiGatewayModelAccessSearchTargetsQuery) ([]byte, error) {
	return json.Marshal(v)
}
