package news

import (
	"context"

	"github.com/naoki-ito/news-app/backend/internal/ai"
)

type AISearcher struct {
	provider ai.Provider
}

func NewAISearcher(provider ai.Provider) *AISearcher {
	return &AISearcher{provider: provider}
}

func (s *AISearcher) Search(ctx context.Context, genre, language string) (*ai.SearchResponse, error) {
	return s.provider.Search(ctx, ai.SearchRequest{
		Genre:    genre,
		Language: language,
	})
}
