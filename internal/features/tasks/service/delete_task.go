package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *TasksService) DeleteTask(
	ctx context.Context,
	id int,
	userID uuid.UUID,
) error {
	if err := s.tasksRepository.DeleteTask(ctx, id, userID); err != nil {
		return fmt.Errorf("failed to delete task from repository: %w", err)
	}
	return nil
}
