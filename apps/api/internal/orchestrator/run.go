package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/emargo/api/internal/agents"
	"github.com/emargo/api/internal/core"
	"github.com/emargo/api/internal/llm"
	"github.com/emargo/api/internal/models"
	"github.com/emargo/api/internal/prompts"
)

const globalTimeout = 110 * time.Second

var (
	ErrTimeout   = errors.New("TIMEOUT")
	ErrLLMConfig = errors.New("LLM_CONFIG")
)

type Service struct {
	LLM llm.Config
}

func (s *Service) RunCheck(ctx context.Context, req models.CheckRequest) (*models.CheckResponse, error) {
	started := time.Now()
	provider := llm.ResolveProvider(req.Provider, s.LLM.Provider)

	client, err := llm.NewClient(s.LLM, provider)
	if err != nil {
		if strings.Contains(err.Error(), "API_KEY") {
			return nil, ErrLLMConfig
		}
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, globalTimeout)
	defer cancel()

	type checkResult struct {
		resp *models.CheckResponse
		err  error
	}
	ch := make(chan checkResult, 1)

	go func() {
		resp, err := s.run(ctx, client, req, provider, started)
		ch <- checkResult{resp, err}
	}()

	select {
	case <-ctx.Done():
		return nil, ErrTimeout
	case r := <-ch:
		if r.err != nil {
			if errors.Is(r.err, context.DeadlineExceeded) {
				return nil, ErrTimeout
			}
			msg := r.err.Error()
			if strings.Contains(msg, "API_KEY") {
				return nil, ErrLLMConfig
			}
			return nil, r.err
		}
		return r.resp, nil
	}
}

func (s *Service) run(
	ctx context.Context,
	client llm.Client,
	req models.CheckRequest,
	provider models.Provider,
	started time.Time,
) (*models.CheckResponse, error) {
	agentList := prompts.AgentsForMode(req.Mode)
	regexIssues := core.ScanSecurityPatterns(req.Text)

	var batches [][]models.IssueInput
	var mu sync.Mutex
	var wg sync.WaitGroup

	batches = append(batches, regexIssues)

	for _, agent := range agentList {
		wg.Add(1)
		go func(a prompts.SpecialistAgent) {
			defer wg.Done()
			issues := agents.RunSpecialist(ctx, client, a, req.Mode, req.Text, req.Memo)
			mu.Lock()
			batches = append(batches, issues)
			mu.Unlock()
		}(agent)
	}
	wg.Wait()

	merged := core.MergeIssues(batches)
	issueList := core.AssignIssueIDs(merged)
	score := core.CalculateScore(issueList, req.Mode)

	writer := agents.RunWriter(ctx, client, req.Mode, req.Text, issueList, req.Memo)

	notes := append([]string{}, writer.ConfirmationNeeded...)
	for _, c := range writer.CEOComments {
		notes = append(notes, "【社長目線】"+c)
	}
	if writer.FinalAdvice != "" {
		notes = append(notes, writer.FinalAdvice)
	}

	summary := writer.Summary
	if len(summary) == 0 {
		for i, iss := range issueList {
			if i >= 3 {
				break
			}
			summary = append(summary, iss.Reason)
		}
	}

	agentIDs := prompts.AgentIDs(req.Mode)
	return &models.CheckResponse{
		Score:       score.Score,
		Judgement:   score.Judgement,
		RiskLevel:   score.RiskLevel,
		Summary:     summary,
		Issues:      issueList,
		RevisedText: writer.RevisedText,
		Notes:       notes,
		Provider:    provider,
		Meta: &models.CheckMeta{
			AgentsRun:  agentIDs,
			DurationMs: time.Since(started).Milliseconds(),
		},
	}, nil
}

func ValidateRequest(req *models.CheckRequest) error {
	if !core.IsValidMode(req.Mode) {
		return fmt.Errorf("invalid mode")
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return fmt.Errorf("empty text")
	}
	if utf8.RuneCountInString(req.Text) > 10000 {
		return fmt.Errorf("text too long")
	}
	if utf8.RuneCountInString(req.Memo) > 2000 {
		return fmt.Errorf("memo too long")
	}
	if req.Provider != "" && req.Provider != models.ProviderOpenAI && req.Provider != models.ProviderClaude {
		return fmt.Errorf("invalid provider")
	}
	return nil
}
