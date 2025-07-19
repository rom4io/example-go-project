package main

import (
	"context"
	userRest "example_project/adapter/controllers/rest"
	userRepo "example_project/adapter/repository"
	userUseCase "example_project/domain/usecase"
	"example_project/infrastructure/logger"
	"example_project/infrastructure/logger/zapLogger"
	"example_project/infrastructure/restServer"
	"example_project/initService"
	"fmt"
)

const ServicePort = ":8080"
const securityContext = "local"
const AppID = "example_project"

var StopChan = make(chan struct{})

func main() {
	logger := initLogger()
	server := restServer.NewMuxServer(logger)
	userRepoDummy, err := userRepo.NewBuilder().Logger(logger).Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	useCase, err := userUseCase.NewBuilder().UserRepo(userRepoDummy).Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	userController, err := userRest.NewBuilder().
		UserUseCase(useCase).
		Logger(logger).
		Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	router := initService.NewUserRouter(server, userController)
	router.RegisterRoutes()

	logger.Info(context.Background(), "server is starting...")
	if err := server.Start(ServicePort); err != nil {
		logger.Error(context.Background(), fmt.Errorf("failed to start server: %v", err))
	}

	<-StopChan
}

func initLogger() *commonlogger.Logger {
	loggerService := commonlogger.NewLoggerService(StopChan)
	zap := zapLogger.NewZapLogger(AppID, securityContext)
	loggerService.AddLogger("zap", zap)
	loggerService.Start()

	logger := commonlogger.NewLogger(loggerService.GetInputChan())
	loggerService.Start()
	return logger
}

func stopService(logger *commonlogger.Logger, err error) {
	logger.Error(context.Background(), err)
	logger.Info(context.Background(), " stopped")
}
