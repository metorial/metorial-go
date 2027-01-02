package securityreview

import (
	"encoding/json"
	"time"
)

// SkillsSecurityReviewRequestOutputCurrentRevisionFiles - What the review covered
type SkillsSecurityReviewRequestOutputCurrentRevisionFiles struct {
	// Total - Files in the reviewed version
	Total float64 `json:"total"`
	// Analyzed - Text files whose content was analysed
	Analyzed float64 `json:"analyzed"`
	// Kinds - File count per detected type. Binary files are classified by their signature only and never opened
	Kinds map[string]float64 `json:"kinds"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionScoresFindingCounts represents the skills security review request output current revision scores finding counts type.
type SkillsSecurityReviewRequestOutputCurrentRevisionScoresFindingCounts struct {
	// Info - Informational findings
	Info float64 `json:"info"`
	// Low - Low severity findings
	Low float64 `json:"low"`
	// Medium - Medium severity findings
	Medium float64 `json:"medium"`
	// High - High severity findings
	High float64 `json:"high"`
	// Critical - Critical findings
	Critical float64 `json:"critical"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionScores - Computed scores; null until the review has an assessment
type SkillsSecurityReviewRequestOutputCurrentRevisionScores struct {
	// SecurityScore - How trustworthy and well-built the skill is, from 0 to 100
	SecurityScore float64 `json:"security_score"`
	// Band - Label for the security score range
	Band     string `json:"band"`
	Exposure string `json:"exposure"`
	// Risk - Overall risk of using the skill, combining security and exposure
	Risk string `json:"risk"`
	// Confidence - How much of the skill the reviewer could verify
	Confidence string `json:"confidence"`
	// LethalTrifecta - Whether the skill combines access to private data or credentials with sending data out
	LethalTrifecta bool `json:"lethal_trifecta"`
	// Headline - Two-part headline: the verdict and the main reason
	Headline      []string                                                            `json:"headline"`
	FindingCounts SkillsSecurityReviewRequestOutputCurrentRevisionScoresFindingCounts `json:"finding_counts"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportSummary represents the skills security review request output current revision report summary type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportSummary struct {
	// Text - Plain-language summary of the skill
	Text string `json:"text"`
	// TrustNote - Why the skill can or cannot be trusted
	TrustNote string `json:"trust_note"`
	// ExposureNote - What the skill could make an agent do
	ExposureNote string `json:"exposure_note"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportProvenance represents the skills security review request output current revision report provenance type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportProvenance struct {
	// Class - Where the skill came from
	Class string `json:"class"`
	// Body - Explanation of the provenance
	Body string `json:"body"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviorsEvidence represents the skills security review request output current revision report behaviors evidence type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviorsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviors represents the skills security review request output current revision report behaviors type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviors struct {
	// Tag - What the skill makes an agent do
	Tag string `json:"tag"`
	// Body - How the skill does it
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviorsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengthsEvidence represents the skills security review request output current revision report implementation strengths evidence type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengthsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengths represents the skills security review request output current revision report implementation strengths type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengths struct {
	// Title - Short title of the observation
	Title string `json:"title"`
	// Body - Explanation of the observation
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengthsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknessesEvidence represents the skills security review request output current revision report implementation weaknesses evidence type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknessesEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknesses represents the skills security review request output current revision report implementation weaknesses type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknesses struct {
	// Title - Short title of the observation
	Title string `json:"title"`
	// Body - Explanation of the observation
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknessesEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementation represents the skills security review request output current revision report implementation type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementation struct {
	Strengths  []SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationStrengths  `json:"strengths"`
	Weaknesses []SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementationWeaknesses `json:"weaknesses"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportResolvedFindings represents the skills security review request output current revision report resolved findings type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportResolvedFindings struct {
	// Key - Key of a finding from the previous revision
	Key string `json:"key"`
	// Reason - Why it no longer applies
	Reason string `json:"reason"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportChanges represents the skills security review request output current revision report changes type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportChanges struct {
	// Body - What changed since the previous revision
	Body string `json:"body"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReportMethod represents the skills security review request output current revision report method type.
type SkillsSecurityReviewRequestOutputCurrentRevisionReportMethod struct {
	// Included - What the review covered
	Included []string `json:"included"`
	// OutOfScope - What the review did not cover
	OutOfScope []string `json:"out_of_scope"`
	// Limitations - Known gaps in the review
	Limitations []string `json:"limitations"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionReport - Report sections; sections that are not written yet are null
type SkillsSecurityReviewRequestOutputCurrentRevisionReport struct {
	Summary    *SkillsSecurityReviewRequestOutputCurrentRevisionReportSummary    `json:"summary,omitempty"`
	Provenance *SkillsSecurityReviewRequestOutputCurrentRevisionReportProvenance `json:"provenance,omitempty"`
	// Behaviors - Capabilities the skill exercises
	Behaviors        []SkillsSecurityReviewRequestOutputCurrentRevisionReportBehaviors        `json:"behaviors"`
	Implementation   *SkillsSecurityReviewRequestOutputCurrentRevisionReportImplementation    `json:"implementation,omitempty"`
	ResolvedFindings []SkillsSecurityReviewRequestOutputCurrentRevisionReportResolvedFindings `json:"resolved_findings"`
	Changes          *SkillsSecurityReviewRequestOutputCurrentRevisionReportChanges           `json:"changes,omitempty"`
	Method           *SkillsSecurityReviewRequestOutputCurrentRevisionReportMethod            `json:"method,omitempty"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionFindingsEvidence represents the skills security review request output current revision findings evidence type.
type SkillsSecurityReviewRequestOutputCurrentRevisionFindingsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputCurrentRevisionFindings represents the skills security review request output current revision findings type.
type SkillsSecurityReviewRequestOutputCurrentRevisionFindings struct {
	// Key - Stable key of the finding across revisions
	Key string `json:"key"`
	// Kind - Security issues lower the score, capabilities describe dangerous operations, positives are good practice
	Kind string `json:"kind"`
	// Category - Finding category
	Category string `json:"category"`
	Severity string `json:"severity"`
	// Change - How the finding relates to the previous revision
	Change string `json:"change"`
	// Title - Short title
	Title string `json:"title"`
	// Body - Explanation
	Body string `json:"body"`
	// Recommendation - Suggested fix
	Recommendation *string `json:"recommendation,omitempty"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputCurrentRevisionFindingsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputCurrentRevision represents the skills security review request output current revision type.
type SkillsSecurityReviewRequestOutputCurrentRevision struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - Unique identifier of the revision
	Id string `json:"id"`
	// SecurityReviewId - The security review this revision belongs to
	SecurityReviewId string `json:"security_review_id"`
	// SkillVersionId - The skill version that was reviewed
	SkillVersionId *string `json:"skill_version_id,omitempty"`
	// Number - Sequential revision number within the review
	Number float64 `json:"number"`
	// Status - Lifecycle state; `completed_with_gaps` means some files could not be checked
	Status string `json:"status"`
	// Stage - Current stage while the revision is running
	Stage *string `json:"stage,omitempty"`
	// BlockReason - Why the AI review could not run, when only automated checks ran
	BlockReason *string `json:"block_reason,omitempty"`
	// AiGenerated - Whether an AI reviewer read the skill. Otherwise only automated pattern and file-type checks ran
	AiGenerated bool `json:"ai_generated"`
	// Trigger - What caused this revision to be created
	Trigger string `json:"trigger"`
	// Files - What the review covered
	Files *SkillsSecurityReviewRequestOutputCurrentRevisionFiles `json:"files,omitempty"`
	// Scores - Computed scores; null until the review has an assessment
	Scores *SkillsSecurityReviewRequestOutputCurrentRevisionScores `json:"scores,omitempty"`
	// Report - Report sections; sections that are not written yet are null
	Report   SkillsSecurityReviewRequestOutputCurrentRevisionReport     `json:"report"`
	Findings []SkillsSecurityReviewRequestOutputCurrentRevisionFindings `json:"findings"`
	// StartedAt - When the review started running
	StartedAt *time.Time `json:"started_at,omitempty"`
	// CompletedAt - When the review finished
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// CreatedAt - When the revision was created
	CreatedAt time.Time `json:"created_at"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionFiles - What the review covered
type SkillsSecurityReviewRequestOutputInProgressRevisionFiles struct {
	// Total - Files in the reviewed version
	Total float64 `json:"total"`
	// Analyzed - Text files whose content was analysed
	Analyzed float64 `json:"analyzed"`
	// Kinds - File count per detected type. Binary files are classified by their signature only and never opened
	Kinds map[string]float64 `json:"kinds"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionScoresFindingCounts represents the skills security review request output in progress revision scores finding counts type.
type SkillsSecurityReviewRequestOutputInProgressRevisionScoresFindingCounts struct {
	// Info - Informational findings
	Info float64 `json:"info"`
	// Low - Low severity findings
	Low float64 `json:"low"`
	// Medium - Medium severity findings
	Medium float64 `json:"medium"`
	// High - High severity findings
	High float64 `json:"high"`
	// Critical - Critical findings
	Critical float64 `json:"critical"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionScores - Computed scores; null until the review has an assessment
type SkillsSecurityReviewRequestOutputInProgressRevisionScores struct {
	// SecurityScore - How trustworthy and well-built the skill is, from 0 to 100
	SecurityScore float64 `json:"security_score"`
	// Band - Label for the security score range
	Band     string `json:"band"`
	Exposure string `json:"exposure"`
	// Risk - Overall risk of using the skill, combining security and exposure
	Risk string `json:"risk"`
	// Confidence - How much of the skill the reviewer could verify
	Confidence string `json:"confidence"`
	// LethalTrifecta - Whether the skill combines access to private data or credentials with sending data out
	LethalTrifecta bool `json:"lethal_trifecta"`
	// Headline - Two-part headline: the verdict and the main reason
	Headline      []string                                                               `json:"headline"`
	FindingCounts SkillsSecurityReviewRequestOutputInProgressRevisionScoresFindingCounts `json:"finding_counts"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportSummary represents the skills security review request output in progress revision report summary type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportSummary struct {
	// Text - Plain-language summary of the skill
	Text string `json:"text"`
	// TrustNote - Why the skill can or cannot be trusted
	TrustNote string `json:"trust_note"`
	// ExposureNote - What the skill could make an agent do
	ExposureNote string `json:"exposure_note"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportProvenance represents the skills security review request output in progress revision report provenance type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportProvenance struct {
	// Class - Where the skill came from
	Class string `json:"class"`
	// Body - Explanation of the provenance
	Body string `json:"body"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviorsEvidence represents the skills security review request output in progress revision report behaviors evidence type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviorsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviors represents the skills security review request output in progress revision report behaviors type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviors struct {
	// Tag - What the skill makes an agent do
	Tag string `json:"tag"`
	// Body - How the skill does it
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviorsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengthsEvidence represents the skills security review request output in progress revision report implementation strengths evidence type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengthsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengths represents the skills security review request output in progress revision report implementation strengths type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengths struct {
	// Title - Short title of the observation
	Title string `json:"title"`
	// Body - Explanation of the observation
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengthsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknessesEvidence represents the skills security review request output in progress revision report implementation weaknesses evidence type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknessesEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknesses represents the skills security review request output in progress revision report implementation weaknesses type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknesses struct {
	// Title - Short title of the observation
	Title string `json:"title"`
	// Body - Explanation of the observation
	Body string `json:"body"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknessesEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementation represents the skills security review request output in progress revision report implementation type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementation struct {
	Strengths  []SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationStrengths  `json:"strengths"`
	Weaknesses []SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementationWeaknesses `json:"weaknesses"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportResolvedFindings represents the skills security review request output in progress revision report resolved findings type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportResolvedFindings struct {
	// Key - Key of a finding from the previous revision
	Key string `json:"key"`
	// Reason - Why it no longer applies
	Reason string `json:"reason"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportChanges represents the skills security review request output in progress revision report changes type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportChanges struct {
	// Body - What changed since the previous revision
	Body string `json:"body"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReportMethod represents the skills security review request output in progress revision report method type.
type SkillsSecurityReviewRequestOutputInProgressRevisionReportMethod struct {
	// Included - What the review covered
	Included []string `json:"included"`
	// OutOfScope - What the review did not cover
	OutOfScope []string `json:"out_of_scope"`
	// Limitations - Known gaps in the review
	Limitations []string `json:"limitations"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionReport - Report sections; sections that are not written yet are null
type SkillsSecurityReviewRequestOutputInProgressRevisionReport struct {
	Summary    *SkillsSecurityReviewRequestOutputInProgressRevisionReportSummary    `json:"summary,omitempty"`
	Provenance *SkillsSecurityReviewRequestOutputInProgressRevisionReportProvenance `json:"provenance,omitempty"`
	// Behaviors - Capabilities the skill exercises
	Behaviors        []SkillsSecurityReviewRequestOutputInProgressRevisionReportBehaviors        `json:"behaviors"`
	Implementation   *SkillsSecurityReviewRequestOutputInProgressRevisionReportImplementation    `json:"implementation,omitempty"`
	ResolvedFindings []SkillsSecurityReviewRequestOutputInProgressRevisionReportResolvedFindings `json:"resolved_findings"`
	Changes          *SkillsSecurityReviewRequestOutputInProgressRevisionReportChanges           `json:"changes,omitempty"`
	Method           *SkillsSecurityReviewRequestOutputInProgressRevisionReportMethod            `json:"method,omitempty"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionFindingsEvidence represents the skills security review request output in progress revision findings evidence type.
type SkillsSecurityReviewRequestOutputInProgressRevisionFindingsEvidence struct {
	Type string `json:"type"`
	// Path - Path of the file within the skill
	Path string `json:"path"`
	// Lines - Start and end line of the cited range
	Lines *[]float64 `json:"lines,omitempty"`
}

// SkillsSecurityReviewRequestOutputInProgressRevisionFindings represents the skills security review request output in progress revision findings type.
type SkillsSecurityReviewRequestOutputInProgressRevisionFindings struct {
	// Key - Stable key of the finding across revisions
	Key string `json:"key"`
	// Kind - Security issues lower the score, capabilities describe dangerous operations, positives are good practice
	Kind string `json:"kind"`
	// Category - Finding category
	Category string `json:"category"`
	Severity string `json:"severity"`
	// Change - How the finding relates to the previous revision
	Change string `json:"change"`
	// Title - Short title
	Title string `json:"title"`
	// Body - Explanation
	Body string `json:"body"`
	// Recommendation - Suggested fix
	Recommendation *string `json:"recommendation,omitempty"`
	// Evidence - Files of the skill the statement is based on
	Evidence []SkillsSecurityReviewRequestOutputInProgressRevisionFindingsEvidence `json:"evidence"`
}

// SkillsSecurityReviewRequestOutputInProgressRevision represents the skills security review request output in progress revision type.
type SkillsSecurityReviewRequestOutputInProgressRevision struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - Unique identifier of the revision
	Id string `json:"id"`
	// SecurityReviewId - The security review this revision belongs to
	SecurityReviewId string `json:"security_review_id"`
	// SkillVersionId - The skill version that was reviewed
	SkillVersionId *string `json:"skill_version_id,omitempty"`
	// Number - Sequential revision number within the review
	Number float64 `json:"number"`
	// Status - Lifecycle state; `completed_with_gaps` means some files could not be checked
	Status string `json:"status"`
	// Stage - Current stage while the revision is running
	Stage *string `json:"stage,omitempty"`
	// BlockReason - Why the AI review could not run, when only automated checks ran
	BlockReason *string `json:"block_reason,omitempty"`
	// AiGenerated - Whether an AI reviewer read the skill. Otherwise only automated pattern and file-type checks ran
	AiGenerated bool `json:"ai_generated"`
	// Trigger - What caused this revision to be created
	Trigger string `json:"trigger"`
	// Files - What the review covered
	Files *SkillsSecurityReviewRequestOutputInProgressRevisionFiles `json:"files,omitempty"`
	// Scores - Computed scores; null until the review has an assessment
	Scores *SkillsSecurityReviewRequestOutputInProgressRevisionScores `json:"scores,omitempty"`
	// Report - Report sections; sections that are not written yet are null
	Report   SkillsSecurityReviewRequestOutputInProgressRevisionReport     `json:"report"`
	Findings []SkillsSecurityReviewRequestOutputInProgressRevisionFindings `json:"findings"`
	// StartedAt - When the review started running
	StartedAt *time.Time `json:"started_at,omitempty"`
	// CompletedAt - When the review finished
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// CreatedAt - When the revision was created
	CreatedAt time.Time `json:"created_at"`
}

// SkillsSecurityReviewRequestOutput represents the skills security review request output type.
type SkillsSecurityReviewRequestOutput struct {
	// Object - String representing the object's type
	Object string `json:"object"`
	// Id - Unique identifier of the security review
	Id string `json:"id"`
	// SkillId - The reviewed skill
	SkillId *string `json:"skill_id,omitempty"`
	// Verdict - `pending` means the review, or the AI part of it, has not finished yet; `dismissed` means a member stopped reviewing this skill
	Verdict string `json:"verdict"`
	// DismissedAt - When the review was dismissed; null while it is active
	DismissedAt        *time.Time                                           `json:"dismissed_at,omitempty"`
	CurrentRevision    *SkillsSecurityReviewRequestOutputCurrentRevision    `json:"current_revision,omitempty"`
	InProgressRevision *SkillsSecurityReviewRequestOutputInProgressRevision `json:"in_progress_revision,omitempty"`
	// CreatedAt - When the review was created
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt - When the review was last updated
	UpdatedAt time.Time `json:"updated_at"`
}

// MapSkillsSecurityReviewRequestOutputFromJSON deserializes JSON data into a SkillsSecurityReviewRequestOutput.
func MapSkillsSecurityReviewRequestOutputFromJSON(data []byte) (*SkillsSecurityReviewRequestOutput, error) {
	var v SkillsSecurityReviewRequestOutput
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// MapSkillsSecurityReviewRequestOutputToJSON serializes a SkillsSecurityReviewRequestOutput to JSON.
func MapSkillsSecurityReviewRequestOutputToJSON(v *SkillsSecurityReviewRequestOutput) ([]byte, error) {
	return json.Marshal(v)
}
