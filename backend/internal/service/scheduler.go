package service

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/scheduler"
	schedulertypes "github.com/aws/aws-sdk-go-v2/service/scheduler/types"
	"github.com/naoki-ito/news-app/backend/internal/model"
	"github.com/naoki-ito/news-app/backend/internal/repository"
)

type Scheduler struct {
	client           *scheduler.Client
	repo             *repository.SchedulesRepository
	targetARN        string
	targetRoleARN    string
	scheduleGroupName string
}

func NewScheduler(
	client *scheduler.Client,
	repo *repository.SchedulesRepository,
	targetARN, targetRoleARN, scheduleGroupName string,
) *Scheduler {
	return &Scheduler{
		client:            client,
		repo:              repo,
		targetARN:         targetARN,
		targetRoleARN:     targetRoleARN,
		scheduleGroupName: scheduleGroupName,
	}
}

func (s *Scheduler) SyncSchedules(ctx context.Context, userID string, times []model.PreferredTime, genres []string) error {
	// Delete existing schedules for this user
	for _, pt := range times {
		name := s.scheduleName(userID, pt)

		// Delete from EventBridge Scheduler
		_, _ = s.client.DeleteSchedule(ctx, &scheduler.DeleteScheduleInput{
			Name:      aws.String(name),
			GroupName: aws.String(s.scheduleGroupName),
		})

		// Delete from DynamoDB
		_ = s.repo.Delete(ctx, name)
	}

	// Create new schedules
	for _, pt := range times {
		if err := s.createSchedule(ctx, userID, pt, genres); err != nil {
			return fmt.Errorf("failed to create schedule for %02d:%02d: %w", pt.Hour, pt.Minute, err)
		}
	}

	return nil
}

func (s *Scheduler) createSchedule(ctx context.Context, userID string, pt model.PreferredTime, genres []string) error {
	name := s.scheduleName(userID, pt)
	cronExpr := fmt.Sprintf("cron(%d %d * * ? *)", pt.Minute, pt.Hour)
	input := fmt.Sprintf(`{"user_id":"%s"}`, userID)

	_, err := s.client.CreateSchedule(ctx, &scheduler.CreateScheduleInput{
		Name:               aws.String(name),
		GroupName:           aws.String(s.scheduleGroupName),
		ScheduleExpression: aws.String(cronExpr),
		ScheduleExpressionTimezone: aws.String("Asia/Tokyo"),
		FlexibleTimeWindow: &schedulertypes.FlexibleTimeWindow{
			Mode: schedulertypes.FlexibleTimeWindowModeOff,
		},
		Target: &schedulertypes.Target{
			Arn:     aws.String(s.targetARN),
			RoleArn: aws.String(s.targetRoleARN),
			Input:   aws.String(input),
		},
	})
	if err != nil {
		return err
	}

	schedule := model.NewSchedule(name, userID, cronExpr, genres)
	return s.repo.Put(ctx, schedule)
}

func (s *Scheduler) scheduleName(userID string, pt model.PreferredTime) string {
	return fmt.Sprintf("news-app-%s-%02d-%02d", userID, pt.Hour, pt.Minute)
}
