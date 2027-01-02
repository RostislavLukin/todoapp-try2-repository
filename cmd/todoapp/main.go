package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	core_logger "todoapp-try2/internal/core/logger"
	core_repository_postgres "todoapp-try2/internal/core/repository/postgres"
	core_transport_http_middleware "todoapp-try2/internal/core/transport/http/middleware"
	core_transport_http_server "todoapp-try2/internal/core/transport/server"
	users_repository_postgres "todoapp-try2/internal/features/users/repository/postgres"
	users_service "todoapp-try2/internal/features/users/service"
	users_transport_http "todoapp-try2/internal/features/users/transport/http"

	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer cancel()

	log, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Printf("Failed to get logger: %s", err.Error())
		os.Exit(1)
	}

	log.Log.Debug("Application logger initialized.")

	pool, err := core_repository_postgres.NewConnPool(
		ctx,
		core_repository_postgres.NewConfigMust(),
	)

	log.Log.Debug("Postgres connection pool initialized.")

	usersRepository := users_repository_postgres.NewUsersRepository(pool)

	log.Log.Debug("Application users repository layer initialized.")

	usersService := users_service.NewUsersService(usersRepository)

	log.Log.Debug("Application users service layer initialized.")

	usersTransport := users_transport_http.NewUsersHTTPHandler(usersService)

	log.Log.Debug("Application users transport initialized.")

	usersRoutes := usersTransport.Route()

	log.Log.Debug("Creating and registration application routes")

	apiVersionRouterV1 := core_transport_http_server.NewAPIVersionRouter(
		core_transport_http_server.APIVersion1,
	)

	apiVersionRouterV1.RegisterRotes(usersRoutes...)

	log.Log.Debug("Initilizing HTTP server...")

	httpServer := core_transport_http_server.NewHTTPServer(
		core_transport_http_server.NewConfigMust(),
		log,
		core_transport_http_middleware.RequestID(),
		core_transport_http_middleware.Logger(log),
		core_transport_http_middleware.Trace(),
		core_transport_http_middleware.Panic(),
	)

	httpServer.RegisterAPIVersionRouters(apiVersionRouterV1)

	log.Log.Debug("HTTP server initialized.")

	if err := httpServer.Run(ctx); err != nil {
		log.Log.Error("Failed to run HTTP server", zap.Error(err))
	}
}
