package users_service

import (
	"context"
	"fmt"
	"todoapp-try2/internal/core/domain"
)

func (u *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	users, err := u.repository.GetUsers(ctx, limit, offset)

	if err != nil {
		return nil, fmt.Errorf(
			"get users from repository: %w", err,
		)
	}

	return users, nil
}
