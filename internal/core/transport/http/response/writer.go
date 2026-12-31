package core_http_response

import "net/http"

var (
	StatusCodeUninitialized = -1
)

type HTTPResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func NewHTTPResponseWriter(
	rw http.ResponseWriter,
) *HTTPResponseWriter {
	return &HTTPResponseWriter{
		ResponseWriter: rw,
		statusCode:     StatusCodeUninitialized,
	}
}

func (w *HTTPResponseWriter) WriteHeader(statusCode int) {
	w.ResponseWriter.WriteHeader(statusCode)
	w.statusCode = statusCode
}

func (w *HTTPResponseWriter) GetStatusCodeOrPanic() int {
	if w.statusCode == StatusCodeUninitialized {
		panic("status code uninitialized")
	}

	return w.statusCode
}
