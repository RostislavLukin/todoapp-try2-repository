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
}

func (h *UsersHTTPHandler) Route() []core_transport_http_server.Route {
	return []core_transport_http_server.Route{
		{
			Path:    "/users",
			Method:  http.MethodPost,
			Handler: h.CreateUser,
		},
	}
}
