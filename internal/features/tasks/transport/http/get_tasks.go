package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
	feature_constants "github.com/pchek28/TODO_APP_GOLANG/internal/features/constants"
)

type GetTasksResponse []TaskDTOResponse

// GetTasks godoc
// @Summary Get tasks
// @Description Get tasks from system with optional filters
// @Tags tasks
// @Produce json
// @Param userID query int false "User's ID"
// @Param limit query int false "Limit tasks"
// @Param offset query int false "Offset tasks"
// @Success 200 {object} GetTasksResponse  "Successfully get tasks"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /tasks [get]
func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, limit, offset, err := getQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query params")
		return
	}

	tasksDomain, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tasks")
		return
	}

	response := GetTasksResponse(tasksDTOFromDomain(tasksDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getQueryParams(r *http.Request) (*int, *int, *int, error) {
	userID, err := core_http_request.GetIntQueryParam(r, feature_constants.UserIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'userID' query param: %w", err)
	}
	limit, err := core_http_request.GetIntQueryParam(r, feature_constants.LimitQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}
	offset, err := core_http_request.GetIntQueryParam(r, feature_constants.OffsetQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return userID, limit, offset, nil
}
