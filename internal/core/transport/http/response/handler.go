package core_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	core_errors "todoapp-try2/internal/core/errors"
	core_logger "todoapp-try2/internal/core/logger"

	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	http.ResponseWriter
	log *core_logger.Logger
}

func NewHTTPResponseHandler(
	rw http.ResponseWriter,
	log *core_logger.Logger,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		ResponseWriter: rw,
		log:            log,
	}
}

func (h *HTTPResponseHandler) NoContentResponse() {
	h.WriteHeader(http.StatusNoContent)
}

func (h *HTTPResponseHandler) JSONResponse(response any, statusCode int) {
	h.ResponseWriter.WriteHeader(statusCode)

	if err := json.NewEncoder(h).Encode(response); err != nil {
		h.log.Log.Error(
			"write HTTP response",
			zap.Error(err),
			zap.Int("status_code", statusCode),
		)
	}

}

func (h *HTTPResponseHandler) PanicResponse(msg string, p any) {
	err := fmt.Errorf("unexpected panic: %v", p)

	h.ErrorResponse(msg, err)
}

func (h *HTTPResponseHandler) ErrorResponse(msg string, err error) {
	var (
		statusCode int
		logFunc    func(msg string, fields ...zap.Field)
		er         string
		message    string
	)

	switch {
	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = h.log.Log.Warn
		er = "conflict"
		message = "resource conflict"
	case errors.Is(err, core_errors.ErrInvalidArgument):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Log.Warn
		er = "invalid_argument"
		message = "invalid request parameters"
	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = h.log.Log.Debug
		er = "not_found"
		message = "resource not found"
	default:
		statusCode = http.StatusInternalServerError
		logFunc = h.log.Log.Error
		er = "internal_server_error"
		message = "An unexpected error occurred"
	}

	response := make(map[string]string, 2)

	response["error"] = er
	response["message"] = message

	logFunc(msg, zap.Int("status_code", statusCode), zap.Error(err))

	h.JSONResponse(response, statusCode)
}
