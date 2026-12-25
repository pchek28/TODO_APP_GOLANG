package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
)

func (s *TasksService) PatchTask(
	ctx context.Context,
	id int,
	patch domain.TaskPatch,
	userID uuid.UUID,
) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, id, userID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}

	err = task.ApplyPatch(patch)
	if err != nil {
		return domain.Task{}, fmt.Errorf("apply task patch: %w", err)
	}

	patchedTask, err := s.tasksRepository.PatchTask(ctx, id, task, userID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("patch task: %w", err)
	}

	return patchedTask, nil
}
