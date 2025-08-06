package grpc

import (
	"context"
	"example_project/infrastructure/logger/interface"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"time"
)

type BaseGRPCGateway struct {
	connection   *grpc.ClientConn
	uri          string
	options      *GatewayOptions
	logPublisher loggerInterface.Logger
	stopCh       chan struct{}
	startCh      chan struct{}
	ready        bool
}

func (g *BaseGRPCGateway) Start() {
	if g.startCh != nil {
		return
	}

	g.startCh = make(chan struct{})
	go g.startWorker()

	select {
	case <-g.startCh:
	case <-time.After(1 * time.Second):
	}
}

func (g *BaseGRPCGateway) Connection() *grpc.ClientConn {
	return g.connection
}

func (g *BaseGRPCGateway) IsReady() bool {
	return g.ready
}

func (g *BaseGRPCGateway) startWorker() {
	err := g.dial()
	if err != nil {
		g.logPublisher.Error(context.Background(), err)
	}

	timer := time.NewTimer(1000 * time.Millisecond)
	for {
		select {
		case <-timer.C:
			state := g.connection.GetState()
			if state != connectivity.Ready {
				g.reconnect()
			}
		case <-g.stopCh:
			err = g.closeConnection()
			if err != nil {
				g.logPublisher.Error(context.Background(), err)
				return
			}
			return
		}
	}
}

func (g *BaseGRPCGateway) reconnect() {
	g.ready = false
	err := g.closeConnection()
	if err != nil {
		g.logPublisher.Error(context.Background(), err)
	}
	err = g.dial()
	if err != nil {
		g.logPublisher.Error(context.Background(), err)
	}
}

func (g *BaseGRPCGateway) dial() error {
	options := g.getOptions()
	connection, err := grpc.Dial(g.uri, options...)
	if err != nil {
		return ErrDial(err)
	}

	g.connection = connection
	g.ready = true

	g.startCh <- struct{}{}
	return nil
}

func (g *BaseGRPCGateway) getOptions() []grpc.DialOption {
	options := make([]grpc.DialOption, 0)

	logInterceptorFactory := NewLogInterceptorFactory(g.logPublisher)

	options = append(options,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(logInterceptorFactory.UnaryClientInterceptor()))

	if g.options.MaxCallRecvMsgSize > 0 {
		options = append(options, grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(g.options.MaxCallRecvMsgSize)))
	}

	return options
}

func (g *BaseGRPCGateway) closeConnection() error {
	g.ready = false

	if g.connection == nil {
		return ErrCloseConnectionGateway(ErrConnectionNotInitialized)
	}

	err := g.connection.Close()
	if err != nil {
		return ErrCloseConnectionGateway(err)
	}
	return nil
}
