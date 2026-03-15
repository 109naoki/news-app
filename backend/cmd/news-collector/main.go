package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	appconfig "github.com/naoki-ito/news-app/backend/internal/config"
	"github.com/naoki-ito/news-app/backend/internal/ai"
	"github.com/naoki-ito/news-app/backend/internal/news"
	"github.com/naoki-ito/news-app/backend/internal/repository"
	"github.com/naoki-ito/news-app/backend/internal/service"
)

type CollectorEvent struct {
	UserID string `json:"user_id"`
}

func handleRequest(ctx context.Context, event json.RawMessage) error {
	var evt CollectorEvent
	if err := json.Unmarshal(event, &evt); err != nil {
		return fmt.Errorf("failed to parse event: %w", err)
	}

	if evt.UserID == "" {
		return fmt.Errorf("user_id is required")
	}

	cfg, err := appconfig.Load(ctx)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(cfg.Region))
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	ddbClient := dynamodb.NewFromConfig(awsCfg)
	sesClient := ses.NewFromConfig(awsCfg)

	settingsRepo := repository.NewSettingsRepository(ddbClient, cfg.SettingsTable)
	articlesRepo := repository.NewArticlesRepository(ddbClient, cfg.ArticlesTable)

	// Determine AI provider
	settings, err := settingsRepo.Get(ctx, evt.UserID)
	if err != nil {
		return fmt.Errorf("failed to get settings: %w", err)
	}

	var aiProvider ai.Provider
	providerName := "claude"
	if settings != nil && settings.AIProvider != "" {
		providerName = settings.AIProvider
	}

	if providerName == "rotation" {
		apiKeys := map[string]string{
			"claude": cfg.ClaudeAPIKey,
			"openai": cfg.OpenAIAPIKey,
			"gemini": cfg.GeminiAPIKey,
		}
		rp, err := ai.NewRotationProvider(apiKeys)
		if err != nil {
			return fmt.Errorf("failed to create rotation provider: %w", err)
		}
		// Set counter based on today's article count
		today := fmt.Sprintf("%s", ctx.Value("today")) // will be empty, use time
		count, _ := articlesRepo.CountToday(ctx, evt.UserID, today)
		rp.SetCounter(count)
		aiProvider = rp
	} else {
		var apiKey string
		switch providerName {
		case "claude":
			apiKey = cfg.ClaudeAPIKey
		case "openai":
			apiKey = cfg.OpenAIAPIKey
		case "gemini":
			apiKey = cfg.GeminiAPIKey
		}
		aiProvider, err = ai.NewProvider(providerName, apiKey)
		if err != nil {
			return fmt.Errorf("failed to create AI provider: %w", err)
		}
	}

	rssFetcher := news.NewRSSFetcher(12, 10)
	emailSender := service.NewEmailSender(sesClient, cfg.SESFromEmail)

	collector := service.NewCollector(settingsRepo, articlesRepo, rssFetcher, aiProvider, emailSender)

	if err := collector.Run(ctx, evt.UserID); err != nil {
		return fmt.Errorf("collection failed: %w", err)
	}

	log.Printf("collection completed for user: %s", evt.UserID)
	return nil
}

func main() {
	lambda.Start(handleRequest)
}
