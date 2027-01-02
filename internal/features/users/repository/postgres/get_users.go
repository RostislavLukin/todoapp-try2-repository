package users_repository_postgres

import (
	"context"
	"fmt"
	"todoapp-try2/internal/core/domain"
)

type UserModels []UserModel

func (r *UsersRepository) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT id, version, full_name, phone_number
	FROM todoapp.users
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2;
	`
	fmt.Println(limit, offset)
	rows, err := r.pool.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, fmt.Errorf(
			"query row: %w",
			err,
		)
	}

	var userModels UserModels

	for rows.Next() {
		var userModel UserModel

		err := rows.Scan(
			&userModel.ID,
			&userModel.Version,
			&userModel.FullName,
			&userModel.PhoneNumber,
		)

		if err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		userModels = append(userModels, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	userDomains := userDomainsFromModels(userModels)

	return userDomains, nil
}
