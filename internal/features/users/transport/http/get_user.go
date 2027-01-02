package users_transport_http

import (
	"fmt"
	"net/http"
	core_errors "todoapp-try2/internal/core/errors"
	core_logger "todoapp-try2/internal/core/logger"
	core_http_request "todoapp-try2/internal/core/transport/http/request"
	core_http_response "todoapp-try2/internal/core/transport/http/response"
)

type GetUserResponse UserResponse

func (h UsersHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	// /user/{id}
	// method: get
	log := core_logger.FromContext(r.Context())
	responseHandler := core_http_response.NewHTTPResponseHandler(rw, log)

	// getting path value /user/{id}

	id, err := core_http_request.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get userID: %w",
			err,
		)
		return
	}

	if err := validateUserID(id); err != nil {
		responseHandler.ErrorResponse(
			"validate userID",
			err,
		)
		return
	}

	user, err := h.usersService.GetUser(r.Context(), id)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get user",
			err,
		)
		return
	}

	response := GetUserResponse(userDTOFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func validateUserID(userID int) error {
	if userID < 1 {
		return fmt.Errorf(
			"userID=%d no a valid ID: %w",
			userID,
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
