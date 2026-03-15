package news

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
)

type RSSFetcher struct {
	parser       *gofeed.Parser
	maxAgeHours  int
	maxPerSource int
}

func NewRSSFetcher(maxAgeHours, maxPerSource int) *RSSFetcher {
	return &RSSFetcher{
		parser:       gofeed.NewParser(),
		maxAgeHours:  maxAgeHours,
		maxPerSource: maxPerSource,
	}
}

func (r *RSSFetcher) Fetch(ctx context.Context, genre string) ([]RawArticle, error) {
	urls, ok := GenreFeedMap[genre]
	if !ok {
		return nil, fmt.Errorf("unknown genre: %s", genre)
	}

	var (
		mu       sync.Mutex
		articles []RawArticle
		wg       sync.WaitGroup
	)

	cutoff := time.Now().Add(-time.Duration(r.maxAgeHours) * time.Hour)

	for _, url := range urls {
		wg.Add(1)
		go func(feedURL string) {
			defer wg.Done()

			feed, err := r.parser.ParseURLWithContext(feedURL, ctx)
			if err != nil {
				return
			}

			count := 0
			for _, item := range feed.Items {
				if count >= r.maxPerSource {
					break
				}

				publishedAt := ""
				if item.PublishedParsed != nil {
					if item.PublishedParsed.Before(cutoff) {
						continue
					}
					publishedAt = item.PublishedParsed.Format(time.RFC3339)
				}

				mu.Lock()
				articles = append(articles, RawArticle{
					URL:         item.Link,
					Title:       item.Title,
					Description: item.Description,
					PublishedAt: publishedAt,
					Source:      feed.Title,
				})
				mu.Unlock()
				count++
			}
		}(url)
	}

	wg.Wait()

	// Deduplicate by URL
	seen := make(map[string]bool)
	var unique []RawArticle
	for _, a := range articles {
		if !seen[a.URL] {
			seen[a.URL] = true
			unique = append(unique, a)
		}
	}

	return unique, nil
}
