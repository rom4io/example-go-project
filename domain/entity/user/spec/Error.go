package spec

import (
	"fmt"

	"example_project/infrastructure/errors"
)

var (
	UnsupportedUserRoleErrorCode errors.ErrorCode = "80ebcff6-001"
)

func ErrUnsupportedUserRole(unsupportedUserRole string) *errors.Error {
	errMessage := fmt.Sprintf("Unsupported UserRole = '%s'", unsupportedUserRole)
	return errors.NewError(UnsupportedUserRoleErrorCode, errMessage)
}
