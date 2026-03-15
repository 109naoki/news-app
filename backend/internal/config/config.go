package config

import (
	"context"
	"os"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

type Config struct {
	// AWS
	Region string
	Env    string // "stg" or "prod"

	// DynamoDB table names
	UsersTable     string
	SettingsTable  string
	ArticlesTable  string
	SchedulesTable string

	// Cognito
	CognitoUserPoolID string
	CognitoRegion     string

	// SES
	SESFromEmail string

	// AI Provider API Keys (loaded from SSM)
	ClaudeAPIKey string
	OpenAIAPIKey string
	GeminiAPIKey string

	// News Collector Lambda ARN (for EventBridge target)
	NewsCollectorARN string
}

var (
	cfg  *Config
	once sync.Once
)

func Load(ctx context.Context) (*Config, error) {
	var loadErr error
	once.Do(func() {
		env := getEnv("ENV", "stg")
		cfg = &Config{
			Region:            getEnv("AWS_REGION", "ap-northeast-1"),
			Env:               env,
			UsersTable:        getEnv("USERS_TABLE", env+"-news-app-users"),
			SettingsTable:     getEnv("SETTINGS_TABLE", env+"-news-app-settings"),
			ArticlesTable:     getEnv("ARTICLES_TABLE", env+"-news-app-articles"),
			SchedulesTable:    getEnv("SCHEDULES_TABLE", env+"-news-app-schedules"),
			CognitoUserPoolID: getEnv("COGNITO_USER_POOL_ID", ""),
			CognitoRegion:     getEnv("COGNITO_REGION", "ap-northeast-1"),
			SESFromEmail:      getEnv("SES_FROM_EMAIL", ""),
			NewsCollectorARN:  getEnv("NEWS_COLLECTOR_ARN", ""),
		}

		// Load API keys from SSM Parameter Store
		loadErr = cfg.loadSSMParameters(ctx)
	})
	return cfg, loadErr
}

func (c *Config) loadSSMParameters(ctx context.Context) error {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(c.Region))
	if err != nil {
		return err
	}

	ssmClient := ssm.NewFromConfig(awsCfg)

	paramNames := map[string]*string{
		"/" + c.Env + "/news-app/claude-api-key": &c.ClaudeAPIKey,
		"/" + c.Env + "/news-app/openai-api-key": &c.OpenAIAPIKey,
		"/" + c.Env + "/news-app/gemini-api-key": &c.GeminiAPIKey,
	}

	for name, dest := range paramNames {
		out, err := ssmClient.GetParameter(ctx, &ssm.GetParameterInput{
			Name:           aws.String(name),
			WithDecryption: aws.Bool(true),
		})
		if err != nil {
			// API key may not be set yet; continue
			continue
		}
		if out.Parameter != nil && out.Parameter.Value != nil {
			*dest = *out.Parameter.Value
		}
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
