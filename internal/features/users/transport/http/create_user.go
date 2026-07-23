package users_transport_http

import (
	"net/http"

	"github.com/pchek28/TODO_APP-GOALNG-/internal/core/domain"
	core_logger "github.com/pchek28/TODO_APP-GOALNG-/internal/core/logger"
	core_http_request "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/request"
	core_http_response "github.com/pchek28/TODO_APP-GOALNG-/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	Fullname    string  `json:"full_name" validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startWith=+"`
}

type CreateUserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	Fullname    string  `json:"full_name"`
	Phonenumber *string `json:"phone_number"`
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var req CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")

		return
	}

	userDomain := domainFromDTO(req)

	userDomain, err := h.usersService.CreateUser(ctx, userDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create use")

		return
	}

	response := dtoFromDomain(userDomain)

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateUserRequest) domain.User {
	return domain.NewUserUninitialized(
		dto.Fullname,
		dto.PhoneNumber,
	)
}

func dtoFromDomain(user domain.User) CreateUserResponse {
	return CreateUserResponse{
		ID:          user.ID,
		Version:     user.Version,
		Fullname:    user.FullName,
		Phonenumber: user.PhoneNumber,
	}
}
