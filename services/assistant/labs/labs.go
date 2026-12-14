// Package labs connects the assistant to the AI lab an organization chose.
package labs

import (
	"context"
	"fmt"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"charm.land/fantasy/providers/google"
	"charm.land/fantasy/providers/openai"
	"charm.land/fantasy/providers/openaicompat"
	"charm.land/fantasy/providers/openrouter"

	"app/enums"
)

// Lab is a lab's model, with the search tools the lab runs itself.
type Lab struct {
	Model     fantasy.LanguageModel
	WebSearch []fantasy.ProviderTool
	apiKey    string
}

var models = map[enums.AIProvider]string{
	enums.OpenAI:     "gpt-5.4-nano",
	enums.Anthropic:  "claude-haiku-4-5-20251001",
	enums.Gemini:     "gemini-3.1-flash-lite-preview",
	enums.DeepSeek:   "deepseek-chat",
	enums.Groq:       "openai/gpt-oss-20b",
	enums.Mistral:    "mistral-small-latest",
	enums.OpenRouter: "anthropic/claude-haiku-4.5",
	enums.XAI:        "grok-4-1-fast-reasoning",
}

var compatibleURLs = map[enums.AIProvider]string{
	enums.DeepSeek: "https://api.deepseek.com/v1",
	enums.Groq:     "https://api.groq.com/openai/v1",
	enums.Mistral:  "https://api.mistral.ai/v1",
	enums.XAI:      "https://api.x.ai/v1",
}

// Connect names every base URL, as the labs' own packages read one from the environment otherwise.
func Connect(ctx context.Context, provider enums.AIProvider, apiKey string) (Lab, error) {
	lab := Lab{apiKey: apiKey}

	connected, err := connectProvider(provider, apiKey)
	if err != nil {
		return lab, err
	}

	switch provider {
	case enums.OpenAI:
		lab.WebSearch = []fantasy.ProviderTool{openai.WebSearchTool(nil)}
	case enums.Anthropic:
		lab.WebSearch = []fantasy.ProviderTool{anthropic.WebSearchTool(nil)}
	}

	lab.Model, err = connected.LanguageModel(ctx, models[provider])

	return lab, err
}

func connectProvider(provider enums.AIProvider, apiKey string) (fantasy.Provider, error) {
	switch provider {
	case enums.OpenAI:
		return openai.New(
			openai.WithBaseURL("https://api.openai.com/v1"),
			openai.WithAPIKey(apiKey),
			openai.WithHTTPClient(transport{}),
			openai.WithUseResponsesAPI(),
			openai.WithResponsesAPIFunc(func(string) bool { return true }),
		)
	case enums.Anthropic:
		return anthropic.New(
			anthropic.WithBaseURL("https://api.anthropic.com"),
			anthropic.WithAPIKey(apiKey),
			anthropic.WithHTTPClient(transport{}),
		)
	case enums.Gemini:
		return google.New(
			google.WithBaseURL("https://generativelanguage.googleapis.com/"),
			google.WithGeminiAPIKey(apiKey),
			google.WithHTTPClient(client),
		)
	case enums.OpenRouter:
		return openrouter.New(openrouter.WithAPIKey(apiKey), openrouter.WithHTTPClient(transport{}))
	}

	url, ok := compatibleURLs[provider]
	if !ok {
		return nil, fmt.Errorf("unknown AI provider %q", provider)
	}

	return openaicompat.New(
		openaicompat.WithName(string(provider)),
		openaicompat.WithBaseURL(url),
		openaicompat.WithAPIKey(apiKey),
		openaicompat.WithHTTPClient(transport{}),
	)
}
