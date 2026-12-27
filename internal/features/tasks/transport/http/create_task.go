package tasks_transport_http

import (
	"net/http"

	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
)

type CreateTaskRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=100" example:"Task title"`
	Description *string `json:"description" validate:"omitempty,min=1,max=1000" example:"Task description"`
}

type CreateTaskResponse TaskDTOResponse

// CreateTask godoc
// @Summary Create task
// @Description Create new task in system
// @Tags tasks
// @Accept json
// @Produce json
// @Param request body CreateTaskRequest true "CreateTask body request"
// @Success 201 {object} CreateTaskResponse "Successfully created task"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks [post]
func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)
		return
	}

	identify, _ := core_auth.FromContext(r.Context())

	taskDomain := domain.NewTaskUnitialized(
		request.Title,
		request.Description,
		identify.UserID,
	)

	taskDomain, err := h.tasksService.CreateTask(ctx, taskDomain)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to create task",
		)
		return
	}

	response := CreateTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
