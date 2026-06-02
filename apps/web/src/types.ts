export type CheckModeId =
  | "customer_review"
  | "ceo_review"
  | "internal_report"
  | "contract_legal"
  | "security"
  | "ai_hallucination"
  | "student_report"
  | "patent_attorney"
  | "tax_accountant";

export type LlmProvider = "openai" | "claude";
export type Severity = "low" | "medium" | "high" | "critical";

export interface Issue {
  id: number;
  original: string;
  riskType: string;
  severity: Severity;
  reason: string;
  suggestion: string;
  fixedSentence?: string;
}

export interface CheckResponse {
  score: number;
  judgement: string;
  riskLevel: Severity;
  summary: string[];
  issues: Issue[];
  revisedText: string;
  notes: string[];
  provider: LlmProvider;
  meta?: { agentsRun: string[]; durationMs: number };
}

export interface ModeInfo {
  id: CheckModeId;
  name: string;
  description: string;
}
