package userEntityTest

import (
	userEntity "example_project/domain/entity/user"
	"example_project/domain/entity/user/profile"
	"example_project/domain/entity/user/spec"
	entityStub "example_project/test/domain/entity/entityStub"
	"testing"

	commonTesting "example_project/infrastructure/testing"

	commonTime "example_project/infrastructure/tools/time"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type UserBuilderShould struct {
	suite.Suite
}

func TestUserBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserBuilderShould))
}

func (s *UserBuilderShould) TestBuild_WithoutParams_ReturnError() {
	expectedErrors := []error{
		userEntity.ErrAgreementIsRequired,
		userEntity.ErrProfileIsRequired,
		userEntity.ErrRoleIsRequired,
	}

	actualUser, err := userEntity.NewBuilder().Build()

	assert.Nil(s.T(), actualUser)
	commonTesting.AssertErrors(s.T(), err, expectedErrors)
}

func (s *UserBuilderShould) TestBuild_OnlyRequiredParams_ReturnUser() {
	expectedProfile := profileEntity.NewEmptyProfile()
	expectedAgreement := entityStub.GetEmptyAgreement()
	expectedRole := spec.UserRoles.Customer()

	actualUser, err := userEntity.NewBuilder().
		Profile(expectedProfile).
		Role(expectedRole).
		Agreement(expectedAgreement).
		Build()
	require.NoError(s.T(), err)
	assert.NotNil(s.T(), actualUser)

	agreement, _ := actualUser.Agreement()
	assert.NotNil(s.T(), actualUser.ID())
	assert.NotNil(s.T(), actualUser.CreatedAt())
	assert.NotNil(s.T(), actualUser.Profile())

	assert.EqualValues(s.T(), *expectedProfile, actualUser.Profile())
	assert.EqualValues(s.T(), *expectedAgreement, agreement)

	actualPassword, exists := actualUser.Password()
	assert.False(s.T(), exists)
	assert.NotNil(s.T(), actualPassword)
	assert.Empty(s.T(), actualPassword.Hash())

	actualEmail, exists := actualUser.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	nonActivatedActualEmail, exists := actualUser.NonActivatedEmail()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), nonActivatedActualEmail)

	actualEmails, exists := actualUser.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)

	actualRole := actualUser.Role()
	assert.Greater(s.T(), len(actualRole), 0)
	assert.Equal(s.T(), expectedRole, actualRole)
}

func (s *UserBuilderShould) TestBuild_AllParam_ReturnUser() {
	expectedID := entityStub.GetUserID()
	expectedProfile := entityStub.GetFullProfile()
	expectedPassword := entityStub.GetPassword()
	expectedEmail := entityStub.GetActivatedUserEmails()
	expectedAgreement := entityStub.GetAgreement()
	expectedCreatedAt := commonTime.FromUnixNano(999987654321)
	expectedRole := spec.UserRoles.Customer()
	actualUser, err := userEntity.NewBuilder().
		ID(expectedID).
		Profile(expectedProfile).
		Role(expectedRole).
		Password(expectedPassword).
		Email(expectedEmail).
		Agreement(expectedAgreement).
		CreatedAt(expectedCreatedAt).
		Build()

	require.NoError(s.T(), err)
	assert.NotNil(s.T(), actualUser)
	assert.EqualValues(s.T(), expectedID, actualUser.ID())
	assert.EqualValues(s.T(), *expectedProfile, actualUser.Profile())
	assert.EqualValues(s.T(), expectedCreatedAt, actualUser.CreatedAt())

	actualAgreement, _ := actualUser.Agreement()
	assert.EqualValues(s.T(), *expectedAgreement, actualAgreement)

	actualPassword, exists := actualUser.Password()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), *expectedPassword, actualPassword)

	actualEmail, exists := actualUser.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedEmail.ActivatedEmail(), actualEmail)

	nonActivatedActualEmail, exists := actualUser.NonActivatedEmail()
	assert.False(s.T(), exists)
	assert.EqualValues(s.T(), expectedEmail.NonActivatedEmail(), nonActivatedActualEmail)

	actualEmails, exists := actualUser.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)

	actualRole := actualUser.Role()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedRole, actualRole)
}
