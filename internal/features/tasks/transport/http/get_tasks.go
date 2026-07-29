package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/pchek28/TODO_APP-GOALNG-/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/response"
	feature_constants "github.com/pchek28/TODO_APP-GOALNG-/internal/features/constants"
)

type GetTasksResponse []TaskDTOResponse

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
