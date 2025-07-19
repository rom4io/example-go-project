package userUseCaseTest

import (
	"example_project/boundary/dto"
	userEntity "example_project/domain/entity/user"
	"example_project/domain/entity/user/spec"
	userUseCase "example_project/domain/usecase"
	"example_project/infrastructure/errors"
	"example_project/test/domain/entity/entityStub"
	"example_project/test/domain/usecase/stub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserGetByIDShould struct {
	suite.Suite
	*userUseCaseTestCommon

	userResponseDTO *dto.UserResponseDTO
	user            *userEntity.User
}

func TestUserGetByIDShould(t *testing.T) {
	suite.Run(t, &UserGetByIDShould{
		userUseCaseTestCommon: &userUseCaseTestCommon{},
	})
}

func (s *UserGetByIDShould) SetupTest() {
	s.SetupUseCase()
	s.userResponseDTO = stub.GetRandomUserResponseDTO()
	s.user = entityStub.GetFullCompletedUser()
}

func (s *UserGetByIDShould) TestGetByID_EmptyExecutor_ReturnError() {
	expectedError := userUseCase.ErrPermissionDenied
	user, err := s.userUseCase.GetUserByID(s.ctx, "123", "")

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserGetByIDShould) TestGetByID_EmptyUserID_ReturnError() {
	expectedError := userUseCase.ErrUserIDIsRequired
	user, err := s.userUseCase.GetUserByID(s.ctx, "", spec.UserRoles.Admin().String())

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserGetByIDShould) TestGetByID_RepoError_ReturnError() {
	expectedUserID := userEntity.NewUserID()
	expectedError := errors.NewError("123", "123")
	s.userRepoMock.On("GetUserByID", s.ctx, expectedUserID).Return(nil, expectedError)

	user, err := s.userUseCase.GetUserByID(s.ctx, expectedUserID.String(), spec.UserRoles.Admin().String())

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserGetByIDShould) TestGetByID_Valid_ReturnUser() {
	expectedUserID := userEntity.NewUserID()
	s.userRepoMock.On("GetUserByID", s.ctx, expectedUserID).Return(s.user, nil)
	user, err := s.userUseCase.GetUserByID(s.ctx, expectedUserID.String(), spec.UserRoles.Admin().String())

	assert.Nil(s.T(), err)
	assert.EqualValues(s.T(), s.user, user)
}
