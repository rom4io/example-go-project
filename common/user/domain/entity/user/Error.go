package commonUserEntity

import "example_project/infrastructure/errors"

var (
	ErrUserIDIsRequired      = errors.NewError("d7309724-001", "User ID is required")
	ErrUserRoleIsRequired    = errors.NewError("d7309724-002", "User role is required")
	ErrUserProfileIsRequired = errors.NewError("d7309724-003", "User profile is required")
)
