package passwordEntityTest

import (
	passwordEntity "example_project/domain/entity/user/password"
	"testing"

	commonTesting "example_project/infrastructure/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type PasswordBuilderShould struct {
	suite.Suite
}

func TestPasswordBuilderShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(PasswordBuilderShould))
}

func (s *PasswordBuilderShould) TestBuild_NoParams_ReturnErrors() {
	password, err := passwordEntity.NewBuilder().Build()

	expectedErrors := []error{
		passwordEntity.ErrPasswordHashIsRequired,
		passwordEntity.ErrPasswordSaltIsRequired,
	}

	assert.Nil(s.T(), password)
	commonTesting.AssertErrors(s.T(), err, expectedErrors)
}

func (s *PasswordBuilderShould) TestBuild_OnlyRequiredParams_ReturnPassword() {
	expectedHash := passwordEntity.Hash("hash")
	expectedSalt := passwordEntity.Salt("salt")

	password, err := passwordEntity.NewBuilder().
		Hash(expectedHash).
		Salt(expectedSalt).
		Build()

	assert.Nil(s.T(), err)
	require.NotNil(s.T(), password)
	assert.EqualValues(s.T(), expectedHash, password.Hash())
	assert.EqualValues(s.T(), expectedSalt, password.Salt())
}

func (s *PasswordBuilderShould) TestBuild_AllParams_ReturnPassword() {
	expectedHash := passwordEntity.Hash("hash")
	expectedSalt := passwordEntity.Salt("salt")

	password, err := passwordEntity.NewBuilder().
		Hash(expectedHash).
		Salt(expectedSalt).
		Build()

	assert.Nil(s.T(), err)
	require.NotNil(s.T(), password)
	assert.EqualValues(s.T(), expectedHash, password.Hash())
	assert.EqualValues(s.T(), expectedSalt, password.Salt())
}
