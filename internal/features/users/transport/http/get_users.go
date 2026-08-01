package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/response"
	feature_constants "github.com/pchek28/TODO_APP_GOLANG/internal/features/constants"
)

type GetUsersResponse []UserDTOResponse

// GetUsers godoc
// @Summary Get users
// @Description Get users from system with optional filters
// @Tags users
// @Produce json
// @Param limit query int false "Limit users"
// @Param offset query int false "Offset users"
// @Success 200 {object} GetUsersResponse  "Successfully get users"
// @Failure 400 {object} core_http_response.ErrorResponse "BadRequest"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /users [get]
func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	limit, offset, err := getLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get 'limit'/'offset' param")
		return
	}

	userDomains, err := h.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")

		return
	}

	response := GetUsersResponse(usersDTOFromDomains(userDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getLimitOffsetQueryParams(r *http.Request) (*int, *int, error) {
	limit, err := core_http_request.GetIntQueryParam(r, feature_constants.LimitQueryParamKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_request.GetIntQueryParam(r, feature_constants.OffsetQueryParamKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return limit, offset, nil
}
