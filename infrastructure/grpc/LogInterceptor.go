package grpc

import (
	"context"
	logInterface "example_project/infrastructure/logger/interface"
	"fmt"
	"google.golang.org/grpc"
	"time"
)

type LogInterceptorFactory struct {
	logger logInterface.Logger
}

func NewLogInterceptorFactory(logger logInterface.Logger) *LogInterceptorFactory {
	return &LogInterceptorFactory{
		logger: logger,
	}
}

func (g *LogInterceptorFactory) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		startTime := time.Now()
		resp, err := handler(ctx, req)
		g.logResult(ctx, info.FullMethod, err, startTime)
		return resp, err
	}
}

func (g *LogInterceptorFactory) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		startTime := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		g.logResult(ctx, method, err, startTime)
		return err
	}
}

func (g *LogInterceptorFactory) logResult(ctx context.Context, method string, err error, startTime time.Time) {
	if err != nil {
		g.logger.Error(ctx, err)
	} else {
		g.logger.Info(ctx, fmt.Sprintf("duration %s", time.Since(startTime)))
	}
}
