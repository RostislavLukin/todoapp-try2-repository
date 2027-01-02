package users_repository_postgres

import "todoapp-try2/internal/core/domain"

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func userDomainFromModel(user UserModel) domain.User {
	return domain.User{
		ID:          user.ID,
		Version:     user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func userDomainsFromModels(userModels UserModels) []domain.User {
	userDomains := make([]domain.User, len(userModels))

	for i, userModel := range userModels {
		userDomains[i] = domain.NewUser(
			userModel.ID,
			userModel.Version,
			userModel.FullName,
			userModel.PhoneNumber,
		)
	}

	return userDomains
}
