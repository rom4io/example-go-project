package userEntityTest

import (
	"example_project/test/domain/entity/entityStub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserSetPasswordShould struct {
	suite.Suite
}

func TestUserSetPasswordShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserSetPasswordShould))
}

func (s *UserSetPasswordShould) TestSetPassword_EmptyPassword_ReturnError() {
	user := entityStub.GetEmptyUser()

	expectedPassword := "1234567aa"
	err := user.SetPassword(expectedPassword, "123")
	assert.Nil(s.T(), err)

	actualPassword, exists := user.Password()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualPassword)
	assert.NotEmpty(s.T(), actualPassword.Hash())

	beforePasswordHash := actualPassword.Hash()

	err = user.SetPassword("", "123")
	assert.NotNil(s.T(), err)

	actualPassword, exists = user.Password()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualPassword)
	assert.Equal(s.T(), beforePasswordHash, actualPassword.Hash())
}

func (s *UserSetPasswordShould) TestSetPassword_ValidParams_AddPassword() {
	user := entityStub.GetEmptyUser()

	expectedPassword := "1234567aa"
	err := user.SetPassword(expectedPassword, "123")
	assert.Nil(s.T(), err)

	actualPassword, exists := user.Password()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualPassword)
	assert.NotEmpty(s.T(), actualPassword.Hash())
}
