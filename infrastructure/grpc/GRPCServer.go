package grpc

import (
	"context"
	"example_project/infrastructure/logger/interface"
	"google.golang.org/grpc"
	"net"
)

const networkProtocol = "tcp"

type serviceInfo struct {
	serviceDesc   *grpc.ServiceDesc
	serviceServer interface{}
}

type GRPCServer struct {
	port         string
	stopCh       chan struct{}
	logPublisher loggerInterface.Logger
	servicesInfo map[string]*serviceInfo
	grpcOptions  *ServerOptions
}

func (s *GRPCServer) Start() error {
	var err error
	netListener, err := net.Listen(networkProtocol, s.port)
	if err != nil {
		return ErrListenGRPCTestFailed(err)
	}

	grpcServer := grpc.NewServer(s.createServerOptions()...)
	for _, serviceInfo := range s.servicesInfo {
		grpcServer.RegisterService(serviceInfo.serviceDesc, serviceInfo.serviceServer)
	}

	go s.listenAndServe(netListener, grpcServer)
	return nil
}

func (s *GRPCServer) listenAndServe(netListener net.Listener, grpcServer *grpc.Server) {
	err := grpcServer.Serve(netListener)
	if err != nil {
		s.logPublisher.Error(context.Background(), ErrGRPCServerServe(err))
		return
	}

	<-s.stopCh
	grpcServer.Stop()
}

func (s *GRPCServer) createServerOptions() []grpc.ServerOption {
	options := make([]grpc.ServerOption, 0)
	logInterceptorFactory := NewLogInterceptorFactory(s.logPublisher)

	options = append(options, grpc.UnaryInterceptor(logInterceptorFactory.UnaryServerInterceptor()))

	if s.grpcOptions != nil {
		if s.grpcOptions.MaxRecvMsgSize != 0 {
			options = append(options, grpc.MaxRecvMsgSize(s.grpcOptions.MaxRecvMsgSize))
		}
	}
	return options

}
