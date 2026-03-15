package ai

import (
	"context"
	"fmt"
)

type OpenAIProvider struct {
	apiKey string
}

func NewOpenAIProvider(apiKey string) (*OpenAIProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("openai API key is required")
	}
	return &OpenAIProvider{apiKey: apiKey}, nil
}

func (o *OpenAIProvider) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	// TODO: Implement OpenAI web search via function calling
	return &SearchResponse{
		Query:   fmt.Sprintf("latest %s news", req.Genre),
		Results: []SearchResult{},
	}, nil
}

func (o *OpenAIProvider) Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error) {
	// TODO: Implement OpenAI API call for summarization
	return &SummarizeResponse{
		Title:    fmt.Sprintf("%s News Digest", req.Genre),
		Summary:  "TODO: implement summarization",
		Provider: "openai",
		Model:    "gpt-4o",
	}, nil
}

func (o *OpenAIProvider) Name() string {
	return "openai"
}
