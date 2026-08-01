package statistics_transport_http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
	feature_constants "github.com/pchek28/TODO_APP_GOLANG/internal/features/constants"
)

type GetStatisticsResponse struct {
	TasksCreated               int      `json:"tasks_created" example:"10"`
	TasksCompleted             int      `json:"tasks_completed" example:"5"`
	TasksCompletedRate         *float64 `json:"tasks_completed_rate" example:"0.5"`
	TasksAverageCompletionTime *string  `json:"tasks_average_completion_time" example:"24h0m0s"`
}

// GetStatistics godoc
// @Summary Get statistics
// @Description Get statistics from system with optional filters
// @Tags statistics
// @Produce json
// @Param userID query int false "User's ID"
// @Param from query string false "From time in "2006-01-02" format"
// @Param to query string false "To time in "2006-01-02" format"
// @Success 200 {object} GetStatisticsResponse  "Successfully get statistics"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /statistics [get]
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
