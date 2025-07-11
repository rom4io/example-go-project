package profileEntityTest

import (
	"example_project/domain/entity/user/profile"
	"testing"

	commonTesting "example_project/infrastructure/testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type FullNameShould struct {
	suite.Suite
}

func TestFullNameShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(FullNameShould))
}

func (s *FullNameShould) TestFullName_WithoutLastNameAndFirstName_ReturnEmpty() {
	profile := profileEntity.NewEmptyProfile()

	fullName := profile.FullName()
	require.Empty(s.T(), fullName)
}

func (s *FullNameShould) TestFullName_SetLastName_ReturnFullName() {
	profile := profileEntity.NewEmptyProfile()

	expectedLastName := commonTesting.RandomDefaultStr()
	err := profile.SetLastName(expectedLastName)
	require.NoError(s.T(), err)

	fullName := profile.FullName()
	require.Equal(s.T(), expectedLastName, fullName)
}

func (s *FullNameShould) TestFullName_SetFirstName_ReturnFullName() {
	profile := profileEntity.NewEmptyProfile()

	expectedFirstName := commonTesting.RandomDefaultStr()
	err := profile.SetFirstName(expectedFirstName)
	require.NoError(s.T(), err)

	fullName := profile.FullName()
	require.Equal(s.T(), expectedFirstName, fullName)
}

func (s *FullNameShould) TestFullName_SetFirstNameAndLastName_ReturnFullName() {
	profile := profileEntity.NewEmptyProfile()

	expectedFirstName := commonTesting.RandomDefaultStr()
	err := profile.SetFirstName(expectedFirstName)
	require.NoError(s.T(), err)

	expectedLastName := commonTesting.RandomDefaultStr()
	err = profile.SetLastName(expectedLastName)
	require.NoError(s.T(), err)

	expectedFullName := expectedFirstName + " " + expectedLastName

	fullName := profile.FullName()
	require.Equal(s.T(), expectedFullName, fullName)
}
