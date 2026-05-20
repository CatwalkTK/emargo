package llm

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/emargo/api/internal/models"
)

type Client interface {
	Provider() models.Provider
	CompleteJSON(system, user string, maxTokens int) ([]byte, error)
}

type Config struct {
	Provider       models.Provider
	OpenAIKey      string
	AnthropicKey   string
	OpenAIModel    string
	AnthropicModel string
}

func ConfigFromEnv() Config {
	provider := models.Provider(os.Getenv("LLM_PROVIDER"))
	if provider != models.ProviderOpenAI && provider != models.ProviderClaude {
		provider = models.ProviderOpenAI
	}
	return Config{
		Provider:       provider,
		OpenAIKey:      os.Getenv("OPENAI_API_KEY"),
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		OpenAIModel:    envOr("OPENAI_MODEL", "gpt-4o-mini"),
		AnthropicModel: envOr("ANTHROPIC_MODEL", "claude-3-5-haiku-latest"),
	}
}

func NewClient(cfg Config, provider models.Provider) (Client, error) {
	if provider == "" {
		provider = cfg.Provider
	}
	switch provider {
	case models.ProviderOpenAI:
		if cfg.OpenAIKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is required")
		}
		return &openAIClient{key: cfg.OpenAIKey, model: cfg.OpenAIModel}, nil
	case models.ProviderClaude:
		if cfg.AnthropicKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY is required")
		}
		return &claudeClient{key: cfg.AnthropicKey, model: cfg.AnthropicModel}, nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}

func ResolveProvider(requested, defaultProvider models.Provider) models.Provider {
	if requested == models.ProviderOpenAI || requested == models.ProviderClaude {
		return requested
	}
	if defaultProvider == models.ProviderOpenAI || defaultProvider == models.ProviderClaude {
		return defaultProvider
	}
	return models.ProviderOpenAI
}

func ExtractJSON(text string) []byte {
	fence := regexp.MustCompile("(?s)```(?:json)?\\s*([\\s\\S]*?)```")
	if m := fence.FindStringSubmatch(text); len(m) > 1 {
		return []byte(strings.TrimSpace(m[1]))
	}
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		return []byte(text[start : end+1])
	}
	return []byte(strings.TrimSpace(text))
}

func ParseJSON[T any](raw []byte, dest *T) error {
	return json.Unmarshal(ExtractJSON(string(raw)), dest)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
