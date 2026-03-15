package main

import (
	"net/http"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/naoki-ito/news-app/backend/internal/handler"
)

func main() {
	authHandler := handler.NewAuthHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", authHandler.Health)

	lambda.Start(httpadapter.New(mux).ProxyWithContext)
}
