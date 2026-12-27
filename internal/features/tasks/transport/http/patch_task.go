package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
	core_http_types "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/types"
)

type PatchTaskRequest struct {
	Title       core_http_types.Nullable[string] `json:"title" swaggertype:"string" example:"Task title"`
	Description core_http_types.Nullable[string] `json:"description" swaggertype:"string" example:"Task description"`
	Completed   core_http_types.Nullable[bool]   `json:"completed" swaggertype:"boolean"`
}

func (r *PatchTaskRequest) Validate() error {
	if r.Title.Set {
		if r.Title.Value == nil {
			return fmt.Errorf("`Title` can't be null")
		}

		titleLen := len([]rune(*r.Title.Value))
		if titleLen < 3 || titleLen > 100 {
			return fmt.Errorf("`Title` must be between 3 and 100 symbols")
		}
	}

	if r.Description.Set {
		if r.Description.Nullable.Value != nil {
			descriptionLen := len([]rune(*r.Description.Value))
			if descriptionLen < 3 || descriptionLen > 1000 {
				return fmt.Errorf("`Description` must be between 3 and 1000 symbols")
			}
		}
	}

	if r.Completed.Set {
		if r.Completed.Value == nil {
			return fmt.Errorf("`Completed` can't be null")
		}
	}

	return nil
}

type PatchTaskResponse TaskDTOResponse

// PatchTasks godoc
// @Summary Patch tasks
// @Description Patch task from system
// @Description ### Logic of updating fields (Three-state logic):
// @Description 1. **The field was not passed**: `description` ignored
// @Description 2. **The value is passed**: `"description": "new description"` - change description
// @Description 3. **Null passed** `"description": null` - set to Null
// @Description Ban: `title` can't be Null
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "Task's ID"
// @Param request body PatchTaskRequest true "PatchTask body request"
// @Success 200 {object} PatchTaskResponse  "Successfully patch task"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 404 {object} core_http_response.ErrorResponse "Task not found"
// @Failure 409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks/{id} [patch]
func (h *TasksHTTPHandler) PatchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get taskID path value",
		)
		return
	}

	var request PatchTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTp request",
		)
		return
	}

	identify, _ := core_auth.FromContext(r.Context())

	taskPatch := taskPatchFromRequest(request)

	taskDomain, err := h.tasksService.PatchTask(ctx, taskID, taskPatch, identify.UserID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to patch task",
		)
		return
	}

	response := taskDTOFromDomain(taskDomain)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func taskPatchFromRequest(request PatchTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}
