package userRepoTest

import (
	userRepo "example_project/adapter/repository"
	"example_project/test/domain/entity/entityStub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *MongoContainerShould) TestGetByID_UserNotFound_ReturnError() {
	userFromDB, err := s.UserRepo.GetUserByID(s.ctx, entityStub.GetUserID())

	assert.Nil(s.T(), userFromDB)
	require.ErrorIs(s.T(), err, userRepo.ErrUserNotFound)
}

func (s *MongoContainerShould) TestInsertUser() {
	userFromDB, err := s.UserRepo.GetUserByID(s.ctx, s.savedUser.ID())
	require.NoError(s.T(), err)
	s.assertUser(s.savedUser, userFromDB)
}
