package grpcTest

import (
	"example_project/infrastructure/grpc"
	loggerFake "example_project/infrastructure/logger/test/fake"
	commonTesting "example_project/infrastructure/testing"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	googleGRPC "google.golang.org/grpc"
	"testing"
)

type GRPCServerBuilderShould struct {
	suite.Suite
}

func TestGRPCServerBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(GRPCServerBuilderShould))
}

func (s *GRPCServerBuilderShould) TestNewGRPCServerBuilder() {
	builder := grpc.NewServerBuilder()
	require.NotNil(s.T(), builder)
}

func (s *GRPCServerBuilderShould) TestBuild_NoParam_ReturnError() {
	expectedErrs := []error{
		grpc.ErrServerPortIsRequired,
		grpc.ErrServerServicesNotFound,
		grpc.ErrServerLogPublisherIsRequired,
		grpc.ErrServerStopChIsRequired,
	}

	grpcServer, err := grpc.NewServerBuilder().Build()
	require.Nil(s.T(), grpcServer)
	commonTesting.AssertErrors(s.T(), err, expectedErrs)
}

func (s *GRPCServerBuilderShould) TestBuild_OnlyRequiredParam_ReturnError() {
	logPublisherMock := loggerFake.GetLogPublisher()
	stopCh := make(chan struct{})
	port := "123"
	serviceDesc := &googleGRPC.ServiceDesc{}
	serviceServer := struct{}{}

	grpcServer, err := grpc.NewServerBuilder().
		Port(port).
		AddServiceInfo(serviceDesc, serviceServer).
		StopCh(stopCh).
		LogPublisher(logPublisherMock).
		Build()
	require.NoError(s.T(), err)
	require.NotNil(s.T(), grpcServer)
}

func (s *GRPCServerBuilderShould) TestBuild_ServiceDescIsNil_ReturnError() {
	expectedErrs := []error{
		grpc.ErrServiceDescIsNil,
	}

	logPublisherMock := loggerFake.GetLogPublisher()
	stopCh := make(chan struct{})
	port := "123"
	serviceServer := struct{}{}

	grpcServer, err := grpc.NewServerBuilder().
		Port(port).
		AddServiceInfo(nil, serviceServer).
		StopCh(stopCh).
		LogPublisher(logPublisherMock).
		Build()
	require.Nil(s.T(), grpcServer)
	commonTesting.AssertErrors(s.T(), err, expectedErrs)
}

func (s *GRPCServerBuilderShould) TestBuild_ServiceServerIsNil_ReturnError() {
	expectedErrs := []error{
		grpc.ErrServiceServerIsNil,
	}

	logPublisherMock := loggerFake.GetLogPublisher()
	stopCh := make(chan struct{})
	port := "123"
	serviceDesc := &googleGRPC.ServiceDesc{}

	grpcServer, err := grpc.NewServerBuilder().
		Port(port).
		AddServiceInfo(serviceDesc, nil).
		StopCh(stopCh).
		LogPublisher(logPublisherMock).
		Build()
	require.Nil(s.T(), grpcServer)
	commonTesting.AssertErrors(s.T(), err, expectedErrs)
}

func (s *GRPCServerBuilderShould) TestBuild_AllParams_ReturnGRPCServer() {
	logPublisherMock := loggerFake.GetLogPublisher()
	stopCh := make(chan struct{})
	port := "123"
	serviceDesc := &googleGRPC.ServiceDesc{}
	serviceServer := struct{}{}
	grpcOptions := &grpc.ServerOptions{}

	grpcServer, err := grpc.NewServerBuilder().
		Port(port).
		AddServiceInfo(serviceDesc, serviceServer).
		StopCh(stopCh).
		LogPublisher(logPublisherMock).
		ServerOptions(grpcOptions).
		Build()
	require.NoError(s.T(), err)
	require.NotNil(s.T(), grpcServer)
}
