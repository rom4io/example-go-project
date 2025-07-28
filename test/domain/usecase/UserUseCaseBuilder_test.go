package userUseCaseTest

import (
	userUseCase "example_project/domain/usecase"
	jwtservice "example_project/infrastructure/jwtService/test"
	"example_project/test/adapters/repository/user/mock"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserUseCaseBuilderShould struct {
	suite.Suite
}

func TestUserUseCaseBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserUseCaseBuilderShould))
}

func (s *UserUseCaseBuilderShould) TestBuild_ValidParams_ReturnUseCase() {
	actualUserUseCase, err := userUseCase.NewBuilder().
		UserRepository(repoMock.GetUserRepository()).
		JWTService(jwtservice.NewJWTServiceMock()).
		Build()

	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), actualUserUseCase)
}
