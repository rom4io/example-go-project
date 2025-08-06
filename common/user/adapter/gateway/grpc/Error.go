package commonUserGrpcGateway

import (
	"context"
	commonUserEntity "example_project/common/user/domain/entity/user"
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
	"fmt"
)

var (
	ErrGRPCBaseGatewayRequired = errors.NewError("SYS", "GRPCBaseGateway is required")
	ErrLogPublisherIsRequired  = errors.NewError("SYS", "Logger is required")
)

var (
	GetUserByIDGRPCRequestFailedErrCode   = errors.ErrorCode("ef002e27-001")
	ResponseConversionUserToEntityErrCode = errors.ErrorCode("ef002e27-002")
)

type errorProcessor struct {
	logPublisher loggerInterface.Logger
}

func (p *errorProcessor) LogAndReturnErrGetUserByIDGRPCRequestFailed(ctx context.Context, userID *commonUserEntity.UserID, cause error) error {
	detailErrMsg := fmt.Sprintf("Request to get user by ID %q was failed with error %q", userID, cause)
	detailError := errors.NewError(GetUserByIDGRPCRequestFailedErrCode, detailErrMsg)
	p.logPublisher.Error(ctx, detailError)

	return detailError
}

func (p *errorProcessor) LogAndReturnErrConvertUserResponseToEntity(ctx context.Context, userID *commonUserEntity.UserID, cause error) error {
	detailErrMsg := fmt.Sprintf("Conversion user by ID %q to entity was failed with error %q", userID, cause)
	detailError := errors.NewError(ResponseConversionUserToEntityErrCode, detailErrMsg)
	p.logPublisher.Error(ctx, detailError)

	return detailError
}
