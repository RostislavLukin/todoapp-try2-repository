package users_transport_http

import (
	"fmt"
	"todoapp-try2/internal/core/domain"
)

type UserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func userDTOsFromUserDomains(userDomains []domain.User) []UserResponse {
	userDTOs := make([]UserResponse, len(userDomains))

	for i, userDomain := range userDomains {
		var userDTO UserResponse

		userDTO = userDTOFromDomain(userDomain)

		userDTOs[i] = userDTO
	}
	fmt.Println(userDomains)
	return userDTOs
}
