package ai

import (
	"context"
	"fmt"
)

type ClaudeProvider struct {
	apiKey string
}

func NewClaudeProvider(apiKey string) (*ClaudeProvider, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("claude API key is required")
	}
	return &ClaudeProvider{apiKey: apiKey}, nil
}

func (c *ClaudeProvider) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	// TODO: Implement Claude web search via tool_use
	return &SearchResponse{
		Query:   fmt.Sprintf("latest %s news", req.Genre),
		Results: []SearchResult{},
	}, nil
}

func (c *ClaudeProvider) Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error) {
	// TODO: Implement Claude API call for summarization
	return &SummarizeResponse{
		Title:    fmt.Sprintf("%s News Digest", req.Genre),
		Summary:  "TODO: implement summarization",
		Provider: "claude",
		Model:    "claude-sonnet-4-20250514",
	}, nil
}

func (c *ClaudeProvider) Name() string {
	return "claude"
}
