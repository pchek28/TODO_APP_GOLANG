package statistics_transport_http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/pchek28/TODO_APP-GOALNG-/internal/core/domain"
	core_logger "github.com/pchek28/TODO_APP-GOALNG-/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/response"
	feature_constants "github.com/pchek28/TODO_APP-GOALNG-/internal/features/constants"
)

type GetStatisticsResponse struct {
	TasksCreated               int      `json:"tasks_created"`
	TasksCompleted             int      `json:"tasks_completed"`
	TasksCompletedRate         *float64 `json:"tasks_completed_rate"`
	TasksAverageCompletionTime *string  `json:"tasks_average_completion_time"`
}

func (h *StatisticsHTTPHandler) GetStatistics(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, fromTime, toTime, err := GetUserIDFromToQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get query params",
		)
		return
	}

	statistics, err := h.statisticsService.GetStatistics(ctx, userID, fromTime, toTime)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get statistics: %w",
		)
		return
	}

	response := toDTOfromDomain(statistics)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func toDTOfromDomain(statistics domain.Statistics) GetStatisticsResponse {
	var avgTime *string
	if statistics.TasksAverageCompletionTime != nil {
		duration := statistics.TasksAverageCompletionTime.String()
		avgTime = &duration
	}
	return GetStatisticsResponse{
		TasksCreated:               statistics.TasksCreated,
		TasksCompleted:             statistics.TasksCompleted,
		TasksCompletedRate:         statistics.TasksCompletedRate,
		TasksAverageCompletionTime: avgTime,
	}
}

func GetUserIDFromToQueryParams(r *http.Request) (*int, *time.Time, *time.Time, error) {
	userID, err := core_http_request.GetIntQueryParam(r, feature_constants.UserIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `user_id` from query param: %w", err)
	}
	fromTime, err := core_http_request.GetTimeQueryParam(r, feature_constants.FromQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `from` from query param: %w", err)
	}
	toTime, err := core_http_request.GetTimeQueryParam(r, feature_constants.ToQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get `to` from query param: %w", err)
	}
	return userID, fromTime, toTime, nil
}
