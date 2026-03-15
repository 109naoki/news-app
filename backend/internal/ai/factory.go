package ai

import "fmt"

func NewProvider(name, apiKey string) (Provider, error) {
	switch name {
	case "claude":
		return NewClaudeProvider(apiKey)
	case "openai":
		return NewOpenAIProvider(apiKey)
	case "gemini":
		return NewGeminiProvider(apiKey)
	default:
		return nil, fmt.Errorf("unknown AI provider: %s", name)
	}
}
