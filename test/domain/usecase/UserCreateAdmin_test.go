package userUseCaseTest

import (
	commonTesting "example_project/infrastructure/testing"
	"example_project/test/domain/usecase/stub"
	"github.com/stretchr/testify/mock"
	"testing"

	userUseCase "example_project/domain/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserCreateShould struct {
	suite.Suite
	*userUseCaseTestCommon
}

func TestUserCreateShould(t *testing.T) {
	suite.Run(t, &UserCreateShould{
		userUseCaseTestCommon: &userUseCaseTestCommon{},
	})
}

func (s *UserCreateShould) SetupTest() {
	s.SetupUseCase()
}

func (s *UserCreateShould) TestCreate_EmptyEmail_ReturnError() {
	incomingCreateUserDTO := stub.GetCrateUserDTOWithoutEmail()

	user, err := s.userUseCase.CreateAdmin(s.ctx, incomingCreateUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrEmailIsRequired, err)
}

func (s *UserCreateShould) TestCreate_EmptyPassword_ReturnError() {
	incomingCreateUserDTO := stub.GetCrateUserDTOWithoutPassword()

	user, err := s.userUseCase.CreateAdmin(s.ctx, incomingCreateUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrPasswordIsRequired, err)
}

func (s *UserCreateShould) TestCreate_SaveError_ReturnError() {
	incomingCreateUserDTO := stub.GetRandomCrateUserDTO()
	expectedError := commonTesting.RandomError()

	s.userRepoMock.On("Save", s.ctx, mock.AnythingOfType("*userEntity.User")).Return(expectedError)

	user, err := s.userUseCase.CreateAdmin(s.ctx, incomingCreateUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserCreateShould) TestCreate_Valid_ReturnUser() {
	incomingCreateUserDTO := stub.GetRandomCrateUserDTO()

	s.userRepoMock.On("Save", s.ctx, mock.AnythingOfType("*userEntity.User")).Return(nil)

	responseDTO, err := s.userUseCase.CreateAdmin(s.ctx, incomingCreateUserDTO)

	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), responseDTO)
	assert.NotEmpty(s.T(), responseDTO)
	assert.Equal(s.T(), incomingCreateUserDTO.FirstName, responseDTO.User.Profile().FirstName())
	assert.Equal(s.T(), incomingCreateUserDTO.LastName, responseDTO.User.Profile().LastName())
}
