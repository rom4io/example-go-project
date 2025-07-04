package main

import (
	"context"
	userRest "example_project/adapter/controllers/rest"
	userRepo "example_project/adapter/repository"
	userUseCase "example_project/domain/usecase"
	"example_project/infrastructure/logger"
	"example_project/infrastructure/restServer"
	"example_project/initService"
	"fmt"
)

const ServicePort = ":8080"

func main() {
	lightLogger := logger.NewLightLogger()
	server := restServer.NewMuxServer(lightLogger)
	userRepoDummy, err := userRepo.NewBuilder().Logger(lightLogger).Build()
	if err != nil {
		stopService(lightLogger, err)
		return
	}
	useCase, err := userUseCase.NewBuilder().UserRepo(userRepoDummy).Build()
	if err != nil {
		stopService(lightLogger, err)
		return
	}
	userController, err := userRest.NewBuilder().
		UserUseCase(useCase).
		Logger(lightLogger).
		Build()
	if err != nil {
		stopService(lightLogger, err)
		return
	}
	router := initService.NewUserRouter(server, userController)
	router.RegisterRoutes()

	lightLogger.Info(context.Background(), "server is starting...")
	if err := server.Start(ServicePort); err != nil {
		lightLogger.Error(context.Background(), fmt.Errorf("failed to start server: %v", err))
	}
}

func stopService(lightLogger *logger.LightLogger, err error) {
	lightLogger.Error(context.Background(), err)
	lightLogger.Info(context.Background(), " stopped")
}
