package core_transport_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	core_logger "todoapp-try2/internal/core/logger"
	core_transport_http_middleware "todoapp-try2/internal/core/transport/http/middleware"
)

type HTTPServer struct {
	mux        *http.ServeMux
	config     Config
	log        *core_logger.Logger
	middleware []core_transport_http_middleware.Middleware
}

func NewHTTPServer(
	config Config,
	log *core_logger.Logger,
	middleware ...core_transport_http_middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:        http.NewServeMux(),
		config:     config,
		log:        log,
		middleware: middleware,
	}
}

func (s *HTTPServer) RegisterAPIVersionRouters(routers ...*APIVersionRouter) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)

		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router.mux),
		)
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	mux := core_transport_http_middleware.ChainMiddleware(s.mux, s.middleware...)

	server := http.Server{
		Handler: mux,
		Addr:    s.config.Addr,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		s.log.Log.Debug("Start HTTP server...")
		if err := server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				ch <- err
			}
		}
	}()

	select {
	case err, ok := <-ch:

		if !ok {
			return nil
		}
		return fmt.Errorf("Listen and serve HTTP server error: %w", err)
	case <-ctx.Done():
		s.log.Log.Debug("Shutdown HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(), s.config.Timeout,
		)

		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("Shutdown HTTP server: %w", err)
		}

		s.log.Log.Debug("HTTP server stopped.")
	}

	return nil
}
