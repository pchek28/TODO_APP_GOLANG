package tasks_transport_http

import (
	"net/http"

	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
)

// GetTask godoc
// @Summary Get task
// @Description Get task by ID
// @Tags tasks
// @Param id path int true "Tasks's ID"
// @Success 200 {object} TaskDTOResponse "Success"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks/{id} [get]
func (h *TasksHTTPHandler) GetTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get id path",
		)
		return
	}

	identify, _ := core_auth.FromContext(r.Context())

	task, err := h.tasksService.GetTask(ctx, taskID, identify.UserID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get task",
		)
		return
	}

	response := taskDTOFromDomain(task)

	responseHandler.JSONResponse(response, http.StatusOK)
}
