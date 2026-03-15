package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/naoki-ito/news-app/backend/internal/model"
)

type ArticlesRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewArticlesRepository(client *dynamodb.Client, tableName string) *ArticlesRepository {
	return &ArticlesRepository{client: client, tableName: tableName}
}

func (r *ArticlesRepository) Put(ctx context.Context, article *model.Article) error {
	item, err := attributevalue.MarshalMap(article)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

func (r *ArticlesRepository) GetByID(ctx context.Context, cognitoSub, sk string) (*model.Article, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: "USER#" + cognitoSub},
			"sk": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return nil, err
	}
	if out.Item == nil {
		return nil, nil
	}

	var article model.Article
	if err := attributevalue.UnmarshalMap(out.Item, &article); err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticlesRepository) ListByDate(ctx context.Context, cognitoSub, date string) ([]model.Article, error) {
	keyCond := expression.KeyAnd(
		expression.Key("pk").Equal(expression.Value("USER#"+cognitoSub)),
		expression.Key("sk").BeginsWith("ARTICLE#"),
	)

	filter := expression.Name("delivery_date").Equal(expression.Value(date))

	expr, err := expression.NewBuilder().
		WithKeyCondition(keyCond).
		WithFilter(filter).
		Build()
	if err != nil {
		return nil, err
	}

	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:                 aws.String(r.tableName),
		KeyConditionExpression:    expr.KeyCondition(),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ScanIndexForward:          aws.Bool(false),
	})
	if err != nil {
		return nil, err
	}

	var articles []model.Article
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &articles); err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *ArticlesRepository) CountToday(ctx context.Context, cognitoSub, date string) (int, error) {
	articles, err := r.ListByDate(ctx, cognitoSub, date)
	if err != nil {
		return 0, err
	}
	return len(articles), nil
}
