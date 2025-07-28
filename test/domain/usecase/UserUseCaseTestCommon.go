package userUseCaseTest

import (
	"context"
	userUseCase "example_project/domain/usecase"
	jwtservice "example_project/infrastructure/jwtService/test"
	repoMock "example_project/test/adapters/repository/user/mock"
)

type userUseCaseTestCommon struct {
	userUseCase *userUseCase.UserUseCase

	userRepoMock *repoMock.UserRepositoryMock

	ctx context.Context
}

func (c *userUseCaseTestCommon) SetupUseCase() {
	c.ctx = context.Background()
	c.userRepoMock = repoMock.GetUserRepository()

	userUC, err := userUseCase.NewBuilder().
		UserRepository(c.userRepoMock).
		JWTService(jwtservice.NewJWTServiceMock()).
		Build()
	if err != nil {
		panic(err)
	}
	c.userUseCase = userUC
}
