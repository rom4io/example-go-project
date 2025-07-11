package passwordEntityTest

import (
	passwordEntity "example_project/domain/entity/user/password"
	"example_project/test/domain/entity/entityStub"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type NewPasswordShould struct {
	suite.Suite
}

func TestNewPasswordShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(NewPasswordShould))
}

func (s *NewPasswordShould) TestNewPassword_PlainTextPasswordIsEmpty_ReturnError() {
	password, err := passwordEntity.NewPassword("", entityStub.GetPasswordGlobalSalt())

	assert.Nil(s.T(), password)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrPlainTextPasswordIsRequired)
}

func (s *NewPasswordShould) TestNewPassword_GlobalSaltIsEmpty_ReturnError() {
	password, err := passwordEntity.NewPassword("123password", "")

	assert.Nil(s.T(), password)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrGlobalSaltIsRequired)
}

func (s *NewPasswordShould) TestNewPassword_SmallPassword_ReturnError() {
	password, err := passwordEntity.NewPassword("aa123", entityStub.GetPasswordGlobalSalt())

	assert.Nil(s.T(), password)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrShortPassword)
}

func (s *NewPasswordShould) TestNewPassword_LongPassword_ReturnError() {
	plainTextPassword := "aaaaaa123456789012345678901aaaaaa123456789012345678901aaaaaa123456789012345678901"

	password, err := passwordEntity.NewPassword(plainTextPassword, entityStub.GetPasswordGlobalSalt())

	assert.Nil(s.T(), password)
	assert.ErrorIs(s.T(), err, passwordEntity.ErrTooLongPassword)
}

func (s *NewPasswordShould) TestNewPassword_ContainsProhibitedSymbols_ReturnError() {
	plainTextPasswords := []string{
		"12paпа!@#$%^&роль)[]",
		"pass12!#'%^\"*(){}[]",
		"!@#$%^&*(`}[]pass12",
	}

	for _, plainTextPassword := range plainTextPasswords {
		password, err := passwordEntity.NewPassword(plainTextPassword, entityStub.GetPasswordGlobalSalt())
		assert.Nil(s.T(), password)
		assert.ErrorIs(s.T(), err, passwordEntity.ErrPasswordContainsProhibitedSymbols)
	}
}

func (s *NewPasswordShould) TestNewPassword_NotContainsRequiredSymbols_ReturnError() {
	plainTextPasswords := []string{
		"1234567",
		"password",
	}

	for _, plainTextPassword := range plainTextPasswords {
		password, err := passwordEntity.NewPassword(plainTextPassword, entityStub.GetPasswordGlobalSalt())
		assert.Nil(s.T(), password)
		assert.ErrorIs(s.T(), err, passwordEntity.ErrPasswordNotContainRequiredSymbols)
	}
}

func (s *NewPasswordShould) TestNewPassword_AllParamsAreValid_ReturnPassword() {
	plainTextPasswords := []string{
		"12pass!@#$%^&*(){}[]",
		"pass12!@#$%^&*(){}[]",
		"!@#$%^&*(){}[]pass12",
		"!@#$%^&*(){}[]12pass",
		"}d)bMq8rjB0QCXFox%",
		"}d)4Mq_rjB-QCXFox%",
	}

	for _, plainTextPassword := range plainTextPasswords {
		password, err := passwordEntity.NewPassword(plainTextPassword, entityStub.GetPasswordGlobalSalt())
		assert.NoError(s.T(), err)
		require.NotNil(s.T(), password)
		assert.NotEmpty(s.T(), password.Salt())
		assert.NotEmpty(s.T(), password.Hash())
	}
}

func (s *NewPasswordShould) TestNewPassword_PlainTextPasswordWithSpaces_ReturnPassword() {
	password, err := passwordEntity.NewPassword("   123password   ", entityStub.GetPasswordGlobalSalt())

	assert.NoError(s.T(), err)
	require.NotNil(s.T(), password)
	assert.NotEmpty(s.T(), password.Salt())
	assert.NotEmpty(s.T(), password.Hash())
}
