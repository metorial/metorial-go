package comparisons

import (
	"encoding/json"
	"time"
)

// AiGatewayVirtualModelsComparisonsGetOutputModels represents the ai gateway virtual models comparisons get output models type.
type AiGatewayVirtualModelsComparisonsGetOutputModels struct {
	// Model - Slug of the model.
	Model string `json:"model"`
	// CompletedCases - How many cases the model answered.
	CompletedCases float64 `json:"completed_cases"`
	// Quality - Average score over all cases, from 0 to 100. `null` when the model did not answer every case.
	Quality *float64 `json:"quality,omitempty"`
	// ExactScores - Scores submitted as an exact match with an expected answer.
	ExactScores float64 `json:"exact_scores"`
	// PersonScores - Scores submitted as the judgement of a person.
	PersonScores float64 `json:"person_scores"`
	// CostUsd - Cost of the answers in USD, read from the inference logs. `null` when the price of an answer is not known, for example for a model you host.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// P95Ms - 95th percentile latency in milliseconds, read from the inference logs. `null` when there are no answers.
	P95Ms *float64 `json:"p95_ms,omitempty"`
}

// AiGatewayVirtualModelsComparisonsGetOutputResults represents the ai gateway virtual models comparisons get output results type.
type AiGatewayVirtualModelsComparisonsGetOutputResults struct {
	// Case - Index of the case, counting from 0.
	Case float64 `json:"case"`
	// Model - Slug of the model.
	Model string `json:"model"`
	// RequestId - Inference log of the answer. `null` without access to inference logs or when the model did not answer the case.
	RequestId *string `json:"request_id,omitempty"`
	// Score - Submitted score of the answer, from 0 to 100.
	Score *float64 `json:"score,omitempty"`
	// ScoreSource - How the answer was scored.
	ScoreSource *string `json:"score_source,omitempty"`
	// CostUsd - Cost of the answer in USD. `null` when its price is not known.
	CostUsd *float64 `json:"cost_usd,omitempty"`
	// LatencyMs - How long the answer took, in milliseconds.
	LatencyMs *float64 `json:"latency_ms,omitempty"`
}

// AiGatewayVirtualModelsComparisonsGetOutput represents the ai gateway virtual models comparisons get output type.
type AiGatewayVirtualModelsComparisonsGetOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Id - Unique identifier for the comparison.
	Id string `json:"id"`
	// RuleId - Rule this is about. `null` for the default route.
	RuleId *string `json:"rule_id,omitempty"`
	// Condition - Expression of the rule when it was compared. `null` for the default route.
	Condition *string `json:"condition,omitempty"`
	// SuiteKey - Key of the approved cases, used to require this suite for future comparisons. Older comparisons without verified requests return `null`.
	SuiteKey *string `json:"suite_key,omitempty"`
	// BaselineModel - Slug of the model the others were compared with.
	BaselineModel string `json:"baseline_model"`
	// CaseCount - How many cases were compared.
	CaseCount float64 `json:"case_count"`
	// ImportedCases - How many cases were submitted with the logged request they come from.
	ImportedCases float64 `json:"imported_cases"`
	// FlaggedCases - How many cases came from requests that their authors had flagged when the comparison was saved. `null` without access to inference logs.
	FlaggedCases *float64 `json:"flagged_cases,omitempty"`
	// Models - Result per model, starting with the baseline.
	Models []AiGatewayVirtualModelsComparisonsGetOutputModels `json:"models"`
	// Results - Result of every case and model, without prompts or answers. `null` in lists.
	Results *[]AiGatewayVirtualModelsComparisonsGetOutputResults `json:"results,omitempty"`
	// CreatedAt - Creation time.
	CreatedAt time.Time `json:"created_at"`
}

// MapAiGatewayVirtualModelsComparisonsGetOutputFromJSON deserializes JSON data into a AiGatewayVirtualModelsComparisonsGetOutput.
func MapAiGatewayVirtualModelsComparisonsGetOutputFromJSON(data []byte) (*AiGatewayVirtualModelsComparisonsGetOutput, error) {
	var v AiGatewayVirtualModelsComparisonsGetOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayVirtualModelsComparisonsGetOutputToJSON serializes a AiGatewayVirtualModelsComparisonsGetOutput to JSON.
func MapAiGatewayVirtualModelsComparisonsGetOutputToJSON(v *AiGatewayVirtualModelsComparisonsGetOutput) ([]byte, error) {
	return json.Marshal(v)
}
