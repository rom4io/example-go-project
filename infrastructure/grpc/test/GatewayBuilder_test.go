package grpcTest

import (
	loggerFake "example_project/infrastructure/logger/test/fake"
	"testing"

	"example_project/infrastructure/grpc"
	commonTesting "example_project/infrastructure/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type GatewayBuilderShould struct {
	suite.Suite
}

func TestGatewayBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(GatewayBuilderShould))
}

func (s *GatewayBuilderShould) TestBuild_WithoutParams_ReturnError() {
	expectedErrors := []error{
		grpc.ErrGatewayURIIsRequired,
		grpc.ErrGatewayStopChanIsRequired,
		grpc.ErrGatewayLogPublisherIsRequired,
	}

	gateway, err := grpc.NewGatewayBuilder().BuildAndStart()

	assert.Nil(s.T(), gateway)
	commonTesting.AssertErrors(s.T(), err, expectedErrors)
}

func (s *GatewayBuilderShould) TestBuild_RequiredParams_ReturnGateway() {
	expectedEndpoint := commonTesting.RandomDefaultStr()
	expectedStopCh := make(chan struct{})
	expectedLogPublisher := loggerFake.GetLogPublisher()

	gateway, err := grpc.NewGatewayBuilder().
		URI(expectedEndpoint).
		StopCh(expectedStopCh).
		LogPublisher(expectedLogPublisher).
		BuildAndStart()

	assert.NoError(s.T(), err)
	require.NotNil(s.T(), gateway)
}

func (s *GatewayBuilderShould) TestBuild_AllParams_ReturnGateway() {
	expectedURI := commonTesting.RandomDefaultStr()
	expectedStopCh := make(chan struct{})
	expectedLogPublisher := loggerFake.GetLogPublisher()
	expectedOptions := &grpc.GatewayOptions{}

	gateway, err := grpc.NewGatewayBuilder().
		URI(expectedURI).
		StopCh(expectedStopCh).
		LogPublisher(expectedLogPublisher).
		Options(expectedOptions).
		BuildAndStart()

	assert.NoError(s.T(), err)
	require.NotNil(s.T(), gateway)
}
