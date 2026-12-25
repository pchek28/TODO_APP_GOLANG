package tasks_transport_http

import (
	"net/http"

	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
)

// DeleteTask godoc
// @Summary Delete task
// @Description Delete task from system
// @Tags tasks
// @Param id path int true "Tasks's ID"
// @Success 204 "Successfull task deletion"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks/{id} [delete]
func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get id path")
		return
	}

	identify, _ := core_auth.FromContext(r.Context())

	if err := h.tasksService.DeleteTask(ctx, taskID, identify.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete task")
		return
	}

	responseHandler.NoContentResponse()
}
