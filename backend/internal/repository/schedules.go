package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/naoki-ito/news-app/backend/internal/model"
)

type SchedulesRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewSchedulesRepository(client *dynamodb.Client, tableName string) *SchedulesRepository {
	return &SchedulesRepository{client: client, tableName: tableName}
}

func (r *SchedulesRepository) Put(ctx context.Context, schedule *model.Schedule) error {
	item, err := attributevalue.MarshalMap(schedule)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

func (r *SchedulesRepository) Get(ctx context.Context, scheduleID string) (*model.Schedule, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: "SCHEDULE#" + scheduleID},
			"sk": &types.AttributeValueMemberS{Value: "META"},
		},
	})
	if err != nil {
		return nil, err
	}
	if out.Item == nil {
		return nil, nil
	}

	var schedule model.Schedule
	if err := attributevalue.UnmarshalMap(out.Item, &schedule); err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *SchedulesRepository) Delete(ctx context.Context, scheduleID string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: "SCHEDULE#" + scheduleID},
			"sk": &types.AttributeValueMemberS{Value: "META"},
		},
	})
	return err
}
