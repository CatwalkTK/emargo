package agents

import (
	"context"
	"time"

	"github.com/emargo/api/internal/llm"
	"github.com/emargo/api/internal/models"
	"github.com/emargo/api/internal/prompts"
)

const agentTimeout = 45 * time.Second

func RunSpecialist(
	ctx context.Context,
	client llm.Client,
	agent prompts.SpecialistAgent,
	mode models.CheckMode,
	text, memo string,
) []models.IssueInput {
	system, user := prompts.BuildSpecialistPrompt(agent, mode, text, memo)

	ctx, cancel := context.WithTimeout(ctx, agentTimeout)
	defer cancel()

	type result struct {
		out models.AgentIssuesOutput
		err error
	}
	ch := make(chan result, 1)
	go func() {
		raw, err := client.CompleteJSON(system, user, 2048)
		if err != nil {
			ch <- result{err: err}
			return
		}
		var out models.AgentIssuesOutput
		if err := llm.ParseJSON(raw, &out); err != nil {
			ch <- result{err: err}
			return
		}
		ch <- result{out: out}
	}()

	select {
	case <-ctx.Done():
		return nil
	case r := <-ch:
		if r.err != nil {
			return nil
		}
		return r.out.Issues
	}
}

func RunWriter(
	ctx context.Context,
	client llm.Client,
	mode models.CheckMode,
	text string,
	issues []models.Issue,
	memo string,
) models.WriterOutput {
	fallback := models.WriterOutput{
		Summary:     []string{"チェックは完了しましたが、修正版の生成に失敗しました"},
		RevisedText: text,
	}

	system, user := prompts.BuildWriterPrompt(mode, text, issues, memo)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	ch := make(chan models.WriterOutput, 1)
	go func() {
		raw, err := client.CompleteJSON(system, user, 4096)
		if err != nil {
			ch <- fallback
			return
		}
		var out models.WriterOutput
		if err := llm.ParseJSON(raw, &out); err != nil {
			summary := make([]string, 0)
			for i, iss := range issues {
				if i >= 5 {
					break
				}
				summary = append(summary, iss.RiskType+": "+iss.Original)
			}
			ch <- models.WriterOutput{
				Summary:     summary,
				RevisedText: text,
				FinalAdvice: "修正版の自動生成に失敗しました。指摘一覧を参考に手動で修正してください。",
			}
			return
		}
		ch <- out
	}()

	select {
	case <-ctx.Done():
		return fallback
	case out := <-ch:
		return out
	}
}
