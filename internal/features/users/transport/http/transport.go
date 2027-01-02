package users_transport_http

import (
	"context"
	"net/http"
	"todoapp-try2/internal/core/domain"
	core_transport_http_server "todoapp-try2/internal/core/transport/server"
)

type UsersHTTPHandler struct {
	usersService UsersService
}

func NewUsersHTTPHandler(usersService UsersService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}

type UsersService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		userID int,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		userID int,
	) error
}

func (h *UsersHTTPHandler) Route() []core_transport_http_server.Route {
	return []core_transport_http_server.Route{
		{
			Path:    "/users",
			Method:  http.MethodPost,
			Handler: h.CreateUser,
		},
		{
			Path:    "/users",
			Method:  http.MethodGet,
			Handler: h.GetUsers,
		},
		{
			Path:    "/users/{id}",
			Method:  http.MethodGet,
			Handler: h.GetUser,
		},
		{
			Path:    "/users/{id}",
			Method:  http.MethodDelete,
			Handler: h.DeleteUser,
		},
	}
}
