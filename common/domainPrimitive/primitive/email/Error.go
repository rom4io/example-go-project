package emailPrimitive

import (
	"example_project/infrastructure/errors"
)

var (
	ErrWrongEmail = errors.NewError("6dc8b6b9-001", "Wrong email format")
)
