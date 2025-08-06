package grpc

import (
	"fmt"

	"example_project/infrastructure/errors"
)

var ()

var (
	ErrServerPortIsRequired         = errors.NewError("SYS", "GRPC port for grpc-server is required")
	ErrServerStopChIsRequired       = errors.NewError("SYS", "StopChan for grpc-server is required")
	ErrServerLogPublisherIsRequired = errors.NewError("SYS", "Logger for grpc-server is required")
	ErrServerServicesNotFound       = errors.NewError("SYS", "Services for grpc-server is empty")

	ErrGatewayURIIsRequired          = errors.NewError("SYS", "URI for grpc-gateway is required")
	ErrGatewayStopChanIsRequired     = errors.NewError("SYS", "StopChan for grpc-gateway is required")
	ErrGatewayLogPublisherIsRequired = errors.NewError("SYS", "Logger for grpc-gateway is required")

	ErrConnectionNotInitialized = errors.NewError("66948d10-001", "Grpc-gateway connection is nil")
	ErrServiceDescIsNil         = errors.NewError("66948d10-002", "ServiceDesc cannot be nil")
	ErrServiceServerIsNil       = errors.NewError("66948d10-003", "ServiceServer cannot be nil")

	CloseConnectionGatewayErrorCode = errors.ErrorCode("66948d10-004")
	DailErrorCode                   = errors.ErrorCode("66948d10-005")
	ListenGRPCTestErrorCode         = errors.ErrorCode("66948d10-006")
	ServeGRPCServerErrorCode        = errors.ErrorCode("66948d10-007")
)

func ErrCloseConnectionGateway(cause error) error {
	errMsg := fmt.Sprintf("Fail close connection with grpc server for gateway client. Cause: '%s'", cause.Error())
	return errors.NewError(CloseConnectionGatewayErrorCode, errMsg)
}

func ErrDial(cause error) error {
	errMsg := fmt.Sprintf("Fail dial with grpc server. Cause: '%s'", cause.Error())
	return errors.NewError(DailErrorCode, errMsg)
}

func ErrListenGRPCTestFailed(cause error) error {
	errMsg := fmt.Sprintf("Fail to listen grpc test server. Cause: '%s'", cause.Error())
	return errors.NewError(ListenGRPCTestErrorCode, errMsg)
}

func ErrGRPCServerServe(cause error) error {
	errMsg := fmt.Sprintf("Error in grpc server. Cause: '%s'", cause.Error())
	return errors.NewError(ServeGRPCServerErrorCode, errMsg)
}
