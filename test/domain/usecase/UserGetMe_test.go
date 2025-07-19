package userUseCaseTest

import (
	"example_project/boundary/dto"
	userEntity "example_project/domain/entity/user"
	userUseCase "example_project/domain/usecase"
	"example_project/infrastructure/errors"
	"example_project/test/domain/entity/entityStub"
	"example_project/test/domain/usecase/stub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserGetMeShould struct {
	suite.Suite
	*userUseCaseTestCommon

	userResponseDTO *dto.UserResponseDTO
	user            *userEntity.User
}

func TestUserGetMeShould(t *testing.T) {
	suite.Run(t, &UserGetMeShould{
		userUseCaseTestCommon: &userUseCaseTestCommon{},
	})
}

func (s *UserGetMeShould) SetupTest() {
	s.SetupUseCase()
	s.userResponseDTO = stub.GetRandomUserResponseDTO()
	s.user = entityStub.GetFullCompletedUser()
}

func (s *UserGetMeShould) TestGetMe_EmptyUserID_ReturnError() {
	expectedError := userUseCase.ErrUserIDIsRequired
	user, err := s.userUseCase.GetMe(s.ctx, "")

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserGetMeShould) TestGetMe_RepoError_ReturnError() {
	expectedUserID := userEntity.NewUserID()
	expectedError := errors.NewError("123", "123")
	s.userRepoMock.On("GetUserByID", s.ctx, expectedUserID).Return(nil, expectedError)

	user, err := s.userUseCase.GetMe(s.ctx, expectedUserID.String())

	assert.Nil(s.T(), user)
	assert.Equal(s.T(), expectedError, err)
}

func (s *UserGetMeShould) TestGetMe_Valid_ReturnUser() {
	expectedUserID := userEntity.NewUserID()
	s.userRepoMock.On("GetUserByID", s.ctx, expectedUserID).Return(s.user, nil)
	user, err := s.userUseCase.GetMe(s.ctx, expectedUserID.String())

	assert.Nil(s.T(), err)
	assert.EqualValues(s.T(), s.user, user)
}
