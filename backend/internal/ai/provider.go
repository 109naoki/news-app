package ai

import "context"

type SearchRequest struct {
	Genre    string
	Language string // "ja" or "en"
}

type SearchResult struct {
	URL         string
	Title       string
	Snippet     string
	PublishedAt string
}

type SearchResponse struct {
	Query   string
	Results []SearchResult
}

type SummarizeRequest struct {
	Genre    string
	Articles []SearchResult
	Language string // "ja" or "en"
}

type SummarizeResponse struct {
	Title    string
	Summary  string // markdown
	Provider string
	Model    string
}

type Provider interface {
	Search(ctx context.Context, req SearchRequest) (*SearchResponse, error)
	Summarize(ctx context.Context, req SummarizeRequest) (*SummarizeResponse, error)
	Name() string
}
