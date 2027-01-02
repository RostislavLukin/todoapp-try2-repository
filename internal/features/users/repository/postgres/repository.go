package users_repository_postgres

import core_repository_postgres "todoapp-try2/internal/core/repository/postgres"

type UsersRepository struct {
	pool core_repository_postgres.Pool
}

func NewUsersRepository(pool core_repository_postgres.Pool) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}
