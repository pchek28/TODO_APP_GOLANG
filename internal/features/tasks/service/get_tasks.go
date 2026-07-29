package tasks_service

import (
	"context"
	"fmt"

	"github.com/pchek28/TODO_APP-GOALNG-/internal/core/domain"
	core_errors "github.com/pchek28/TODO_APP-GOALNG-/internal/core/errors"
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	userID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	if userID != nil && *userID < 0 {
		return nil, fmt.Errorf(
			"userID must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}
	if limit != nil && *userID < 0 {
		return nil, fmt.Errorf(
			"limit must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}
	if offset != nil && *userID < 0 {
		return nil, fmt.Errorf(
			"offset must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	tasksDomain, err := s.tasksRepository.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get tasks from repository: %w", err)
	}

	return tasksDomain, nil
}
