package commonUserSpec

import (
	"example_project/infrastructure/errors"
	"fmt"
)

var (
	UnsupportedUserRoleErrorCode errors.ErrorCode = "f125e0af-001"
)

func ErrUnsupportedUserRole(unsupportedUserRole string) *errors.Error {
	errMessage := fmt.Sprintf("Unsupported UserRole = '%s'", unsupportedUserRole)
	return errors.NewError(UnsupportedUserRoleErrorCode, errMessage)
}
