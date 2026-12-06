package guardrails

import (
	"encoding/json"
)

// AiGatewayGuardrailsTestOutputMatches represents the ai gateway guardrails test output matches type.
type AiGatewayGuardrailsTestOutputMatches struct {
	// Check - Check that matched.
	Check string `json:"check"`
	// Type - Kind of value, such as `email` or `openai_key`. `term` for blocked terms.
	Type string `json:"type"`
	// Action - What the policy does with the match.
	Action string `json:"action"`
	// Start - Offset of the first matched character, in UTF-16 code units.
	Start float64 `json:"start"`
	// End - Offset after the last matched character, in UTF-16 code units.
	End float64 `json:"end"`
}

// AiGatewayGuardrailsTestOutput represents the ai gateway guardrails test output type.
type AiGatewayGuardrailsTestOutput struct {
	// Object - String representing the object’s type.
	Object string `json:"object"`
	// Blocked - Whether a request with this text would be rejected.
	Blocked bool `json:"blocked"`
	// Matches - Every match, in the order it appears in the text.
	Matches []AiGatewayGuardrailsTestOutputMatches `json:"matches"`
	// RedactedText - The text as the model would see it, with `redact` matches replaced by placeholders such as `[EMAIL_1]`.
	RedactedText string `json:"redacted_text"`
	// Truncated - Whether the text was too long to scan completely.
	Truncated bool `json:"truncated"`
}

// MapAiGatewayGuardrailsTestOutputFromJSON deserializes JSON data into a AiGatewayGuardrailsTestOutput.
func MapAiGatewayGuardrailsTestOutputFromJSON(data []byte) (*AiGatewayGuardrailsTestOutput, error) {
	var v AiGatewayGuardrailsTestOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayGuardrailsTestOutputToJSON serializes a AiGatewayGuardrailsTestOutput to JSON.
func MapAiGatewayGuardrailsTestOutputToJSON(v *AiGatewayGuardrailsTestOutput) ([]byte, error) {
	return json.Marshal(v)
}

// AiGatewayGuardrailsTestBodyPolicyPii - Detects personal data in prompts.
type AiGatewayGuardrailsTestBodyPolicyPii struct {
	// Input - What happens when a request contains personal data. `block` rejects it with a `guardrail_blocked` error before it reaches the model. `redact` replaces each value with a placeholder such as `[EMAIL_1]`, so the model, the cache and stored content only see the placeholder. `flag` lets the request through unchanged.
	Input string `json:"input"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Types - Kinds of personal data to look for. Omit to look for all of them.
	Types *[]string `json:"types,omitempty"`
}

// AiGatewayGuardrailsTestBodyPolicySecrets - Detects API keys and credentials of common providers, JSON web tokens and private keys in prompts.
type AiGatewayGuardrailsTestBodyPolicySecrets struct {
	// Input - What happens when a request contains a credential. `block` rejects it with a `guardrail_blocked` error before it reaches the model. `redact` replaces each credential with a `[SECRET_1]` placeholder. `flag` lets the request through unchanged.
	Input string `json:"input"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
}

// AiGatewayGuardrailsTestBodyPolicyBlockedTerms - Detects words or phrases you list in prompts.
type AiGatewayGuardrailsTestBodyPolicyBlockedTerms struct {
	// Input - What happens when a request contains a term. `block` rejects it with a `guardrail_blocked` error, which does not say which term matched. `flag` lets the request through unchanged.
	Input string `json:"input"`
	// Output - Set to `flag` to also scan model responses and record matches in the inference log. Responses are never changed. Omit to leave responses unscanned.
	Output *string `json:"output,omitempty"`
	// Terms - Words or phrases to look for, matched as whole words and ignoring case and repeated whitespace. Up to 500 terms and 50,000 bytes in total.
	Terms []string `json:"terms"`
}

// AiGatewayGuardrailsTestBodyPolicy - Checks that run on every request. Omit a check to turn it off. Matched values are never stored: inference logs only record which check matched, the kind of value and how often.
type AiGatewayGuardrailsTestBodyPolicy struct {
	// Pii - Detects personal data in prompts.
	Pii *AiGatewayGuardrailsTestBodyPolicyPii `json:"pii,omitempty"`
	// Secrets - Detects API keys and credentials of common providers, JSON web tokens and private keys in prompts.
	Secrets *AiGatewayGuardrailsTestBodyPolicySecrets `json:"secrets,omitempty"`
	// BlockedTerms - Detects words or phrases you list in prompts.
	BlockedTerms *AiGatewayGuardrailsTestBodyPolicyBlockedTerms `json:"blocked_terms,omitempty"`
}

// AiGatewayGuardrailsTestBody represents the ai gateway guardrails test body type.
type AiGatewayGuardrailsTestBody struct {
	// Text - Text to check, up to 100,000 characters.
	Text string `json:"text"`
	// Policy - Checks that run on every request. Omit a check to turn it off. Matched values are never stored: inference logs only record which check matched, the kind of value and how often.
	Policy *AiGatewayGuardrailsTestBodyPolicy `json:"policy,omitempty"`
}

// MapAiGatewayGuardrailsTestBodyFromJSON deserializes JSON data into a AiGatewayGuardrailsTestBody.
func MapAiGatewayGuardrailsTestBodyFromJSON(data []byte) (*AiGatewayGuardrailsTestBody, error) {
	var v AiGatewayGuardrailsTestBody
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapAiGatewayGuardrailsTestBodyToJSON serializes a AiGatewayGuardrailsTestBody to JSON.
func MapAiGatewayGuardrailsTestBodyToJSON(v *AiGatewayGuardrailsTestBody) ([]byte, error) {
	return json.Marshal(v)
}
