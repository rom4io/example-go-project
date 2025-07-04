package userRepo

import "example_project/infrastructure/errors"

var (
	ErrLoggerIsRequired = errors.NewError("SYS", "Logger is required")
)
