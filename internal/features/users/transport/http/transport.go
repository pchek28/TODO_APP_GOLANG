package users_transport_http

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_http_middleware "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/middleware"
	core_http_server "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	usersService UsersService
}

type UsersService interface {
	CreateUser(
		ctx context.Context,
		id uuid.UUID,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		id uuid.UUID,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchUser(
		ctx context.Context,
		id uuid.UUID,
		patch domain.UserPatch,
	) (domain.User, error)
}

func NewUsersHTTPHandler(
	usersService UsersService,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUsers,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.RequireAdmin(),
			},
			//	example of usage Middleware on route

			// Middleware: []core_http_middleware.Middleware{
			// 	core_http_middleware.Dummy("get users middleware"),
			// },
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/{id}",
			Handler: h.GetUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.RequireSelfOrAdmin("id"),
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/{id}",
			Handler: h.DeleteUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.RequireSelfOrAdmin("id"),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/{id}",
			Handler: h.PatchUser,
			Middleware: []core_http_middleware.Middleware{
				core_http_middleware.RequireSelfOrAdmin("id"),
			},
		},
	}
}
