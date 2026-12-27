package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/pchek28/TODO_APP_GOLANG/internal/core/config"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	core_pgx_pool "github.com/pchek28/TODO_APP_GOLANG/internal/core/repository/postgres/pool/pgx"
	core_sso "github.com/pchek28/TODO_APP_GOLANG/internal/core/sso"
	core_http_middleware "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/middleware"
	core_http_server "github.com/pchek28/TODO_APP_GOLANG/internal/core/transport/http/server"
	auth_transport_http "github.com/pchek28/TODO_APP_GOLANG/internal/features/auth/transport/http"
	statistics_postgres_repository "github.com/pchek28/TODO_APP_GOLANG/internal/features/statistics/repository/postgres"
	statistics_service "github.com/pchek28/TODO_APP_GOLANG/internal/features/statistics/service"
	statistics_transport_http "github.com/pchek28/TODO_APP_GOLANG/internal/features/statistics/transport/http"
	tasks_postgres_repository "github.com/pchek28/TODO_APP_GOLANG/internal/features/tasks/repository/postgres"
	tasks_service "github.com/pchek28/TODO_APP_GOLANG/internal/features/tasks/service"
	tasks_transport_http "github.com/pchek28/TODO_APP_GOLANG/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/pchek28/TODO_APP_GOLANG/internal/features/users/repository/postgres"
	users_service "github.com/pchek28/TODO_APP_GOLANG/internal/features/users/service"
	users_transport_http "github.com/pchek28/TODO_APP_GOLANG/internal/features/users/transport/http"
	web_fs_repository "github.com/pchek28/TODO_APP_GOLANG/internal/features/web/repository/file_system"
	web_service "github.com/pchek28/TODO_APP_GOLANG/internal/features/web/service"
	web_transport_http "github.com/pchek28/TODO_APP_GOLANG/internal/features/web/transport/http"
	"go.uber.org/zap"

	_ "github.com/pchek28/TODO_APP_GOLANG/docs"
)

// @title 		Golang Todo API
// @version 	1.0
// @description Todo Application REST_API scheme
// @host 		127.0.0.1:5050
// @BasePath 	/api/v1
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)

	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", time.Local))

	logger.Debug("initializing postgres connection pool")
	pool, err := core_pgx_pool.NewPool(
		ctx,
		core_pgx_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}

	defer pool.Close()

	logger.Debug("initializing sso client")
	ssoCfg := core_sso.NewConfigMust()
	ssoClient, ssoConn, err := core_sso.NewClient(ssoCfg.Addr)
	if err != nil {
		logger.Fatal("failed to init sso client", zap.Error(err))
	}
	defer ssoConn.Close()
	tokenVerifier := core_sso.NewVerifier(ssoClient, ssoCfg.Issuer, logger)

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTasksRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHanldler(tasksService)

	logger.Debug("initializing feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initializing feature", zap.String("feature", "web"))
	webRepository := web_fs_repository.NewWebRepository()
	webService := web_service.NewWebService(webRepository)
	webTransportHTTP := web_transport_http.NewWebHTTPHandler(webService)

	logger.Debug("initializing feature", zap.String("feature", "auth"))
	authTransportHTTP := auth_transport_http.NewAuthHTTPHandler(
		ssoClient,
		auth_transport_http.NewConfigMust(),
	)

	logger.Debug("initializing HTTP server")
	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.CORS(httpConfig.AllowedOrigins),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	apiVersionRouterV1 := core_http_server.NewApiVersionRouter(
		core_http_server.ApiVersion1,
		core_http_middleware.Authenticate(tokenVerifier),
	)

	for _, r := range authTransportHTTP.Routes() {
		logger.Debug("public route", zap.String("method", r.Method), zap.String("path", r.Path))
	}
	apiVersionRouterV1.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(tasksTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(statisticsTransportHTTP.Routes()...)
	// Example of usage Middleware on ApiRouter
	// apiVersionRouterV2 := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion2, core_http_middleware.Dummy("api v2 middleware"))
	// apiVersionRouterV2.RegisterRoutes(usersTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
	// apiVersionRouterV2,
	)

	httpServer.RegisterRoutes(authTransportHTTP.Routes()...)
	httpServer.RegisterRoutes(webTransportHTTP.Routes()...)
	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
