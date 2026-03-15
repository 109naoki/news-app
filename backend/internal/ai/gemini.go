package ai

import (
	"context"
	"fmt"
)

type GeminiProvider struct {
	apiKey string
}

func NewGeminiProvider(apiKey string) (*GeminiProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("gemini API key is required")
	}
	return &GeminiProvider{apiKey: apiKey}, nil
}

func (g *GeminiProvider) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	// TODO: Implement Gemini web search
	return &SearchResponse{
		Query:   fmt.Sprintf("latest %s news", req.Genre),
		Results: []SearchResult{},
	}, nil
}

func (g *GeminiProvider) Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error) {
	// TODO: Implement Gemini API call for summarization
	return &SummarizeResponse{
		Title:    fmt.Sprintf("%s News Digest", req.Genre),
		Summary:  "TODO: implement summarization",
		Provider: "gemini",
		Model:    "gemini-2.0-flash",
	}, nil
}

func (g *GeminiProvider) Name() string {
	return "gemini"
}
