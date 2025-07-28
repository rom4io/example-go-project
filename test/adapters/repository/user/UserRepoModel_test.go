package userRepoTest

import (
	userRepoModel "example_project/adapter/repository/model"
	"example_project/test/domain/entity/entityStub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserRepoModelShould struct {
	suite.Suite
}

func TestUserRepoModel(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserRepoModelShould))
}

func (s *UserRepoModelShould) TestUserToEntity_FullUser_NoError() {
	expectedUser := entityStub.GetFullCompletedUser()
	expectedUserModel := userRepoModel.UserToModel(expectedUser)

	actualUser, err := userRepoModel.UserToEntity(expectedUserModel)

	assert.Equal(s.T(), expectedUser, actualUser)
	assert.NoError(s.T(), err)
}

func (s *UserRepoModelShould) TestUserToEntity_NotFullUser_NoError() {
	expectedUser := entityStub.GetEmptyUser()
	expectedUserModel := userRepoModel.UserToModel(expectedUser)

	actualUser, err := userRepoModel.UserToEntity(expectedUserModel)

	assert.Equal(s.T(), expectedUser, actualUser)
	assert.NoError(s.T(), err)
}
