package model

import "time"

type Schedule struct {
	PK             string   `dynamodbav:"pk"`
	SK             string   `dynamodbav:"sk"`
	UserID         string   `dynamodbav:"user_id"`
	CronExpression string   `dynamodbav:"cron_expression"`
	RuleARN        string   `dynamodbav:"rule_arn"`
	Enabled        bool     `dynamodbav:"enabled"`
	Genres         []string `dynamodbav:"genres"`
	CreatedAt      time.Time `dynamodbav:"created_at"`
}

func NewSchedule(scheduleID, userID, cronExpr string, genres []string) *Schedule {
	return &Schedule{
		PK:             "SCHEDULE#" + scheduleID,
		SK:             "META",
		UserID:         userID,
		CronExpression: cronExpr,
		Enabled:        true,
		Genres:         genres,
		CreatedAt:      time.Now(),
	}
}

func (s *Schedule) ScheduleID() string {
	if len(s.PK) > 9 {
		return s.PK[9:]
	}
	return ""
}
