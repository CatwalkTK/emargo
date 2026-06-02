package main

import (
	"log"
	"net/http"
	"os"

	"github.com/emargo/api/internal/envfile"
	"github.com/emargo/api/internal/handlers"
	"github.com/emargo/api/internal/llm"
	"github.com/emargo/api/internal/middleware"
	"github.com/emargo/api/internal/orchestrator"
)

func main() {
	envfile.Load(".env")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	api := &handlers.API{
		Orch:      &orchestrator.Service{LLM: llm.ConfigFromEnv()},
		RateLimit: middleware.NewRateLimiter(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.Health)
	mux.HandleFunc("GET /api/modes", api.Modes)
	mux.HandleFunc("POST /api/check", api.Check)

	handler := middleware.CORS(mux)

	log.Printf("emargo api listening on :%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}
