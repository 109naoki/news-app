package model

import "time"

type PreferredTime struct {
	Hour   int `json:"hour" dynamodbav:"hour"`
	Minute int `json:"minute" dynamodbav:"minute"`
}

type Settings struct {
	PK             string          `dynamodbav:"pk"`
	SK             string          `dynamodbav:"sk"`
	PreferredTimes []PreferredTime `dynamodbav:"preferred_times" json:"preferred_times"`
	Genres         []string        `dynamodbav:"genres" json:"genres"`
	AIProvider     string          `dynamodbav:"ai_provider" json:"ai_provider"` // "claude", "openai", "gemini", "rotation"
	DeliveryEmail  string          `dynamodbav:"delivery_email" json:"delivery_email"`
	CreatedAt      time.Time       `dynamodbav:"created_at" json:"created_at"`
	UpdatedAt      time.Time       `dynamodbav:"updated_at" json:"updated_at"`
}

func NewSettings(cognitoSub string) *Settings {
	now := time.Now()
	return &Settings{
		PK:             "USER#" + cognitoSub,
		SK:             "SETTINGS",
		PreferredTimes: []PreferredTime{},
		Genres:         []string{},
		AIProvider:     "rotation",
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func (s *Settings) CognitoSub() string {
	if len(s.PK) > 5 {
		return s.PK[5:]
	}
	return ""
}
