package news

import "context"

type RawArticle struct {
	URL         string
	Title       string
	Description string
	PublishedAt string
	Source      string
}

type Fetcher interface {
	Fetch(ctx context.Context, genre string) ([]RawArticle, error)
}
