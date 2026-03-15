package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/naoki-ito/news-app/backend/internal/ai"
	"github.com/naoki-ito/news-app/backend/internal/model"
	"github.com/naoki-ito/news-app/backend/internal/news"
	"github.com/naoki-ito/news-app/backend/internal/repository"
	"github.com/oklog/ulid/v2"
)

type Collector struct {
	settingsRepo *repository.SettingsRepository
	articlesRepo *repository.ArticlesRepository
	rssFetcher   *news.RSSFetcher
	aiProvider   ai.Provider
	emailSender  *EmailSender
}

func NewCollector(
	settingsRepo *repository.SettingsRepository,
	articlesRepo *repository.ArticlesRepository,
	rssFetcher *news.RSSFetcher,
	aiProvider ai.Provider,
	emailSender *EmailSender,
) *Collector {
	return &Collector{
		settingsRepo: settingsRepo,
		articlesRepo: articlesRepo,
		rssFetcher:   rssFetcher,
		aiProvider:   aiProvider,
		emailSender:  emailSender,
	}
}

func (c *Collector) Run(ctx context.Context, userID string) error {
	settings, err := c.settingsRepo.Get(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get settings: %w", err)
	}
	if settings == nil {
		return fmt.Errorf("no settings found for user: %s", userID)
	}

	var articles []*model.Article

	for _, genre := range settings.Genres {
		article, err := c.collectGenre(ctx, userID, genre)
		if err != nil {
			log.Printf("failed to collect genre %s: %v", genre, err)
			continue
		}
		articles = append(articles, article)
	}

	// Send email if delivery_email is configured
	if settings.DeliveryEmail != "" && len(articles) > 0 {
		if err := c.emailSender.SendDigest(ctx, settings.DeliveryEmail, articles); err != nil {
			log.Printf("failed to send email: %v", err)
		} else {
			for _, a := range articles {
				a.EmailSent = true
				if err := c.articlesRepo.Put(ctx, a); err != nil {
					log.Printf("failed to update email_sent: %v", err)
				}
			}
		}
	}

	return nil
}

func (c *Collector) collectGenre(ctx context.Context, userID, genre string) (*model.Article, error) {
	// 1. Fetch RSS articles
	rawArticles, err := c.rssFetcher.Fetch(ctx, genre)
	if err != nil {
		log.Printf("RSS fetch failed for genre %s: %v", genre, err)
	}

	// 2. AI web search
	searchResp, err := c.aiProvider.Search(ctx, ai.SearchRequest{
		Genre:    genre,
		Language: "ja",
	})
	if err != nil {
		log.Printf("AI search failed for genre %s: %v", genre, err)
	}

	// 3. Merge RSS and AI search results
	var searchResults []ai.SearchResult
	for _, raw := range rawArticles {
		searchResults = append(searchResults, ai.SearchResult{
			URL:         raw.URL,
			Title:       raw.Title,
			Snippet:     raw.Description,
			PublishedAt: raw.PublishedAt,
		})
	}
	if searchResp != nil {
		searchResults = append(searchResults, searchResp.Results...)
	}

	if len(searchResults) == 0 {
		return nil, fmt.Errorf("no articles found for genre: %s", genre)
	}

	// 4. AI summarization
	summary, err := c.aiProvider.Summarize(ctx, ai.SummarizeRequest{
		Genre:    genre,
		Articles: searchResults,
		Language: "ja",
	})
	if err != nil {
		return nil, fmt.Errorf("summarization failed: %w", err)
	}

	// 5. Store in DynamoDB
	id := ulid.Make().String()
	article := model.NewArticle(userID, id, genre)
	article.Title = summary.Title
	article.Summary = summary.Summary
	article.AIProvider = summary.Provider
	article.AIModel = summary.Model

	for _, sr := range searchResults {
		var publishedAt time.Time
		if sr.PublishedAt != "" {
			publishedAt, _ = time.Parse(time.RFC3339, sr.PublishedAt)
		}
		article.Sources = append(article.Sources, model.ArticleSource{
			URL:         sr.URL,
			Title:       sr.Title,
			PublishedAt: publishedAt,
		})
	}

	if searchResp != nil {
		article.SearchQueries = []string{searchResp.Query}
	}

	if err := c.articlesRepo.Put(ctx, article); err != nil {
		return nil, fmt.Errorf("failed to store article: %w", err)
	}

	return article, nil
}
