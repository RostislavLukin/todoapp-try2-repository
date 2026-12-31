package users_transport_http

import (
	"fmt"
	"net/http"
	"todoapp-try2/internal/core/domain"
	core_errors "todoapp-try2/internal/core/errors"
	core_logger "todoapp-try2/internal/core/logger"
	core_http_request "todoapp-try2/internal/core/transport/http/request"
	core_http_response "todoapp-try2/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required=true,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
}

type CreateUserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	log := core_logger.FromContext(r.Context())

	responseHandler := core_http_response.NewHTTPResponseHandler(rw, log)

	var user CreateUserRequest

	if err := core_http_request.DecodeAndValidate(r, &user); err != nil {
		responseHandler.ErrorResponse(
			"failed decode json or validate struct",
			fmt.Errorf("%w: %v", core_errors.ErrInvalidArgument, err),
		)
		return
	}

	userDomain, err := h.usersService.CreateUser(
		r.Context(),
		userDomainFromDTO(user),
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to create user",
			err,
		)
		return
	}

	response := userDTOFromDomain(userDomain)

	responseHandler.JSONResponse(response, http.StatusCreated)
}

func userDomainFromDTO(userDTO CreateUserRequest) domain.User {
	return domain.NewUserUninitialized(
		userDTO.FullName,
		userDTO.PhoneNumber,
	)
}

func userDTOFromDomain(userDomain domain.User) CreateUserResponse {
	return CreateUserResponse{
		ID:          userDomain.ID,
		Version:     userDomain.Version,
		FullName:    userDomain.FullName,
		PhoneNumber: userDomain.PhoneNumber,
	}
}
