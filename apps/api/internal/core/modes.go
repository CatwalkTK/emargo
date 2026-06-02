package core

import "github.com/emargo/api/internal/models"

var CheckModes = []models.ModeInfo{
	{ID: models.ModeCustomerReview, Name: "お客様提出前チェック", Description: "顧客に出す文章として危険な表現を確認します"},
	{ID: models.ModeCEOReview, Name: "社長レビュー風チェック", Description: "経営者目線で突っ込まれそうな点を確認します"},
	{ID: models.ModeInternalReport, Name: "社内報告チェック", Description: "結論、根拠、担当、期限の明確さを確認します"},
	{ID: models.ModeContractLegal, Name: "契約・法務チェック", Description: "断定、責任範囲、保証表現などを確認します"},
	{ID: models.ModeSecurity, Name: "セキュリティチェック", Description: "個人情報、機密情報、認証情報の扱いを確認します"},
	{ID: models.ModeAIHallucination, Name: "AIハルシネーションチェック", Description: "事実っぽいが根拠不明な表現を確認します"},
	{ID: models.ModeStudentReport, Name: "学生レポートチェック", Description: "論理性、根拠、表現の自然さを確認します"},
	{ID: models.ModePatentAttorney, Name: "弁理士レビュー", Description: "新規性喪失リスク、権利範囲、知的財産表現などを確認します"},
	{ID: models.ModeTaxAccountant, Name: "税理士レビュー", Description: "税務リスク、断定表現、根拠資料、申告・経理の整合性を確認します"},
}

func IsValidMode(m models.CheckMode) bool {
	for _, mode := range CheckModes {
		if mode.ID == m {
			return true
		}
	}
	return false
}
