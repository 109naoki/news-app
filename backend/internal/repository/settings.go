package repository

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/naoki-ito/news-app/backend/internal/model"
)

type SettingsRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewSettingsRepository(client *dynamodb.Client, tableName string) *SettingsRepository {
	return &SettingsRepository{client: client, tableName: tableName}
}

func (r *SettingsRepository) Get(ctx context.Context, cognitoSub string) (*model.Settings, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: "USER#" + cognitoSub},
			"sk": &types.AttributeValueMemberS{Value: "SETTINGS"},
		},
	})
	if err != nil {
		return nil, err
	}
	if out.Item == nil {
		return nil, nil
	}

	var settings model.Settings
	if err := attributevalue.UnmarshalMap(out.Item, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (r *SettingsRepository) Put(ctx context.Context, settings *model.Settings) error {
	settings.UpdatedAt = time.Now()
	item, err := attributevalue.MarshalMap(settings)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}
