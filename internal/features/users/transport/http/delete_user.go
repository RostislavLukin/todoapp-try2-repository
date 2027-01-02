package users_transport_http

import (
	"net/http"
	core_logger "todoapp-try2/internal/core/logger"
	core_http_request "todoapp-try2/internal/core/transport/http/request"
	core_http_response "todoapp-try2/internal/core/transport/http/response"
)

func (h UsersHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	log := core_logger.FromContext(r.Context())
	responseHandler := core_http_response.NewHTTPResponseHandler(
		rw,
		log,
	)

	id, err := core_http_request.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get int path value",
			err,
		)
		return
	}

	if err := validateUserID(id); err != nil {
		responseHandler.ErrorResponse(
			"failed to validate user id",
			err,
		)
		return
	}

	err = h.usersService.DeleteUser(r.Context(), id)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to delete user",
			err,
		)
		return
	}

	responseHandler.NoContentResponse()
}
