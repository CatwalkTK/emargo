package core

import (
	"regexp"

	"github.com/emargo/api/internal/models"
)

type secPattern struct {
	re         *regexp.Regexp
	riskType   string
	severity   models.Severity
	reason     string
	suggestion string
}

var securityPatterns = []secPattern{
	{regexp.MustCompile(`\b\d{2,4}-\d{2,4}-\d{4}\b`), "個人情報・機密情報", models.SeverityCritical,
		"電話番号らしき文字列が含まれています", "電話番号は削除するか、マスクしてください"},
	{regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`), "個人情報・機密情報", models.SeverityCritical,
		"メールアドレスが含まれています", "メールアドレスは削除するか、仮名に置き換えてください"},
	{regexp.MustCompile(`\b(sk-[a-zA-Z0-9]{20,}|AKIA[0-9A-Z]{16})\b`), "セキュリティ", models.SeverityCritical,
		"APIキーらしき文字列が含まれています", "認証情報は本文から削除し、別途安全な経路で共有してください"},
	{regexp.MustCompile(`(?i)(?:password|passwd|パスワード)\s*[:=]\s*\S+`), "セキュリティ", models.SeverityCritical,
		"パスワードらしき記述が含まれています", "パスワードは本文に記載しないでください"},
}

func ScanSecurityPatterns(text string) []models.IssueInput {
	var found []models.IssueInput
	seen := make(map[string]struct{})

	for _, p := range securityPatterns {
		m := p.re.FindString(text)
		if m == "" {
			continue
		}
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		found = append(found, models.IssueInput{
			Original:   m,
			RiskType:   p.riskType,
			Severity:   p.severity,
			Reason:     p.reason,
			Suggestion: p.suggestion,
		})
	}
	return found
}
