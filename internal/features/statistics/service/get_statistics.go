package statistics_service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_errors "github.com/pchek28/TODO_APP_GOLANG/internal/core/errors"
)

func (s *StatisticsService) GetStatistics(
	ctx context.Context,
	userID uuid.UUID,
	fromTime *time.Time,
	toTime *time.Time,
) (domain.Statistics, error) {
	if fromTime != nil && toTime != nil {
		if toTime.Before(*fromTime) || toTime.Equal(*fromTime) {
			return domain.Statistics{}, fmt.Errorf(
				"`to` must be after `from`: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	tasks, err := s.statisticsRepository.GetTasks(ctx, userID, fromTime, toTime)
	if err != nil {
		return domain.Statistics{}, fmt.Errorf("get tasks fro repository: %w", err)
	}

	statistics := calcStatistics(tasks)

	return statistics, nil
}

func calcStatistics(tasks []domain.Task) domain.Statistics {
	if len(tasks) == 0 {
		return domain.Statistics{}
	}

	tasksCreated := len(tasks)

	tasksCompleted := 0
	var totalCompletionDuration time.Duration
	for _, task := range tasks {
		if task.Completed {
			tasksCompleted++
		}

		completionDuration := task.CompletionDuration()
		if completionDuration != nil {
			totalCompletionDuration += *completionDuration
		}
	}

	tasksCompletedRate := float64(tasksCompleted) / float64(tasksCreated) * 100

	var tasksAverageCompletionTime *time.Duration
	if tasksCompleted > 0 && totalCompletionDuration != 0 {
		avg := totalCompletionDuration / time.Duration(tasksCompleted)

		tasksAverageCompletionTime = &avg
	}

	return domain.NewStatistics(
		tasksCreated,
		tasksCompleted,
		&tasksCompletedRate,
		tasksAverageCompletionTime,
	)
}
