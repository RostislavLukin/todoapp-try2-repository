package core_transport_http_middleware

import (
	"net/http"
	"time"
	core_logger "todoapp-try2/internal/core/logger"
	core_http_response "todoapp-try2/internal/core/transport/http/response"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

var (
	requestIDHeader = "Header-RequestID"
)

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)
			if requestID == "" {
				requestID = uuid.NewString()
			}
			r.Header.Set(requestIDHeader, requestID)
			rw.Header().Set(requestIDHeader, requestID)

			next.ServeHTTP(rw, r)
		})
	}
}

func Logger(logger *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			l := logger.With(
				zap.String("request_id", r.Header.Get(requestIDHeader)),
				zap.String("URL", r.URL.String()),
				zap.String("method", r.Method),
			)

			ctx := core_logger.ToContext(r.Context(), l)

			next.ServeHTTP(
				rw, r.WithContext(
					ctx,
				))
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			log := core_logger.FromContext(r.Context())
			statusRW := core_http_response.NewHTTPResponseWriter(rw)

			before := time.Now()

			log.Log.Debug(
				"<<< incoming HTTP request",
				zap.Time("time", before),
			)

			next.ServeHTTP(
				statusRW,
				r,
			)

			log.Log.Debug(
				">>> done HTTP request",
				zap.Int("status_code", statusRW.GetStatusCodeOrPanic()),
				zap.Duration("latency", time.Time.Sub(before, time.Now())),
			)

		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {

			log := core_logger.FromContext(r.Context())

			responseHandler := core_http_response.NewHTTPResponseHandler(rw, log)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(
						"during HTTP handler got unexpected panic",
						p,
					)
				}
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
