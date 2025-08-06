package userGRPC

import (
	"context"
	"example_project/adapter/controller/grpc/model"
	repositoryInterface "example_project/boundary/repository"
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	userEntity "example_project/domain/entity/user"
)

type UserEventDrivenController struct {
	commonUserProto.UnimplementedUserEventDrivenServiceServer
	userEventDrivenRepository repositoryInterface.UserEventDrivenRepository
	errProcessor              *errorProcessor
}

func (c *UserEventDrivenController) GetUserByID(
	ctx context.Context,
	request *commonUserProto.GetByIDRequest,
) (
	*commonUserProto.GetUserResponse, error,
) {
	userID, err := userEntity.UserIDFrom(request.UserID)
	if err != nil {
		err = c.errProcessor.LogAndReturnErrIllegalUserID(ctx, request.UserID, err)
		return nil, err
	}

	user, err := c.userEventDrivenRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	response, err := userGRPCModel.ToGetUserResponse(user)
	if err != nil {
		err = c.errProcessor.LogAndReturnErrCannotConvertUserToResponse(ctx, request.UserID, err)
		return nil, err
	}

	return response, nil
}
