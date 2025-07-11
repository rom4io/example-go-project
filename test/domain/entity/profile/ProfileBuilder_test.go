package profileEntityTest

import (
	profileEntity "example_project/domain/entity/user/profile"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ProfileBuilderShould struct {
	suite.Suite
}

func TestProfileBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ProfileBuilderShould))
}

func (s *ProfileBuilderShould) TestBuild_WithoutParams_ReturnDefaultProfile() {
	actualProfile := profileEntity.NewBuilder().Build()

	assert.NotNil(s.T(), actualProfile)
	assert.NotNil(s.T(), actualProfile.ID())
	assert.Empty(s.T(), actualProfile.FirstName())
	assert.Empty(s.T(), actualProfile.LastName())
	assert.Empty(s.T(), actualProfile.Patronymic())
	assert.Empty(s.T(), actualProfile.FullName())
}

func (s *ProfileBuilderShould) TestBuild_WithoutID_ReturnProfileWithGeneratedID() {
	expectedFirstName := "First Name"
	expectedLastName := "Last Name"
	expectedPatronymic := "Patronymic"

	actualProfile := profileEntity.NewBuilder().
		FirstName(expectedFirstName).
		LastName(expectedLastName).
		Patronymic(expectedPatronymic).
		Build()

	assert.NotNil(s.T(), actualProfile)
	assert.NotNil(s.T(), actualProfile.ID())
	assert.Equal(s.T(), expectedFirstName, actualProfile.FirstName())
	assert.Equal(s.T(), expectedLastName, actualProfile.LastName())
	assert.Equal(s.T(), expectedPatronymic, actualProfile.Patronymic())
}

func (s *ProfileBuilderShould) TestBuild_AllParams_ReturnProfile() {
	expectedID := profileEntity.NewProfileID()
	expectedFirstName := "First Name"
	expectedLastName := "Last Name"
	expectedPatronymic := "Patronymic"

	actualProfile := profileEntity.NewBuilder().
		ID(expectedID).
		FirstName(expectedFirstName).
		LastName(expectedLastName).
		Patronymic(expectedPatronymic).
		Build()

	assert.NotNil(s.T(), actualProfile)
	assert.EqualValues(s.T(), expectedID, actualProfile.ID())
	assert.Equal(s.T(), expectedFirstName, actualProfile.FirstName())
	assert.Equal(s.T(), expectedLastName, actualProfile.LastName())
	assert.Equal(s.T(), expectedPatronymic, actualProfile.Patronymic())
}

func (s *ProfileBuilderShould) TestNewEmptyProfile_ReturnDefaultProfile() {
	actualProfile := profileEntity.NewEmptyProfile()

	assert.NotNil(s.T(), actualProfile)
	assert.NotNil(s.T(), actualProfile.ID())
	assert.Empty(s.T(), actualProfile.FirstName())
	assert.Empty(s.T(), actualProfile.LastName())
	assert.Empty(s.T(), actualProfile.Patronymic())
	assert.Empty(s.T(), actualProfile.FullName())
}
