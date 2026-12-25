package tasks_service

import (
	"context"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
)

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)
	GetTasks(
		ctx context.Context,
		userID uuid.UUID,
		limit *int,
		offset *int,
	) ([]domain.Task, error)
	GetTask(
		ctx context.Context,
		id int,
		userID uuid.UUID,
	) (domain.Task, error)
	DeleteTask(
		ctx context.Context,
		id int,
		userID uuid.UUID,
	) error
	PatchTask(
		ctx context.Context,
		id int,
		task domain.Task,
		userID uuid.UUID,
	) (domain.Task, error)
}

func NewTasksService(
	tasksRepository TasksRepository,
) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
	}
}
