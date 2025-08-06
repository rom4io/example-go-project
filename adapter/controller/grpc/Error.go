package userGRPC

import (
	"context"
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
	"fmt"
)

var (
	ErrUserEventDrivenRepositoryIsRequired = errors.NewError("SYS", "UserEventDrivenRepository is required")
	ErrLogPublisherIsRequired              = errors.NewError("SYS", "Logger is required")
)

var (
	ErrCannotConvertUserToResponse = errors.NewErrorWithLevel("ec1c7ecc-001", "Cannot convert user to response", errors.Levels.Info())
	ErrIllegalUserID               = errors.NewErrorWithLevel("ec1c7ecc-002", "Illegal userID", errors.Levels.Info())
)

type errorProcessor struct {
	logger loggerInterface.Logger
}

func (p *errorProcessor) LogAndReturnErrCannotConvertUserToResponse(ctx context.Context, userID string, cause error) error {
	detailErrMsg := fmt.Sprintf("Cannot convert user with ID: '%s' to response. Cause: %s", userID, cause.Error())
	detailError := errors.NewError(ErrCannotConvertUserToResponse.Code(), detailErrMsg)
	p.logger.Error(ctx, detailError)

	return ErrCannotConvertUserToResponse
}

func (p *errorProcessor) LogAndReturnErrIllegalUserID(ctx context.Context, userID string, cause error) error {
	detailErrMsg := fmt.Sprintf("Illegal userID: '%s'. Cause: %s", userID, cause.Error())
	detailError := errors.NewError(ErrIllegalUserID.Code(), detailErrMsg)
	p.logger.Error(ctx, detailError)

	return ErrIllegalUserID
}
