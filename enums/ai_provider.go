package enums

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
