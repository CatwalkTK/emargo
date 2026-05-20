package core

import (
	"strings"

	"github.com/emargo/api/internal/models"
)

func MergeIssues(batches [][]models.IssueInput) []models.IssueInput {
	type key struct {
		original string
	}
	merged := make(map[string]*models.IssueInput)

	for _, batch := range batches {
		for _, issue := range batch {
			k := issue.Original
			existing, ok := merged[k]
			if !ok {
				copy := issue
				merged[k] = &copy
				continue
			}
			if severityRank[issue.Severity] > severityRank[existing.Severity] {
				existing.Severity = issue.Severity
			}
			if !strings.Contains(existing.RiskType, issue.RiskType) {
				existing.RiskType = existing.RiskType + " / " + issue.RiskType
			}
			if len(issue.Reason) > len(existing.Reason) {
				existing.Reason = issue.Reason
			}
			if issue.Suggestion != "" {
				existing.Suggestion = issue.Suggestion
			}
			if issue.FixedSentence != "" {
				existing.FixedSentence = issue.FixedSentence
			}
		}
	}

	out := make([]models.IssueInput, 0, len(merged))
	for _, v := range merged {
		out = append(out, *v)
	}
	return out
}

func AssignIssueIDs(inputs []models.IssueInput) []models.Issue {
	issues := make([]models.Issue, len(inputs))
	for i, in := range inputs {
		issues[i] = models.Issue{
			ID:            i + 1,
			Original:      in.Original,
			RiskType:      in.RiskType,
			Severity:      in.Severity,
			Reason:        in.Reason,
			Suggestion:    in.Suggestion,
			FixedSentence: in.FixedSentence,
		}
	}
	return issues
}
