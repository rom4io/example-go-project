package userUseCase

import "example_project/infrastructure/errors"

var (
	ErrUserRepoIsRequired   = errors.NewError("SYS", "UserRepository is required")
	ErrJWTServiceIsRequired = errors.NewError("SYS", "jwtService is required")

	ErrEmailIsRequired         = errors.NewError("e5885cb2-001", "Email is required")
	ErrPasswordIsRequired      = errors.NewError("e5885cb2-002", "Password is required")
	ErrUserIDIsRequired        = errors.NewError("e5885cb2-003", "UserID is required")
	ErrPermissionDenied        = errors.NewError("e5885cb2-004", "Permission Denied")
	ErrUserRoleIsRequired      = errors.NewError("e5885cb2-005", "UserRole is required")
	ErrUserAgreementIsRequired = errors.NewError("e5885cb2-006", "Agreement is required")
	ErrUserIDIsInvalid         = errors.NewError("e5885cb2-007", "UserID is invalid")
)
