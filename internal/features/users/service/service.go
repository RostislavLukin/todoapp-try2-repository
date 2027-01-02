package users_service

import (
	"context"
	"todoapp-try2/internal/core/domain"
)

type UsersService struct {
	repository Repository
}

func NewUsersService(repository Repository) *UsersService {
	return &UsersService{
		repository: repository,
	}
}

type Repository interface {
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
