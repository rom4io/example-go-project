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

type UserRegistrationShould struct {
	suite.Suite
	*userUseCaseTestCommon
}

func TestUserRegistrationShould(t *testing.T) {
	suite.Run(t, &UserRegistrationShould{
		userUseCaseTestCommon: &userUseCaseTestCommon{},
	})
}

func (s *UserRegistrationShould) SetupTest() {
	s.SetupUseCase()
}

func (s *UserRegistrationShould) TestRegistration_EmptyEmail_ReturnError() {
	registrationUserDTO := stub.GetRegistrationUserDTOWithoutEmail()

	user, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrEmailIsRequired, err)
}

func (s *UserRegistrationShould) TestRegistration_EmptyPassword_ReturnError() {
	registrationUserDTO := stub.GetRegistrationUserDTOWithoutPassword()

	user, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrPasswordIsRequired, err)
}

func (s *UserRegistrationShould) TestRegistration_EmptyRole_ReturnError() {
	registrationUserDTO := stub.GetRegistrationUserDTOWithoutRole()

	user, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrUserRoleIsRequired, err)
}

func (s *UserRegistrationShould) TestRegistration_NoAgreement_ReturnError() {
	registrationUserDTO := stub.GetRegistrationUserDTOWithoutAgreement()

	user, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), userUseCase.ErrUserAgreementIsRequired, err)
}

func (s *UserRegistrationShould) TestRegistration_SaveError_ReturnError() {
	registrationUserDTO := stub.GetRandomRegistrationUserDTO()
	expectedError := commonTesting.RandomError()

	s.userRepoMock.On("Save", s.ctx, mock.AnythingOfType("*userEntity.User")).Return(expectedError)

	user, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserRegistrationShould) TestRegistration_Valid_ReturnUser() {
	registrationUserDTO := stub.GetRandomRegistrationUserDTO()

	s.userRepoMock.On("Save", s.ctx, mock.AnythingOfType("*userEntity.User")).Return(nil)

	responseDTO, err := s.userUseCase.Registration(s.ctx, registrationUserDTO)

	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), responseDTO)
	assert.NotEmpty(s.T(), responseDTO)
	assert.Equal(s.T(), registrationUserDTO.FirstName, responseDTO.User.Profile().FirstName())
	assert.Equal(s.T(), registrationUserDTO.LastName, responseDTO.User.Profile().LastName())
}
