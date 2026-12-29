package users_transport_http

import (
	"context"
	"todoapp-try2/internal/core/domain"
)

type UsersHTTPHandler struct {
	usersService UsersServie
}

type UsersServie interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
}