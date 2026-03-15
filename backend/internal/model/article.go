package model

import "time"

type ArticleSource struct {
	URL         string    `dynamodbav:"url" json:"url"`
	Title       string    `dynamodbav:"title" json:"title"`
	PublishedAt time.Time `dynamodbav:"published_at" json:"published_at"`
}

type Article struct {
	PK            string          `dynamodbav:"pk"`
	SK            string          `dynamodbav:"sk"`
	DeliveryDate  string          `dynamodbav:"delivery_date" json:"delivery_date"`   // YYYY-MM-DD
	DeliveryTime  string          `dynamodbav:"delivery_time" json:"delivery_time"`   // HH:MM
	Genre         string          `dynamodbav:"genre" json:"genre"`
	Title         string          `dynamodbav:"title" json:"title"`
	Summary       string          `dynamodbav:"summary" json:"summary"`               // markdown
	Sources       []ArticleSource `dynamodbav:"sources" json:"sources"`
	AIProvider    string          `dynamodbav:"ai_provider" json:"ai_provider"`
	AIModel       string          `dynamodbav:"ai_model" json:"ai_model"`
	SearchQueries []string        `dynamodbav:"search_queries" json:"search_queries"` // AI が使用した検索クエリ
	EmailSent     bool            `dynamodbav:"email_sent" json:"email_sent"`
	CreatedAt     time.Time       `dynamodbav:"created_at" json:"created_at"`
}

func NewArticle(cognitoSub, id, genre string) *Article {
	now := time.Now()
	return &Article{
		PK:           "USER#" + cognitoSub,
		SK:           "ARTICLE#" + now.Format("20060102150405") + "#" + id,
		DeliveryDate: now.Format("2006-01-02"),
		DeliveryTime: now.Format("15:04"),
		Genre:        genre,
		Sources:      []ArticleSource{},
		CreatedAt:    now,
	}
}

func (a *Article) ID() string {
	// SK format: ARTICLE#<timestamp>#<id>
	if len(a.SK) > 23 {
		return a.SK[23:]
	}
	return ""
}
