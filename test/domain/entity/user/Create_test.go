package userEntityTest

import (
	userEntity "example_project/domain/entity/user"
	"example_project/domain/entity/user/spec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserCreateByRoleShould struct {
	suite.Suite
}

func TestUserCreationShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserCreateByRoleShould))
}

func (s *UserCreateByRoleShould) TestCreateByRole_Valid_ReturnUser() {
	userRole := spec.UserRoles.Customer()

	actualUser, err := userEntity.CreateByRole(userRole)

	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), actualUser)
	assert.NotNil(s.T(), actualUser.ID())
	assert.NotNil(s.T(), actualUser.Profile())
	assert.NotNil(s.T(), actualUser.CreatedAt())

	actualPassword, exists := actualUser.Password()
	assert.False(s.T(), exists)
	assert.NotNil(s.T(), actualPassword)
	assert.Empty(s.T(), actualPassword.Hash())

	actualEmail, exists := actualUser.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := actualUser.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)

	actualRole := actualUser.Role()
	assert.Equal(s.T(), actualRole, userRole)
}
