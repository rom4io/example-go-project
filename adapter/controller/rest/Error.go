package userRest

import (
	"example_project/infrastructure/errors"
	"fmt"
)

var (
	ErrURLParamsIsEmpty             = errors.NewError("62106aaa-001", "URL Params is empty")
	ErrParseURLParams               = errors.NewError("62106aaa-002", "Can't parse url params")
	ErrParseCtxParams               = errors.NewError("62106aaa-004", "Can't parse ctx params")
	ParameterNotFoundByKeyErrorCode = errors.ErrorCode("62106aaa-003")
)

func ErrParameterNotFoundByKey(key string) error {
	errMsg := fmt.Sprintf("Parameter not found by key. Key = %q", key)
	return errors.NewError(ParameterNotFoundByKeyErrorCode, errMsg)
}
