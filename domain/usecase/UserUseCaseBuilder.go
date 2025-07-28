package userUseCase

import (
	repositoryInterface "example_project/boundary/repository"
	"example_project/infrastructure/errors"
	jwtServiceInterface "example_project/infrastructure/jwtService/interface"
)

type Builder struct {
	userUseCase *UserUseCase
	errors      *errors.Errors
}

func NewBuilder() *Builder {
	return &Builder{
		userUseCase: &UserUseCase{},
		errors:      errors.NewErrors(),
	}
}

func (b *Builder) UserRepository(userRepo repositoryInterface.UserRepository) *Builder {
	b.userUseCase.userRepo = userRepo
	return b
}

func (b *Builder) JWTService(jwtService jwtServiceInterface.JWTService) *Builder {
	b.userUseCase.jwtService = jwtService
	return b
}

func (b *Builder) Build() (*UserUseCase, error) {
	b.checkRequiredFields()
	if b.errors.IsPresent() {
		return nil, b.errors
	}

	return b.userUseCase, nil
}

func (b *Builder) checkRequiredFields() {
	if b.userUseCase.userRepo == nil {
		b.errors.AddError(ErrUserRepoIsRequired)
	}
	if b.userUseCase.jwtService == nil {
		b.errors.AddError(ErrJWTServiceIsRequired)
	}
}
