package commonUserGrpcGateway

import (
	"context"
	"sync"
	"time"

	commonUserGRPCGatewayModel "example_project/common/user/adapter/gateway/grpc/model"
	commonUserProto "example_project/common/user/adapter/gateway/grpc/proto"
	commonUserEntity "example_project/common/user/domain/entity/user"
	"example_project/infrastructure/grpc"
)

const CtxDeadline = 60 * time.Second

type UserEventDrivenGateway struct {
	grpcBaseGateway *grpc.BaseGRPCGateway
	protoUserClient commonUserProto.UserEventDrivenServiceClient
	errProcessor    *errorProcessor

	initOnce sync.Once
}

func (g *UserEventDrivenGateway) GetUserByID(ctx context.Context, userID *commonUserEntity.UserID) (*commonUserEntity.User, error) {
	dialCtx, cancel := context.WithTimeout(ctx, CtxDeadline)
	defer cancel()

	request := &commonUserProto.GetByIDRequest{UserID: userID.String()}
	response, err := g.getUserGRPCClient().GetUserByID(dialCtx, request)
	if err != nil {
		return nil, g.errProcessor.LogAndReturnErrGetUserByIDGRPCRequestFailed(ctx, userID, err)
	}

	user, err := commonUserGRPCGatewayModel.UserResponseToEntity(response.UserResponse)
	if err != nil {
		return nil, g.errProcessor.LogAndReturnErrConvertUserResponseToEntity(ctx, userID, err)
	}
	return user, nil

}

func (g *UserEventDrivenGateway) getUserGRPCClient() commonUserProto.UserEventDrivenServiceClient {
	g.initOnce.Do(func() {
		if g.protoUserClient == nil {
			if !g.grpcBaseGateway.IsReady() {
				time.Sleep(50 * time.Millisecond)
			}
			g.protoUserClient = commonUserProto.NewUserEventDrivenServiceClient(g.grpcBaseGateway.Connection())
		}
	})

	return g.protoUserClient
}
