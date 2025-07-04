package userRepo

import (
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
)

type Builder struct {
	userRepo *UserRepo
	errors   *errors.Errors
}

func NewBuilder() *Builder {
	return &Builder{
		userRepo: &UserRepo{},
		errors:   errors.NewErrors(),
	}
}

func (b *Builder) Logger(logger loggerInterface.Logger) *Builder {
	b.userRepo.logger = logger
	return b
}

func (b *Builder) Build() (*UserRepo, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.userRepo, nil
}

func (b *Builder) checkRequiredFields() {
	if b.userRepo.logger == nil {
		b.errors.AddError(ErrLoggerIsRequired)
	}
}
