package main

import (
	"context"
	"example_project/adapter/controller/grpc"
	userRest "example_project/adapter/controller/rest"
	userRepo "example_project/adapter/repository"
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	userUseCase "example_project/domain/usecase"
	"example_project/infrastructure/grpc"
	jwtservice "example_project/infrastructure/jwtService"
	jwtServiceInterface "example_project/infrastructure/jwtService/interface"
	"example_project/infrastructure/logger"
	loggerInterface "example_project/infrastructure/logger/interface"
	"example_project/infrastructure/logger/zapLogger"
	"example_project/infrastructure/mongo"
	"example_project/infrastructure/restServer"
	"example_project/initService"
	"fmt"
	"time"
)

const ServicePort = ":8080"
const ServiceGRPCPort = ":50050"
const securityContext = "local"
const AppID = "example_project"
const JWTSecretKeyEnv = "JWT_SECRET_KEY"
const mongoUserCollection = "user"
const mongoDBName = "example_project"
const mongoURI = "mongodb://localhost:27017"
const MaxRecvMsgSize = 1024 * 1024 * 20

var StopChan = make(chan struct{})

func main() {
	ctx := context.Background()
	logger := initLogger()
	jwtService, err := initJWTService(ctx, logger)
	server := restServer.NewMuxServer(logger, jwtService)
	mongoDatabase, err := mongo.InitMongoDatabase(mongoURI, mongoDBName)
	if err != nil {
		stopService(logger, err)
		return
	}
	mongoRepo, err := mongo.NewMongoRepositoryBuilder().MongoDB(mongoDatabase).Logger(logger).Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	userRepository, err := userRepo.NewUserRepositoryBuilder().MongoRepository(mongoRepo).Collection(mongoUserCollection).Logger(logger).Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	userEventDrivenRepository, err := userRepo.NewUserEventDrivenRepositoryBuilder().MongoRepository(mongoRepo).Collection(mongoUserCollection).Logger(logger).Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	useCase, err := userUseCase.NewBuilder().UserRepository(userRepository).JWTService(jwtService).Build()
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
	userEventDrivenController, err := userGRPC.NewUserEventDrivenControllerBuilder().
		UserEventDrivenRepository(userEventDrivenRepository).
		LogPublisher(logger).
		Build()
	if err != nil {
		stopService(logger, err)
		return
	}
	grpcServer, err := grpc.NewServerBuilder().
		Port(ServiceGRPCPort).
		StopCh(StopChan).
		AddServiceInfo(&commonUserProto.UserEventDrivenService_ServiceDesc, userEventDrivenController).
		ServerOptions(&grpc.ServerOptions{MaxRecvMsgSize: MaxRecvMsgSize}).
		LogPublisher(logger).
		Build()
	if err = grpcServer.Start(); err != nil {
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

func initJWTService(ctx context.Context, logger loggerInterface.Logger) (jwtServiceInterface.JWTService, error) {
	jwtService, err := jwtservice.NewBuilder().Secret(JWTSecretKeyEnv).Build()
	if err != nil {
		logger.Error(ctx, err)
		return nil, err
	}

	return jwtService, nil
}

func initLogger() loggerInterface.Logger {
	loggerService := commonlogger.NewLoggerService(StopChan)
	zap := zapLogger.NewZapLogger(AppID, securityContext)
	loggerService.AddLogger("zap", zap)

	logger := commonlogger.NewLogger(loggerService.GetInputChan())
	loggerService.Start()
	return logger
}

func stopService(logger loggerInterface.Logger, err error) {
	time.Sleep(200 * time.Millisecond)
	logger.Error(context.Background(), err)
	logger.Info(context.Background(), " stopped")
}
