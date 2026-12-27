package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
)

func (s *TasksService) GetTask(
	ctx context.Context,
	id int,
	userID uuid.UUID,
) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, id, userID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task from repository: %w", err)
	}
	return task, err
}
