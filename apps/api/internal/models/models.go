package models

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type CheckMode string

const (
	ModeCustomerReview  CheckMode = "customer_review"
	ModeCEOReview       CheckMode = "ceo_review"
	ModeInternalReport  CheckMode = "internal_report"
	ModeContractLegal   CheckMode = "contract_legal"
	ModeSecurity        CheckMode = "security"
	ModeAIHallucination CheckMode = "ai_hallucination"
	ModeStudentReport   CheckMode = "student_report"
	ModePatentAttorney  CheckMode = "patent_attorney"
	ModeTaxAccountant   CheckMode = "tax_accountant"
)

type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderClaude Provider = "claude"
)

type Issue struct {
	ID            int      `json:"id"`
	Original      string   `json:"original"`
	RiskType      string   `json:"riskType"`
	Severity      Severity `json:"severity"`
	Reason        string   `json:"reason"`
	Suggestion    string   `json:"suggestion"`
	FixedSentence string   `json:"fixedSentence,omitempty"`
}

type IssueInput struct {
	Original      string   `json:"original"`
	RiskType      string   `json:"riskType"`
	Severity      Severity `json:"severity"`
	Reason        string   `json:"reason"`
	Suggestion    string   `json:"suggestion"`
	FixedSentence string   `json:"fixedSentence,omitempty"`
}

type AgentIssuesOutput struct {
	Issues []IssueInput `json:"issues"`
}

type WriterOutput struct {
	Summary              []string `json:"summary"`
	RevisedText          string   `json:"revisedText"`
	ConfirmationNeeded   []string `json:"confirmationNeeded"`
	CEOComments          []string `json:"ceoComments"`
	FinalAdvice          string   `json:"finalAdvice"`
}

type CheckRequest struct {
	Mode     CheckMode `json:"mode"`
	Text     string    `json:"text"`
	Memo     string    `json:"memo,omitempty"`
	Provider Provider  `json:"provider,omitempty"`
}

type CheckMeta struct {
	AgentsRun  []string `json:"agentsRun"`
	DurationMs int64    `json:"durationMs"`
}

type CheckResponse struct {
	Score       int        `json:"score"`
	Judgement   string     `json:"judgement"`
	RiskLevel   Severity   `json:"riskLevel"`
	Summary     []string   `json:"summary"`
	Issues      []Issue    `json:"issues"`
	RevisedText string     `json:"revisedText"`
	Notes       []string   `json:"notes"`
	Provider    Provider   `json:"provider"`
	Meta        *CheckMeta `json:"meta,omitempty"`
}

type ModeInfo struct {
	ID          CheckMode `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

type ModesResponse struct {
	Modes []ModeInfo `json:"modes"`
}

type ErrorResponse struct {
	Error         string `json:"error"`
	RetryAfterSec int    `json:"retryAfterSec,omitempty"`
}
