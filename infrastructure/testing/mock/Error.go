package commonMock

import "example_project/infrastructure/errors"

var (
	ErrCannotCastResult = errors.NewError("955fd685-001", "Cannot cast expected mock result")
)
