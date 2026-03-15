package main

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	appconfig "github.com/naoki-ito/news-app/backend/internal/config"
	"github.com/naoki-ito/news-app/backend/internal/handler"
	"github.com/naoki-ito/news-app/backend/internal/middleware"
	"github.com/naoki-ito/news-app/backend/internal/repository"
)

func main() {
	ctx := context.Background()

	cfg, err := appconfig.Load(ctx)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(cfg.Region))
	if err != nil {
		log.Fatalf("failed to load AWS config: %v", err)
	}

	ddbClient := dynamodb.NewFromConfig(awsCfg)
	settingsRepo := repository.NewSettingsRepository(ddbClient, cfg.SettingsTable)
	settingsHandler := handler.NewSettingsHandler(settingsRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/settings", settingsHandler.Get)
	mux.HandleFunc("PUT /api/v1/settings", settingsHandler.Update)

	wrapped := middleware.AuthMiddleware(mux)

	lambda.Start(httpadapter.New(wrapped).ProxyWithContext)
}
