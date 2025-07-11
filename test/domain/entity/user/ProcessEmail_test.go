package userEntityTest

import (
	userEntity "example_project/domain/entity/user"
	entityStub "example_project/test/domain/entity/entityStub"
	"testing"

	emailPrimitive "example_project/common/domainPrimitive/primitive/email"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserProcessEmailShould struct {
	suite.Suite
}

func TestUserProcessEmailShould(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserProcessEmailShould))
}

func (s *UserProcessEmailShould) TestGenerateActivateEmail_WithoutInitEmail_ReturnError() {
	user := entityStub.GetEmptyUser()

	actualEmail, exists := user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := user.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)

	verificationCode, err := user.GenerateActivateEmailCode()
	assert.Empty(s.T(), verificationCode)
	assert.Equal(s.T(), userEntity.ErrUserEmailNotExists, err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)
}

func (s *UserProcessEmailShould) TestActivateEmail_WithoutInitEmail_ReturnError() {
	user := entityStub.GetEmptyUser()

	actualEmail, exists := user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := user.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)

	err := user.ActivateEmail("123")
	assert.Equal(s.T(), userEntity.ErrUserEmailNotExists, err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)
}

func (s *UserProcessEmailShould) TestActivateEmail_EmptyVerifyCode_ReturnError() {
	nonActivatedEmail := entityStub.GetNonActivatedUserEmails()
	user, err := entityStub.GetEmptyUserBuilder().
		Email(nonActivatedEmail).
		Build()
	assert.Nil(s.T(), err)

	actualEmail, exists := user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), nonActivatedEmail.NonActivatedEmail(), actualEmails.NonActivatedEmail())

	verificationCode, err := user.GenerateActivateEmailCode()
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), verificationCode)

	err = user.ActivateEmail("")
	assert.NotNil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), nonActivatedEmail.NonActivatedEmail(), actualEmails.NonActivatedEmail())
}

func (s *UserProcessEmailShould) TestActivateEmail_NotMatchVerifyCode_ReturnError() {
	nonActivatedEmail := entityStub.GetNonActivatedUserEmails()
	user, err := entityStub.GetEmptyUserBuilder().
		Email(nonActivatedEmail).
		Build()
	assert.Nil(s.T(), err)

	actualEmail, exists := user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), nonActivatedEmail.NonActivatedEmail(), actualEmails.NonActivatedEmail())

	verificationCode, err := user.GenerateActivateEmailCode()
	assert.Nil(s.T(), err)
	assert.NotNil(s.T(), verificationCode)

	err = user.ActivateEmail("321")
	assert.NotNil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), nonActivatedEmail.NonActivatedEmail(), actualEmails.NonActivatedEmail())
}

func (s *UserProcessEmailShould) TestSetAndActivateEmail_WithoutInitEmail_ActivatedEmail() {
	user := entityStub.GetEmptyUser()

	actualEmail, exists := user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists := user.Emails()
	assert.False(s.T(), exists)
	assert.Nil(s.T(), actualEmails)

	expectedEmail, err := emailPrimitive.EmailFrom("email@email.ru")
	assert.Nil(s.T(), err)

	err = user.SetEmail(expectedEmail)
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), expectedEmail, actualEmails.NonActivatedEmail())

	verifyCode, err := user.GenerateActivateEmailCode()
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), expectedEmail, actualEmails.NonActivatedEmail())

	err = user.ActivateEmail(verifyCode)
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedEmail, actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.Empty(s.T(), actualEmails.NonActivatedEmail())
}

func (s *UserProcessEmailShould) TestSetAndActivateEmail_WithActivatedEmail_ActivatedNewEmail() {
	activatedEmail := entityStub.GetActivatedUserEmails()
	user, err := entityStub.GetEmptyUserBuilder().
		Email(activatedEmail).
		Build()
	assert.Nil(s.T(), err)

	expectedActivatedEmail := activatedEmail.ActivatedEmail()

	actualEmail, exists := user.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedActivatedEmail, actualEmail)

	actualEmails, exists := user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.Empty(s.T(), actualEmails.NonActivatedEmail())

	nonActivatedActualEmail, exists := user.NonActivatedEmail()
	assert.False(s.T(), exists)
	assert.Empty(s.T(), nonActivatedActualEmail)

	expectedNewEmail, err := emailPrimitive.EmailFrom("email@email.ru")
	assert.Nil(s.T(), err)

	err = user.SetEmail(expectedNewEmail)
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedActivatedEmail, actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), expectedNewEmail, actualEmails.NonActivatedEmail())

	nonActivatedActualEmail, exists = user.NonActivatedEmail()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedNewEmail, nonActivatedActualEmail)

	verifyCode, err := user.GenerateActivateEmailCode()
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedActivatedEmail, actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.EqualValues(s.T(), expectedNewEmail, actualEmails.NonActivatedEmail())

	err = user.ActivateEmail(verifyCode)
	assert.Nil(s.T(), err)

	actualEmail, exists = user.Email()
	assert.True(s.T(), exists)
	assert.EqualValues(s.T(), expectedNewEmail, actualEmail)

	actualEmails, exists = user.Emails()
	assert.True(s.T(), exists)
	assert.NotNil(s.T(), actualEmails)
	assert.Empty(s.T(), actualEmails.NonActivatedEmail())
}
