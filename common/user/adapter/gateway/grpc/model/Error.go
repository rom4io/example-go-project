package commonUserGRPCGatewayModel

import "example_project/infrastructure/errors"

var (
	ErrUserResponseIsRequired    = errors.NewError("77009327-001", "User response is required")
	ErrProfileResponseIsRequired = errors.NewError("77009327-002", "Profile response is required")
	ErrUsersResponseIsRequired   = errors.NewError("77009327-003", "Users response is required")
)
