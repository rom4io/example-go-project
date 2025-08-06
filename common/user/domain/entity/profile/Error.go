package commonProfileEntity

import "example_project/infrastructure/errors"

var (
	ErrProfileIDIsRequired = errors.NewError("4f92d1ae-001", "ProfileID is required")
)
