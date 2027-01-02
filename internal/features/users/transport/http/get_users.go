package users_transport_http

import (
	"net/http"
	core_logger "todoapp-try2/internal/core/logger"
	core_http_request "todoapp-try2/internal/core/transport/http/request"
	core_http_response "todoapp-try2/internal/core/transport/http/response"
)

type GetUsersResponse []UserResponse

func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {

	log := core_logger.FromContext(r.Context())

	responseHandler := core_http_response.NewHTTPResponseHandler(rw, log)

	err, limit, offset := core_http_request.GetLimitOffsetQueryParam(r)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get query param's",
			err,
		)
		return
	}

	users, error := h.usersService.GetUsers(r.Context(), limit, offset)

	if error != nil {
		responseHandler.ErrorResponse(
			"get users from service",
			err,
		)
		return
	}

	response := GetUsersResponse(userDTOsFromUserDomains(users))

	responseHandler.JSONResponse(response, http.StatusOK)
}
