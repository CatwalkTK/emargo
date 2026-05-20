package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/emargo/api/internal/core"
	"github.com/emargo/api/internal/middleware"
	"github.com/emargo/api/internal/models"
	"github.com/emargo/api/internal/orchestrator"
)

type API struct {
	Orch      *orchestrator.Service
	RateLimit *middleware.RateLimiter
}

func (a *API) Modes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, models.ModesResponse{Modes: core.CheckModes})
}

func (a *API) Check(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ip := middleware.ClientIP(r)
	if ok, retry := a.RateLimit.Allow(ip); !ok {
		writeJSON(w, http.StatusTooManyRequests, models.ErrorResponse{
			Error:         "利用回数が多いため、しばらくしてからお試しください",
			RetryAfterSec: retry,
		})
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "リクエスト形式が不正です"})
		return
	}

	var req models.CheckRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: "リクエスト形式が不正です"})
		return
	}

	if err := orchestrator.ValidateRequest(&req); err != nil {
		msg := "入力内容を確認してください"
		switch err.Error() {
		case "empty text":
			msg = "チェックしたい文章を入力してください"
		case "text too long":
			msg = "文章が長すぎます。短く分けてチェックしてください"
		case "invalid mode":
			msg = "チェックモードを選択してください"
		}
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: msg})
		return
	}

	resp, err := a.Orch.RunCheck(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, orchestrator.ErrTimeout):
			writeJSON(w, http.StatusGatewayTimeout, models.ErrorResponse{
				Error: "処理に時間がかかっています。文章を短くして再実行してください",
			})
		case errors.Is(err, orchestrator.ErrLLMConfig):
			writeJSON(w, http.StatusServiceUnavailable, models.ErrorResponse{
				Error: "LLMの設定が不足しています。管理者に連絡してください",
			})
		default:
			writeJSON(w, http.StatusBadGateway, models.ErrorResponse{
				Error: "ただいまチェックに失敗しました。時間をおいて再実行してください",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
