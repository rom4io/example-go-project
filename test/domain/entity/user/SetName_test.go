package userEntityTest

import (
	"example_project/domain/entity/user/profile"
	"example_project/test/domain/entity/entityStub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type UserSetNameShould struct {
	suite.Suite
}

func TestUserSetNameShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserSetNameShould))
}

func (s *UserSetNameShould) TestSetFirstName_EmptyName_ReturnError() {
	user := entityStub.GetEmptyUser()

	expectedFirstName := "FirstName"
	err := user.SetFirstName(expectedFirstName)
	require.NoError(s.T(), err)
	require.Equal(s.T(), expectedFirstName, user.Profile().FirstName())

	err = user.SetFirstName("")
	require.ErrorIs(s.T(), err, profileEntity.ErrFirstNameIsRequired)
	assert.Equal(s.T(), expectedFirstName, user.Profile().FirstName())
}

func (s *UserSetNameShould) TestSetFirstName_ValidName_ReturnNoError() {
	user := entityStub.GetEmptyUser()

	expectedFirstName1 := "MyName1"
	err := user.SetFirstName(expectedFirstName1)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedFirstName1, user.Profile().FirstName())

	expectedFirstName2 := "MyName2"
	err = user.SetFirstName(expectedFirstName2)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedFirstName2, user.Profile().FirstName())
}

func (s *UserSetNameShould) TestSetLastName_EmptyName_ReturnError() {
	user := entityStub.GetEmptyUser()

	expectedLastName := "LastName"
	err := user.SetLastName(expectedLastName)
	require.NoError(s.T(), err)
	require.Equal(s.T(), expectedLastName, user.Profile().LastName())

	err = user.SetLastName("")
	require.ErrorIs(s.T(), err, profileEntity.ErrLastNameIsRequired)
	assert.Equal(s.T(), expectedLastName, user.Profile().LastName())
}

func (s *UserSetNameShould) TestSetLastName_ValidName_ReturnNoError() {
	user := entityStub.GetEmptyUser()

	expectedLastName1 := "MyName1"
	err := user.SetLastName(expectedLastName1)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedLastName1, user.Profile().LastName())

	expectedLastNameName2 := "MyName2"
	err = user.SetLastName(expectedLastNameName2)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedLastNameName2, user.Profile().LastName())
}
