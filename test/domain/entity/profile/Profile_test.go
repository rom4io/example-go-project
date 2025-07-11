package profileEntityTest

import (
	profileEntity "example_project/domain/entity/user/profile"
	"example_project/test/domain/entity/entityStub"
	"testing"

	commonTesting "example_project/infrastructure/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ProfileShould struct {
	suite.Suite
}

func TestProfileShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ProfileShould))
}

func (s *ProfileShould) TestSetFirstName_EmptyName_ReturnError() {
	actualProfile := profileEntity.NewEmptyProfile()

	err := actualProfile.SetFirstName("")
	assert.Equal(s.T(), profileEntity.ErrFirstNameIsRequired, err)
}

func (s *ProfileShould) TestSetFirstName_ValidName_NoError() {
	actualProfile := profileEntity.NewEmptyProfile()

	expectedFirstName := "MyName"
	err := actualProfile.SetFirstName(expectedFirstName)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedFirstName, actualProfile.FirstName())
}

func (s *ProfileShould) TestSetLastName_EmptyName_ReturnError() {
	actualProfile := profileEntity.NewEmptyProfile()

	err := actualProfile.SetLastName("")
	assert.Equal(s.T(), profileEntity.ErrLastNameIsRequired, err)
}

func (s *ProfileShould) TestSetLastName_ValidName_NoError() {
	actualProfile := profileEntity.NewEmptyProfile()

	expectedLastName := "Last name"
	err := actualProfile.SetLastName(expectedLastName)

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), expectedLastName, actualProfile.LastName())
}

func (s *ProfileShould) TestSetPatronymic_EmptyName_NoError() {
	actualProfile := entityStub.GetFullProfile()
	require.NotEmpty(s.T(), actualProfile.Patronymic())

	actualProfile.SetPatronymic("")
	assert.Empty(s.T(), actualProfile.Patronymic())
}

func (s *ProfileShould) TestSetPatronymic_ValidName_NoError() {
	actualProfile := profileEntity.NewEmptyProfile()

	expectedPatronymic := commonTesting.RandomDefaultStr()
	actualProfile.SetPatronymic(expectedPatronymic)

	assert.Equal(s.T(), expectedPatronymic, actualProfile.Patronymic())
}
