package enums

import "slices"

// AIProvider is a lab that runs the assistant with nothing but an API key.
type AIProvider string

const (
	OpenAI     AIProvider = "openai"
	Anthropic  AIProvider = "anthropic"
	Gemini     AIProvider = "gemini"
	DeepSeek   AIProvider = "deepseek"
	Groq       AIProvider = "groq"
	Mistral    AIProvider = "mistral"
	OpenRouter AIProvider = "openrouter"
	XAI        AIProvider = "xai"
)

var AIProviders = []AIProvider{OpenAI, Anthropic, Gemini, DeepSeek, Groq, Mistral, OpenRouter, XAI}

func (provider AIProvider) IsKnown() bool {
	return slices.Contains(AIProviders, provider)
}
