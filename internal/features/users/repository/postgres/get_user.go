package users_repository_postgres

import (
	"context"
	"fmt"
	"todoapp-try2/internal/core/domain"
)

func (r *UsersRepository) GetUser(
	ctx context.Context,
	userID int,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT id, version, full_name, phone_number
	FROM todoapp.users
	WHERE id=$1;
	`

	row := r.pool.QueryRow(ctx, query, userID)

	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)

	if err != nil {
		return domain.User{}, fmt.Errorf(
			"scan row: %w", err,
		)
	}

	userDomain := userDomainFromModel(userModel)

	return userDomain, nil
}
