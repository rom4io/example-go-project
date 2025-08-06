package userGRPCModel

import "example_project/infrastructure/errors"

var (
	ErrUserIsRequired = errors.NewError("5325f03e-001", "Cannot convert user. Reason: user is nil")
)
