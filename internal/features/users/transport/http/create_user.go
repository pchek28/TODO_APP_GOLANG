package users_transport_http

import (
	"encoding/json"
	"net/http"

	core_logger "github.com/pchek28/TODO_APP-GOALNG-/internal/core/logger"
)

type CreateUserRequest struct {
	Fullname    string  `json:"full_name"`
	Phonenumber *string `json:"phone_number"`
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

	log.Debug("invoce CreateUser handler")

	var req CreateUserRequest
	json.NewDecoder(r.Body).Decode(&req)
}
