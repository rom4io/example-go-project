package userRest

import (
	usecaseInterface "example_project/boundary/domain/usecase"
	"example_project/infrastructure/errors"
	loggerInterface "example_project/infrastructure/logger/interface"
)

type UserControllerBuilder struct {
	controller *UserController
	errors     *errors.Errors
}

func NewBuilder() *UserControllerBuilder {
	return &UserControllerBuilder{
		controller: &UserController{},
		errors:     errors.NewErrors(),
	}
}

func (b *UserControllerBuilder) Logger(logger loggerInterface.Logger) *UserControllerBuilder {
	b.controller.logger = logger
	return b
}

func (b *UserControllerBuilder) UserUseCase(userUseCase usecaseInterface.UserUseCaseInterface) *UserControllerBuilder {
	b.controller.userUseCase = userUseCase
	return b
}

func (b *UserControllerBuilder) Build() (*UserController, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	b.fillDefaultFields()
	return b.controller, nil
}

func (b *UserControllerBuilder) checkRequiredFields() {
	if b.controller.userUseCase == nil {
		b.errors.AddError(errors.NewError("SYS", "UserControllerBuilder: userUseCase  is required"))
	}
	if b.controller.logger == nil {
		b.errors.AddError(errors.NewError("SYS", "UserControllerBuilder: logger  is required"))
	}
}

func (b *UserControllerBuilder) fillDefaultFields() {}
