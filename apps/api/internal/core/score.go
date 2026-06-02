package core

import (
	"strings"

	"github.com/emargo/api/internal/models"
)

var severityRank = map[models.Severity]int{
	models.SeverityLow: 1, models.SeverityMedium: 2,
	models.SeverityHigh: 3, models.SeverityCritical: 4,
}

type ScoreResult struct {
	Score     int
	Judgement string
	RiskLevel models.Severity
}

func CalculateScore(issues []models.Issue, mode models.CheckMode) ScoreResult {
	score := 100
	maxSeverity := models.SeverityLow

	for _, issue := range issues {
		score -= deductionFor(issue.RiskType, issue.Severity)
		if severityRank[issue.Severity] > severityRank[maxSeverity] {
			maxSeverity = issue.Severity
		}
	}

	critical, high := 0, 0
	for _, i := range issues {
		if i.Severity == models.SeverityCritical {
			critical++
		}
		if i.Severity == models.SeverityHigh {
			high++
		}
	}
	if critical >= 1 {
		score = min(score, 59)
	}
	if high >= 3 {
		score = min(score, 74)
	}

	if mode == models.ModeContractLegal {
		legalHigh := 0
		for _, i := range issues {
			if i.Severity == models.SeverityHigh &&
				(strings.Contains(i.RiskType, "法務") || strings.Contains(i.RiskType, "保証")) {
				legalHigh++
			}
		}
		if legalHigh >= 1 {
			score = min(score, 69)
		}
	}

	if mode == models.ModePatentAttorney {
		for _, i := range issues {
			if severityRank[i.Severity] >= severityRank[models.SeverityHigh] &&
				(strings.Contains(i.RiskType, "新規性") || strings.Contains(i.RiskType, "知財")) {
				score = min(score, 64)
				break
			}
		}
	}

	if mode == models.ModeTaxAccountant {
		for _, i := range issues {
			if severityRank[i.Severity] >= severityRank[models.SeverityHigh] &&
				(strings.Contains(i.RiskType, "税務") || strings.Contains(i.RiskType, "申告")) {
				score = min(score, 69)
				break
			}
		}
	}

	if mode == models.ModeCEOReview || mode == models.ModeInternalReport {
		execGaps := 0
		keys := []string{"結論", "担当", "期限", "数字", "費用対効果"}
		for _, i := range issues {
			for _, k := range keys {
				if strings.Contains(i.RiskType, k) {
					execGaps++
					break
				}
			}
		}
		if execGaps >= 2 {
			score = min(score, 74)
		}
	}

	for _, i := range issues {
		if i.Severity == models.SeverityCritical &&
			(strings.Contains(i.RiskType, "個人情報") || strings.Contains(i.RiskType, "機密")) {
			score = min(score, 59)
			break
		}
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	judgement := "提出非推奨"
	switch {
	case score >= 90:
		judgement = "提出可能"
	case score >= 75:
		judgement = "軽微修正後に提出可能"
	case score >= 60:
		judgement = "要修正"
	}

	return ScoreResult{Score: score, Judgement: judgement, RiskLevel: maxSeverity}
}

func deductionFor(riskType string, severity models.Severity) int {
	rules := []struct {
		key string
		val map[models.Severity]int
	}{
		{"個人情報・機密情報", map[models.Severity]int{models.SeverityCritical: 30}},
		{"法務", map[models.Severity]int{models.SeverityHigh: 20}},
		{"新規性喪失", map[models.Severity]int{models.SeverityCritical: 30, models.SeverityHigh: 20}},
		{"知財リスク", map[models.Severity]int{models.SeverityHigh: 18}},
		{"税務リスク", map[models.Severity]int{models.SeverityHigh: 18}},
		{"税務断定", map[models.Severity]int{models.SeverityHigh: 15}},
		{"根拠不明", map[models.Severity]int{models.SeverityHigh: 15}},
		{"断定表現", map[models.Severity]int{models.SeverityMedium: 10}},
		{"曖昧表現", map[models.Severity]int{models.SeverityMedium: 8}},
		{"AI臭さ", map[models.Severity]int{models.SeverityLow: 5}},
	}
	defaults := map[models.Severity]int{
		models.SeverityLow: 3, models.SeverityMedium: 8,
		models.SeverityHigh: 15, models.SeverityCritical: 25,
	}
	for _, r := range rules {
		if strings.Contains(riskType, r.key) {
			if v, ok := r.val[severity]; ok {
				return v
			}
		}
	}
	if v, ok := defaults[severity]; ok {
		return v
	}
	return 5
}
