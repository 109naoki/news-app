.PHONY: build-all build-api-settings build-api-articles build-api-auth build-news-collector package clean test

DIST_DIR := ../dist

build-all: build-api-settings build-api-articles build-api-auth build-news-collector

build-api-settings:
	GOOS=linux GOARCH=arm64 go build -o $(DIST_DIR)/api-settings/bootstrap ./cmd/api-settings

build-api-articles:
	GOOS=linux GOARCH=arm64 go build -o $(DIST_DIR)/api-articles/bootstrap ./cmd/api-articles

build-api-auth:
	GOOS=linux GOARCH=arm64 go build -o $(DIST_DIR)/api-auth/bootstrap ./cmd/api-auth

build-news-collector:
	GOOS=linux GOARCH=arm64 go build -o $(DIST_DIR)/news-collector/bootstrap ./cmd/news-collector

package: build-all
	cd $(DIST_DIR)/api-settings && zip -j ../api-settings.zip bootstrap
	cd $(DIST_DIR)/api-articles && zip -j ../api-articles.zip bootstrap
	cd $(DIST_DIR)/api-auth && zip -j ../api-auth.zip bootstrap
	cd $(DIST_DIR)/news-collector && zip -j ../news-collector.zip bootstrap

test:
	go test ./...

clean:
	rm -rf $(DIST_DIR)
